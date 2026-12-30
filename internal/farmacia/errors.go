package farmacia

import "errors"

// Validation errors are values, not exceptions: callers tell them apart with
// errors.Is instead of comparing text.
var (
	ErrCodeRequired        = errors.New("product code is required")
	ErrNameRequired        = errors.New("product name is required")
	ErrNegativePrice       = errors.New("price cannot be negative")
	ErrInvalidPackSize     = errors.New("pack size must be at least 1")
	ErrBatchRequired       = errors.New("lot batch is required")
	ErrExpiresRequired     = errors.New("expiry date is required")
	ErrQuantityNotPositive = errors.New("quantity must be greater than zero")
	ErrQuantityNegative    = errors.New("quantity cannot be negative")
	ErrSupplierRequired    = errors.New("supplier is required")
	ErrDateRequired        = errors.New("date is required")
	ErrNoLines             = errors.New("at least one line is required")
	ErrInsufficientStock   = errors.New("insufficient stock")
)
