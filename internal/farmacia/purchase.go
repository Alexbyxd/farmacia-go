package farmacia

import (
	"strings"
	"time"
)

// Purchase is a delivery from a supplier: one date, and the lots it brought.
type Purchase struct {
	Supplier string
	Date     time.Time
	Lines    []PurchaseLine
}

// PurchaseLine is one lot received, with what it cost per unit.
type PurchaseLine struct {
	ProductCode   string
	Batch         string
	Expires       time.Time
	Quantity      int
	PurchaseCents int64
}

// NewPurchase validates the supplier, the date and every line.
func NewPurchase(supplier string, date time.Time, lines []PurchaseLine) (Purchase, error) {
	if strings.TrimSpace(supplier) == "" {
		return Purchase{}, ErrSupplierRequired
	}
	if date.IsZero() {
		return Purchase{}, ErrDateRequired
	}
	if len(lines) == 0 {
		return Purchase{}, ErrNoLines
	}
	for _, line := range lines {
		if strings.TrimSpace(line.ProductCode) == "" {
			return Purchase{}, ErrCodeRequired
		}
		if strings.TrimSpace(line.Batch) == "" {
			return Purchase{}, ErrBatchRequired
		}
		if line.Expires.IsZero() {
			return Purchase{}, ErrExpiresRequired
		}
		if line.Quantity <= 0 {
			return Purchase{}, ErrQuantityNotPositive
		}
		if line.PurchaseCents < 0 {
			return Purchase{}, ErrNegativePrice
		}
	}
	return Purchase{Supplier: supplier, Date: date, Lines: lines}, nil
}

// TotalCents is what the whole purchase cost: quantity times unit cost,
// summed over every line.
func (p Purchase) TotalCents() int64 {
	var total int64
	for _, line := range p.Lines {
		total += int64(line.Quantity) * line.PurchaseCents
	}
	return total
}
