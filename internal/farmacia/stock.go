package farmacia

import (
	"fmt"
	"time"
)

// MovementKind is the type of a kardex row. Quantity is always signed:
// inbound kinds carry a positive quantity and outbound kinds a negative one.
type MovementKind string

const (
	MovementReceipt        MovementKind = "receipt"
	MovementSale           MovementKind = "sale"
	MovementSaleReturn     MovementKind = "sale_return"
	MovementSupplierReturn MovementKind = "supplier_return"
	MovementAdjustmentIn   MovementKind = "adjustment_in"
	MovementAdjustmentOut  MovementKind = "adjustment_out"
	MovementTransferIn     MovementKind = "transfer_in"
	MovementTransferOut    MovementKind = "transfer_out"
	MovementExpiryWriteoff MovementKind = "expiry_writeoff"
	MovementDamage         MovementKind = "damage"
)

// Valid reports whether the kind is one of the ten allowed values.
func (k MovementKind) Valid() bool {
	return k.Sign() != 0
}

// Sign is +1 for inbound kinds, -1 for outbound kinds and 0 for an unknown kind.
func (k MovementKind) Sign() int {
	switch k {
	case MovementReceipt, MovementSaleReturn, MovementAdjustmentIn, MovementTransferIn:
		return 1
	case MovementSale, MovementSupplierReturn, MovementAdjustmentOut, MovementTransferOut,
		MovementExpiryWriteoff, MovementDamage:
		return -1
	}
	return 0
}

// StockMovement is one immutable kardex row.
type StockMovement struct {
	ID       int64
	LotID    int64
	BranchID int64
	Kind     MovementKind
	Quantity int
	Reason   string
	RefType  string
	RefID    string
	UserID   int64
	At       time.Time
}

func validateMovementQuantity(kind MovementKind, quantity int) error {
	sign := kind.Sign()
	if sign == 0 {
		return ErrInvalidMovementKind
	}
	if quantity == 0 {
		return ErrQuantityZero
	}
	if (sign > 0 && quantity < 0) || (sign < 0 && quantity > 0) {
		return ErrInvalidMovementSign
	}
	return nil
}

// NewMovement validates a kardex row, including that its signed quantity
// matches the direction of its kind.
func NewMovement(m StockMovement) (StockMovement, error) {
	if m.LotID <= 0 {
		return StockMovement{}, ErrLotRequired
	}
	if m.BranchID <= 0 {
		return StockMovement{}, ErrBranchRequired
	}
	if err := validateMovementQuantity(m.Kind, m.Quantity); err != nil {
		return StockMovement{}, err
	}
	if m.At.IsZero() {
		return StockMovement{}, ErrDateRequired
	}
	return m, nil
}

// NextQuantityOnHand applies a movement to the cached lot quantity. It refuses
// to let the cache go below zero and leaves the current value untouched on error.
func (m StockMovement) NextQuantityOnHand(current int) (int, error) {
	if current < 0 {
		return current, fmt.Errorf("%w: cached quantity is %d", ErrNegativeStock, current)
	}
	if err := validateMovementQuantity(m.Kind, m.Quantity); err != nil {
		return current, err
	}
	next := current + m.Quantity
	if next < 0 {
		return current, fmt.Errorf("%w: lot %d has %d units, movement is %d",
			ErrInsufficientStock, m.LotID, current, m.Quantity)
	}
	return next, nil
}
