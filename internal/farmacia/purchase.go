package farmacia

import (
	"strings"
	"time"
)

// PurchaseOrderStatus is the lifecycle state of a purchase order.
type PurchaseOrderStatus string

const (
	OrderDraft     PurchaseOrderStatus = "draft"
	OrderSent      PurchaseOrderStatus = "sent"
	OrderPartial   PurchaseOrderStatus = "partial"
	OrderReceived  PurchaseOrderStatus = "received"
	OrderCancelled PurchaseOrderStatus = "cancelled"
)

// Valid reports whether the status is one of the five allowed values.
func (s PurchaseOrderStatus) Valid() bool {
	switch s {
	case OrderDraft, OrderSent, OrderPartial, OrderReceived, OrderCancelled:
		return true
	}
	return false
}

// PurchaseOrder is an order placed with one supplier for one branch.
type PurchaseOrder struct {
	ID         int64
	SupplierID int64
	BranchID   int64
	Status     PurchaseOrderStatus
	OrderedAt  time.Time
	ExpectedAt time.Time
	UserID     int64
	Notes      string
	Items      []PurchaseOrderItem
}

// PurchaseOrderItem is one product ordered, with its expected cost per unit.
type PurchaseOrderItem struct {
	ID               int64
	PurchaseOrderID  int64
	ProductID        int64
	QuantityOrdered  int
	QuantityReceived int
	UnitCostCents    int64
}

// NewPurchaseOrder validates the order and every item.
func NewPurchaseOrder(o PurchaseOrder) (PurchaseOrder, error) {
	if o.SupplierID <= 0 {
		return PurchaseOrder{}, ErrSupplierRequired
	}
	if o.BranchID <= 0 {
		return PurchaseOrder{}, ErrBranchRequired
	}
	if o.Status == "" {
		o.Status = OrderDraft
	}
	if !o.Status.Valid() {
		return PurchaseOrder{}, ErrInvalidOrderStatus
	}
	if o.OrderedAt.IsZero() {
		return PurchaseOrder{}, ErrDateRequired
	}
	if len(o.Items) == 0 {
		return PurchaseOrder{}, ErrNoLines
	}
	items := make([]PurchaseOrderItem, len(o.Items))
	for i, item := range o.Items {
		if item.ProductID <= 0 {
			return PurchaseOrder{}, ErrProductRequired
		}
		if item.QuantityOrdered <= 0 {
			return PurchaseOrder{}, ErrQuantityNotPositive
		}
		if item.QuantityReceived < 0 {
			return PurchaseOrder{}, ErrQuantityNegative
		}
		if item.QuantityReceived > item.QuantityOrdered {
			return PurchaseOrder{}, ErrQuantityExceedsOrdered
		}
		if item.UnitCostCents < 0 {
			return PurchaseOrder{}, ErrNegativePrice
		}
		items[i] = item
	}
	o.Items = items
	return o, nil
}

// TotalCents is what the whole order is worth: quantity ordered times unit
// cost, summed over every item.
func (o PurchaseOrder) TotalCents() int64 {
	var total int64
	for _, item := range o.Items {
		total += int64(item.QuantityOrdered) * item.UnitCostCents
	}
	return total
}

// PurchaseReceipt is a delivery received at a branch. Each item creates its
// lot and its receipt kardex movement.
type PurchaseReceipt struct {
	ID              int64
	PurchaseOrderID int64
	SupplierID      int64
	BranchID        int64
	Number          string
	ReceivedAt      time.Time
	TotalCents      int64
	UserID          int64
	Note            string
	Items           []PurchaseReceiptItem
}

// PurchaseReceiptItem is one line of a delivery.
type PurchaseReceiptItem struct {
	ID             int64
	ReceiptID      int64
	ProductID      int64
	LotID          int64
	BatchNumber    string
	ExpiresOn      time.Time
	ManufacturedOn time.Time
	Quantity       int
	UnitCostCents  int64
	SubtotalCents  int64
}

// NewPurchaseReceipt validates the receipt and every item, and calculates the
// item subtotals and total.
func NewPurchaseReceipt(r PurchaseReceipt) (PurchaseReceipt, error) {
	if strings.TrimSpace(r.Number) == "" {
		return PurchaseReceipt{}, ErrNumberRequired
	}
	if r.ReceivedAt.IsZero() {
		return PurchaseReceipt{}, ErrDateRequired
	}
	if r.SupplierID <= 0 {
		return PurchaseReceipt{}, ErrSupplierRequired
	}
	if r.BranchID <= 0 {
		return PurchaseReceipt{}, ErrBranchRequired
	}
	if len(r.Items) == 0 {
		return PurchaseReceipt{}, ErrNoLines
	}
	items := make([]PurchaseReceiptItem, len(r.Items))
	var total int64
	for i, item := range r.Items {
		if item.ProductID <= 0 {
			return PurchaseReceipt{}, ErrProductRequired
		}
		if strings.TrimSpace(item.BatchNumber) == "" {
			return PurchaseReceipt{}, ErrBatchRequired
		}
		if item.ExpiresOn.IsZero() {
			return PurchaseReceipt{}, ErrExpiresRequired
		}
		if item.Quantity <= 0 {
			return PurchaseReceipt{}, ErrQuantityNotPositive
		}
		if item.UnitCostCents < 0 {
			return PurchaseReceipt{}, ErrNegativePrice
		}
		item.SubtotalCents = int64(item.Quantity) * item.UnitCostCents
		total += item.SubtotalCents
		items[i] = item
	}
	r.Items = items
	r.TotalCents = total
	return r, nil
}
