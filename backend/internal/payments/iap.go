package payments

import "context"

type Receipt struct {
	Provider      string `json:"provider"`
	ProductID     string `json:"product_id"`
	TransactionID string `json:"transaction_id"`
	RawReceipt    string `json:"raw_receipt"`
}

type ReceiptValidation struct {
	Valid         bool   `json:"valid"`
	UserID        string `json:"user_id,omitempty"`
	Entitlement   string `json:"entitlement,omitempty"`
	ExpiresAtUnix int64  `json:"expires_at_unix,omitempty"`
}

type ReceiptValidator interface {
	Validate(ctx context.Context, receipt Receipt) (ReceiptValidation, error)
}

type AppleValidator struct {
	BundleID string
}

type GooglePlayValidator struct {
	PackageName string
}

func (v AppleValidator) Validate(ctx context.Context, receipt Receipt) (ReceiptValidation, error) {
	_ = ctx
	_ = receipt
	_ = v.BundleID
	return ReceiptValidation{Valid: false}, nil
}

func (v GooglePlayValidator) Validate(ctx context.Context, receipt Receipt) (ReceiptValidation, error) {
	_ = ctx
	_ = receipt
	_ = v.PackageName
	return ReceiptValidation{Valid: false}, nil
}
