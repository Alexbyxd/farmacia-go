package farmacia

import "errors"

// Validation errors are values, not exceptions: callers tell them apart with
// errors.Is instead of comparing text.
var (
	ErrCodeRequired            = errors.New("product code is required")
	ErrNameRequired            = errors.New("name is required")
	ErrNegativePrice           = errors.New("price cannot be negative")
	ErrInvalidPackSize         = errors.New("pack size must be at least 1")
	ErrInvalidDispenseCategory = errors.New("invalid dispense category")
	ErrNegativeMinStock        = errors.New("minimum stock cannot be negative")
	ErrBranchRequired          = errors.New("branch is required")
	ErrProductRequired         = errors.New("product is required")
	ErrLotRequired             = errors.New("lot is required")
	ErrSupplierRequired        = errors.New("supplier is required")
	ErrInvalidRole             = errors.New("invalid user role")
	ErrBatchRequired           = errors.New("lot batch is required")
	ErrExpiresRequired         = errors.New("expiry date is required")
	ErrInvalidLotStatus        = errors.New("invalid lot status")
	ErrQuantityNegative        = errors.New("quantity cannot be negative")
	ErrQuantityNotPositive     = errors.New("quantity must be greater than zero")
	ErrQuantityZero            = errors.New("quantity must not be zero")
	ErrNegativeStock           = errors.New("stock quantity cannot be negative")
	ErrInsufficientStock       = errors.New("insufficient stock")
	ErrInvalidMovementKind     = errors.New("invalid stock movement kind")
	ErrInvalidMovementSign     = errors.New("stock movement quantity sign does not match kind")
	ErrDateRequired            = errors.New("date is required")
	ErrNoLines                 = errors.New("at least one line is required")
	ErrSameBranch              = errors.New("transfer branches must differ")
	ErrNumberRequired          = errors.New("receipt number is required")
	ErrInvalidOrderStatus      = errors.New("invalid purchase order status")
	ErrQuantityExceedsOrdered  = errors.New("received quantity exceeds ordered quantity")
	ErrEntityRequired          = errors.New("audit entity is required")
	ErrActionRequired          = errors.New("audit action is required")
)
