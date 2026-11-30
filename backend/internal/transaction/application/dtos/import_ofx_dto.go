package dtos

// OfxPreviewRow is a single parsed OFX transaction with category suggestion.
type OfxPreviewRow struct {
	FITID                 string  `json:"fitid"`
	Date                  string  `json:"date"`
	Amount                float64 `json:"amount"`
	Type                  string  `json:"type"`
	Description           string  `json:"description"`
	Currency              string  `json:"currency"`
	IsDuplicate           bool    `json:"is_duplicate"`
	SuggestedCategoryID   *string `json:"suggested_category_id,omitempty"`
	SuggestedCategoryName string  `json:"suggested_category_name"`
	SuggestedNewCategory  bool    `json:"suggested_new_category"`
	Include               bool    `json:"include"`
}

// PreviewOfxImportOutput is returned by the preview endpoint.
type PreviewOfxImportOutput struct {
	PreviewID    string          `json:"preview_id"`
	AccountID    string          `json:"account_id"`
	Currency     string          `json:"currency"`
	Transactions []OfxPreviewRow `json:"transactions"`
	Total        int             `json:"total"`
	Duplicates   int             `json:"duplicates"`
}

// ConfirmOfxImportItem is one row decision from the client.
// Transaction fields are required as fallback when Redis preview expires.
type ConfirmOfxImportItem struct {
	FITID        string  `json:"fitid" validate:"required"`
	Include      bool    `json:"include"`
	CategoryID   *string `json:"category_id,omitempty" validate:"omitempty,uuid"`
	CategoryName *string `json:"category_name,omitempty" validate:"omitempty,min=2,max=100"`
	Date         string  `json:"date,omitempty" validate:"omitempty"`
	Amount       float64 `json:"amount,omitempty" validate:"omitempty,gt=0"`
	Type         string  `json:"type,omitempty" validate:"omitempty,oneof=INCOME EXPENSE"`
	Description  string  `json:"description,omitempty" validate:"omitempty,min=3,max=500"`
	Currency     string  `json:"currency,omitempty" validate:"omitempty,oneof=BRL USD EUR"`
	IsDuplicate  bool    `json:"is_duplicate,omitempty"`
}

// ConfirmOfxImportInput is the confirm request body.
type ConfirmOfxImportInput struct {
	UserID    string                 `json:"user_id" validate:"required,uuid"`
	PreviewID string                 `json:"preview_id" validate:"required"`
	AccountID string                 `json:"account_id" validate:"required,uuid"`
	Currency  string                 `json:"currency,omitempty" validate:"omitempty,oneof=BRL USD EUR"`
	Items     []ConfirmOfxImportItem `json:"items" validate:"required,min=1,dive"`
}

// ConfirmOfxImportError describes a per-row import failure.
type ConfirmOfxImportError struct {
	FITID   string `json:"fitid"`
	Message string `json:"message"`
}

// ConfirmOfxImportOutput is the confirm response.
type ConfirmOfxImportOutput struct {
	Imported           int                     `json:"imported"`
	SkippedDuplicates  int                     `json:"skipped_duplicates"`
	SkippedByUser      int                     `json:"skipped_by_user"`
	CategoriesCreated  int                     `json:"categories_created"`
	Errors             []ConfirmOfxImportError `json:"errors"`
}

// OfxPreviewCache stores preview data in Redis between preview and confirm.
type OfxPreviewCache struct {
	UserID       string          `json:"user_id"`
	AccountID    string          `json:"account_id"`
	Currency     string          `json:"currency"`
	Transactions []OfxPreviewRow `json:"transactions"`
}
