package usecases

import (
	"fmt"
	"strings"

	accountrepositories "gestao-financeira/backend/internal/account/domain/repositories"
	accountvalueobjects "gestao-financeira/backend/internal/account/domain/valueobjects"
	categorydtos "gestao-financeira/backend/internal/category/application/dtos"
	identityvalueobjects "gestao-financeira/backend/internal/identity/domain/valueobjects"
	"gestao-financeira/backend/internal/transaction/application/dtos"
	transactionrepositories "gestao-financeira/backend/internal/transaction/domain/repositories"
	"gestao-financeira/backend/internal/transaction/infrastructure/ofx"
)

// OfxPreviewStore loads and deletes cached OFX previews.
type OfxPreviewStore interface {
	LoadPreview(previewID string) (*dtos.OfxPreviewCache, error)
	DeletePreview(previewID string) error
}

// ConfirmOfxImportUseCase confirms an OFX preview and creates transactions.
type ConfirmOfxImportUseCase struct {
	previewStore          OfxPreviewStore
	createTransactionUC   *CreateTransactionUseCase
	createCategoryUseCase CreateCategoryUseCaseAdapter
	accountRepository     accountrepositories.AccountRepository
	transactionRepository transactionrepositories.TransactionRepository
}

// CreateCategoryUseCaseAdapter abstracts category creation for import.
type CreateCategoryUseCaseAdapter interface {
	Execute(input categorydtos.CreateCategoryInput) (*categorydtos.CreateCategoryOutput, error)
}

// NewConfirmOfxImportUseCase creates a new ConfirmOfxImportUseCase.
func NewConfirmOfxImportUseCase(
	previewStore OfxPreviewStore,
	createTransactionUC *CreateTransactionUseCase,
	createCategoryUseCase CreateCategoryUseCaseAdapter,
	accountRepository accountrepositories.AccountRepository,
	transactionRepository transactionrepositories.TransactionRepository,
) *ConfirmOfxImportUseCase {
	return &ConfirmOfxImportUseCase{
		previewStore:          previewStore,
		createTransactionUC:   createTransactionUC,
		createCategoryUseCase: createCategoryUseCase,
		accountRepository:     accountRepository,
		transactionRepository: transactionRepository,
	}
}

// Execute imports selected rows from a cached OFX preview.
// If the Redis preview expired, falls back to transaction fields sent by the client.
func (uc *ConfirmOfxImportUseCase) Execute(input dtos.ConfirmOfxImportInput) (*dtos.ConfirmOfxImportOutput, error) {
	userID, err := identityvalueobjects.NewUserID(input.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}
	accountID, err := accountvalueobjects.NewAccountID(input.AccountID)
	if err != nil {
		return nil, fmt.Errorf("invalid account ID: %w", err)
	}

	account, err := uc.accountRepository.FindByID(accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to find account: %w", err)
	}
	if account == nil {
		return nil, fmt.Errorf("account not found")
	}
	if account.UserID().Value() != userID.Value() {
		return nil, fmt.Errorf("account does not belong to user")
	}

	currency := input.Currency
	if currency == "" {
		currency = account.Balance().Currency().Code()
	}

	previewByFITID := map[string]dtos.OfxPreviewRow{}
	preview, previewErr := uc.previewStore.LoadPreview(input.PreviewID)
	if previewErr == nil && preview != nil {
		if preview.UserID != input.UserID {
			return nil, fmt.Errorf("preview does not belong to user")
		}
		if preview.AccountID != input.AccountID {
			return nil, fmt.Errorf("account_id does not match preview")
		}
		if preview.Currency != "" {
			currency = preview.Currency
		}
		for _, row := range preview.Transactions {
			previewByFITID[row.FITID] = row
		}
	}

	output := &dtos.ConfirmOfxImportOutput{
		Errors: []dtos.ConfirmOfxImportError{},
	}
	createdCategories := map[string]string{}

	for _, item := range input.Items {
		row, ok := previewByFITID[item.FITID]
		if !ok {
			row, err = rowFromConfirmItem(item, currency)
			if err != nil {
				if !item.Include {
					output.SkippedByUser++
					continue
				}
				output.Errors = append(output.Errors, dtos.ConfirmOfxImportError{
					FITID:   item.FITID,
					Message: err.Error(),
				})
				continue
			}
		}

		if !item.Include {
			output.SkippedByUser++
			continue
		}

		isDup := row.IsDuplicate || item.IsDuplicate
		if !isDup && uc.transactionRepository != nil {
			exists, err := uc.transactionRepository.ExistsByExternalID(userID, accountID, row.FITID)
			if err != nil {
				output.Errors = append(output.Errors, dtos.ConfirmOfxImportError{
					FITID:   item.FITID,
					Message: err.Error(),
				})
				continue
			}
			isDup = exists
		}
		if isDup {
			output.SkippedDuplicates++
			continue
		}

		categoryID, created, err := uc.resolveCategory(input.UserID, item, row, createdCategories)
		if err != nil {
			output.Errors = append(output.Errors, dtos.ConfirmOfxImportError{
				FITID:   item.FITID,
				Message: err.Error(),
			})
			continue
		}
		if created {
			output.CategoriesCreated++
		}

		externalID := row.FITID
		rowCurrency := row.Currency
		if rowCurrency == "" {
			rowCurrency = currency
		}
		createInput := dtos.CreateTransactionInput{
			UserID:      input.UserID,
			AccountID:   input.AccountID,
			Type:        row.Type,
			Amount:      row.Amount,
			Currency:    rowCurrency,
			Description: row.Description,
			Date:        row.Date,
			CategoryID:  categoryID,
			ExternalID:  &externalID,
		}

		if _, err := uc.createTransactionUC.Execute(createInput); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate") ||
				strings.Contains(strings.ToLower(err.Error()), "unique") {
				output.SkippedDuplicates++
				continue
			}
			output.Errors = append(output.Errors, dtos.ConfirmOfxImportError{
				FITID:   item.FITID,
				Message: err.Error(),
			})
			continue
		}
		output.Imported++
	}

	_ = uc.previewStore.DeletePreview(input.PreviewID)
	return output, nil
}

