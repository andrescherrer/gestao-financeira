package usecases

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	accountrepositories "gestao-financeira/backend/internal/account/domain/repositories"
	accountvalueobjects "gestao-financeira/backend/internal/account/domain/valueobjects"
	categoryrepositories "gestao-financeira/backend/internal/category/domain/repositories"
	identityvalueobjects "gestao-financeira/backend/internal/identity/domain/valueobjects"
	"gestao-financeira/backend/internal/transaction/application/dtos"
	"gestao-financeira/backend/internal/transaction/domain/repositories"
	"gestao-financeira/backend/internal/transaction/infrastructure/ofx"
	"gestao-financeira/backend/pkg/cache"
)

const ofxPreviewTTL = 2 * time.Hour
const ofxPreviewKeyPrefix = "ofx_import_preview:"

// PreviewOfxImportUseCase parses an OFX file and builds a categorized preview.
type PreviewOfxImportUseCase struct {
	accountRepository     accountrepositories.AccountRepository
	transactionRepository repositories.TransactionRepository
	categoryRepository    categoryrepositories.CategoryRepository
	cacheService          *cache.CacheService
}

// NewPreviewOfxImportUseCase creates a new PreviewOfxImportUseCase.
func NewPreviewOfxImportUseCase(
	accountRepository accountrepositories.AccountRepository,
	transactionRepository repositories.TransactionRepository,
	categoryRepository categoryrepositories.CategoryRepository,
	cacheService *cache.CacheService,
) *PreviewOfxImportUseCase {
	return &PreviewOfxImportUseCase{
		accountRepository:     accountRepository,
		transactionRepository: transactionRepository,
		categoryRepository:    categoryRepository,
		cacheService:          cacheService,
	}
}

// Execute parses OFX bytes and returns a preview with category suggestions.
func (uc *PreviewOfxImportUseCase) Execute(userIDStr, accountIDStr string, fileData []byte) (*dtos.PreviewOfxImportOutput, error) {
	if uc.cacheService == nil {
		return nil, fmt.Errorf("cache service is required for OFX import preview")
	}

	userID, err := identityvalueobjects.NewUserID(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}
	accountID, err := accountvalueobjects.NewAccountID(accountIDStr)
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

	parsed, err := ofx.Parse(fileData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse OFX: %w", err)
	}

	categories, err := uc.categoryRepository.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list categories: %w", err)
	}

	type catMatch struct {
		id   string
		name string
	}
	byNormalizedName := make(map[string]catMatch, len(categories))
	byNormalizedSlug := make(map[string]catMatch, len(categories))
	for _, c := range categories {
		id := c.ID().Value()
		name := c.Name().Value()
		entry := catMatch{id: id, name: name}
		byNormalizedName[ofx.NormalizeForMatch(name)] = entry
		byNormalizedSlug[ofx.NormalizeForMatch(c.Slug().Value())] = entry
	}

	currency := account.Balance().Currency().Code()
	rows := make([]dtos.OfxPreviewRow, 0, len(parsed))
	duplicates := 0

	for _, p := range parsed {
		isDup, err := uc.transactionRepository.ExistsByExternalID(userID, accountID, p.FITID)
		if err != nil {
			return nil, fmt.Errorf("failed to check duplicate: %w", err)
		}
		if isDup {
			duplicates++
		}

		suggestedName := ofx.SuggestCategoryName(p.Description)
		normSuggested := ofx.NormalizeForMatch(suggestedName)
		normDesc := ofx.NormalizeForMatch(p.Description)

		var suggestedID *string
		matchedName := suggestedName
		newCategory := true

		if m, ok := byNormalizedName[normSuggested]; ok {
			suggestedID = &m.id
			matchedName = m.name
			newCategory = false
		} else if m, ok := byNormalizedSlug[normSuggested]; ok {
			suggestedID = &m.id
			matchedName = m.name
			newCategory = false
		} else {
			// Try contains match against existing category names
			for normName, m := range byNormalizedName {
				if strings.Contains(normDesc, normName) || strings.Contains(normName, normSuggested) {
					suggestedID = &m.id
					matchedName = m.name
					newCategory = false
					break
				}
			}
		}

		rows = append(rows, dtos.OfxPreviewRow{
			FITID:                 p.FITID,
			Date:                  p.Date.Format("2006-01-02"),
			Amount:                p.Amount,
			Type:                  p.Type,
			Description:           p.Description,
			Currency:              currency,
			IsDuplicate:           isDup,
			SuggestedCategoryID:   suggestedID,
			SuggestedCategoryName: matchedName,
			SuggestedNewCategory:  newCategory && !isDup,
			Include:               !isDup,
		})
	}

	previewID := uuid.NewString()
	cachePayload := dtos.OfxPreviewCache{
		UserID:       userIDStr,
		AccountID:    accountIDStr,
		Currency:     currency,
		Transactions: rows,
	}
	if err := uc.cacheService.SetJSON(ofxPreviewKeyPrefix+previewID, cachePayload, ofxPreviewTTL); err != nil {
		return nil, fmt.Errorf("failed to store preview: %w", err)
	}

	return &dtos.PreviewOfxImportOutput{
		PreviewID:    previewID,
		AccountID:    accountIDStr,
		Currency:     currency,
		Transactions: rows,
		Total:        len(rows),
		Duplicates:   duplicates,
	}, nil
}

// LoadPreview loads a cached preview by id.
func (uc *PreviewOfxImportUseCase) LoadPreview(previewID string) (*dtos.OfxPreviewCache, error) {
	if uc.cacheService == nil {
		return nil, fmt.Errorf("cache service is required")
	}
	var payload dtos.OfxPreviewCache
	found, err := uc.cacheService.GetJSON(ofxPreviewKeyPrefix+previewID, &payload)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("preview not found or expired")
	}
	return &payload, nil
}

// DeletePreview removes a cached preview.
func (uc *PreviewOfxImportUseCase) DeletePreview(previewID string) error {
	if uc.cacheService == nil {
		return nil
	}
	return uc.cacheService.Delete(ofxPreviewKeyPrefix + previewID)
}
