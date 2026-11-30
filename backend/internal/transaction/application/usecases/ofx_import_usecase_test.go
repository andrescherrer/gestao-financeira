package usecases

import (
	"testing"
	"time"

	accountentities "gestao-financeira/backend/internal/account/domain/entities"
	accountvalueobjects "gestao-financeira/backend/internal/account/domain/valueobjects"
	categorydtos "gestao-financeira/backend/internal/category/application/dtos"
	identityvalueobjects "gestao-financeira/backend/internal/identity/domain/valueobjects"
	sharedvalueobjects "gestao-financeira/backend/internal/shared/domain/valueobjects"
	"gestao-financeira/backend/internal/shared/infrastructure/eventbus"
	"gestao-financeira/backend/internal/transaction/application/dtos"
)

type stubOfxPreviewStore struct {
	preview *dtos.OfxPreviewCache
	deleted bool
}

func (s *stubOfxPreviewStore) LoadPreview(previewID string) (*dtos.OfxPreviewCache, error) {
	return s.preview, nil
}

func (s *stubOfxPreviewStore) DeletePreview(previewID string) error {
	s.deleted = true
	return nil
}

type stubCategoryCreator struct {
	calls int
}

func (s *stubCategoryCreator) Execute(input categorydtos.CreateCategoryInput) (*categorydtos.CreateCategoryOutput, error) {
	s.calls++
	return &categorydtos.CreateCategoryOutput{
		CategoryID: "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		UserID:     input.UserID,
		Name:       input.Name,
	}, nil
}

func TestConfirmOfxImportUseCase_Execute(t *testing.T) {
	userID := identityvalueobjects.GenerateUserID()
	accountID := accountvalueobjects.GenerateAccountID()
	eventBus := eventbus.NewEventBus()

	txRepo := newMockTransactionRepository()
	accRepo := newMockAccountRepository()

	currency, _ := sharedvalueobjects.NewCurrency("BRL")
	balance, _ := sharedvalueobjects.NewMoney(100000, currency)
	accType, _ := accountvalueobjects.NewAccountType("BANK")
	name, _ := accountvalueobjects.NewAccountName("Conta Teste")
	ctx, _ := sharedvalueobjects.NewAccountContext("PERSONAL")
	account, err := accountentities.AccountFromPersistence(
		accountID, userID, name, accType, balance, ctx, time.Now(), time.Now(), true,
	)
	if err != nil {
		t.Fatalf("failed to create account: %v", err)
	}
	if err := accRepo.Save(account); err != nil {
		t.Fatalf("failed to save account: %v", err)
	}

	uow := newMockUnitOfWork(txRepo, accRepo)
	createTx := NewCreateTransactionUseCase(uow, eventBus, nil)
	catCreator := &stubCategoryCreator{}

	previewStore := &stubOfxPreviewStore{
		preview: &dtos.OfxPreviewCache{
			UserID:    userID.Value(),
			AccountID: accountID.Value(),
			Currency:  "BRL",
			Transactions: []dtos.OfxPreviewRow{
				{
					FITID:                 "FIT-1",
					Date:                  "2025-01-15",
					Amount:                45.90,
					Type:                  "EXPENSE",
					Description:           "PADARIA CENTRAL",
					SuggestedCategoryName: "Padaria",
					SuggestedNewCategory:  true,
					Include:               true,
				},
				{
					FITID:       "FIT-DUP",
					Date:        "2025-01-10",
					Amount:      10,
					Type:        "EXPENSE",
					Description: "DUPLICADA XYZ",
					IsDuplicate: true,
					Include:     true,
				},
			},
		},
	}

	uc := NewConfirmOfxImportUseCase(previewStore, createTx, catCreator, accRepo, txRepo)
	catName := "Padaria"
	out, err := uc.Execute(dtos.ConfirmOfxImportInput{
		UserID:    userID.Value(),
		PreviewID: "preview-1",
		AccountID: accountID.Value(),
		Items: []dtos.ConfirmOfxImportItem{
			{FITID: "FIT-1", Include: true, CategoryName: &catName},
			{FITID: "FIT-DUP", Include: true},
		},
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if out.Imported != 1 {
		t.Fatalf("expected imported=1, got %d errors=%v", out.Imported, out.Errors)
	}
	if out.SkippedDuplicates != 1 {
		t.Fatalf("expected skipped_duplicates=1, got %d", out.SkippedDuplicates)
	}
	if out.CategoriesCreated != 1 {
		t.Fatalf("expected categories_created=1, got %d", out.CategoriesCreated)
	}
	if catCreator.calls != 1 {
		t.Fatalf("expected 1 category create call, got %d", catCreator.calls)
	}
	if !previewStore.deleted {
		t.Fatal("expected preview to be deleted")
	}
}