func rowFromConfirmItem(item dtos.ConfirmOfxImportItem, fallbackCurrency string) (dtos.OfxPreviewRow, error) {
	if item.Date == "" || item.Amount <= 0 || item.Type == "" || strings.TrimSpace(item.Description) == "" {
		return dtos.OfxPreviewRow{}, fmt.Errorf("preview expired and item is missing transaction fields; re-upload the OFX file")
	}
	currency := item.Currency
	if currency == "" {
		currency = fallbackCurrency
	}
	return dtos.OfxPreviewRow{
		FITID:        item.FITID,
		Date:         item.Date,
		Amount:       item.Amount,
		Type:         item.Type,
		Description:  item.Description,
		Currency:     currency,
		IsDuplicate:  item.IsDuplicate,
		Include:      item.Include,
	}, nil
}

func (uc *ConfirmOfxImportUseCase) resolveCategory(
	userID string,
	item dtos.ConfirmOfxImportItem,
	row dtos.OfxPreviewRow,
	createdCategories map[string]string,
) (*string, bool, error) {
	if item.CategoryID != nil && *item.CategoryID != "" {
		return item.CategoryID, false, nil
	}

	name := ""
	if item.CategoryName != nil {
		name = strings.TrimSpace(*item.CategoryName)
	}
	if name == "" {
		name = strings.TrimSpace(row.SuggestedCategoryName)
	}
	if name == "" {
		name = ofx.SuggestCategoryName(row.Description)
	}

	norm := ofx.NormalizeForMatch(name)
	if id, ok := createdCategories[norm]; ok {
		return &id, false, nil
	}

	if row.SuggestedCategoryID != nil && !row.SuggestedNewCategory &&
		ofx.NormalizeForMatch(row.SuggestedCategoryName) == norm {
		return row.SuggestedCategoryID, false, nil
	}

	out, err := uc.createCategoryUseCase.Execute(categorydtos.CreateCategoryInput{
		UserID: userID,
		Name:   name,
	})
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			if row.SuggestedCategoryID != nil {
				return row.SuggestedCategoryID, false, nil
			}
		}
		return nil, false, fmt.Errorf("failed to create category %q: %w", name, err)
	}
	createdCategories[norm] = out.CategoryID
	return &out.CategoryID, true, nil
}
