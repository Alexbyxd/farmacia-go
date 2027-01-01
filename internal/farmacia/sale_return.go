package farmacia

import "time"

// SaleReturn is all or part of a sale coming back. Restock says whether the
// units go back into their lot; when not, they are written off as expiry or
// damage according to WriteoffKind.
type SaleReturn struct {
	ID           int64
	SaleID       int64
	BranchID     int64
	UserID       int64
	ReturnedAt   time.Time
	Reason       string
	Restock      bool
	WriteoffKind MovementKind
	TotalCents   int64
	Lines        []SaleReturnLine
}

// SaleReturnLine is the quantity of one sale line returned.
type SaleReturnLine struct {
	ID             int64
	ReturnID       int64
	SaleLineID     int64
	ProductID      int64
	LotID          int64
	Quantity       int
	UnitPriceCents int64
	SubtotalCents  int64
}

// NewSaleReturn validates a return and freezes each line's subtotal from the
// sale's unit price snapshot.
func NewSaleReturn(r SaleReturn) (SaleReturn, error) {
	if r.SaleID <= 0 {
		return SaleReturn{}, ErrSaleRequired
	}
	if r.BranchID < 0 {
		return SaleReturn{}, ErrBranchRequired
	}
	if r.ReturnedAt.IsZero() {
		return SaleReturn{}, ErrDateRequired
	}
	if r.WriteoffKind == "" {
		r.WriteoffKind = MovementDamage
	}
	if r.WriteoffKind != MovementExpiryWriteoff && r.WriteoffKind != MovementDamage {
		return SaleReturn{}, ErrInvalidWriteoffKind
	}
	if len(r.Lines) == 0 {
		return SaleReturn{}, ErrNoLines
	}
	lines := make([]SaleReturnLine, len(r.Lines))
	var total int64
	for i, line := range r.Lines {
		if line.SaleLineID <= 0 {
			return SaleReturn{}, ErrSaleLineRequired
		}
		if line.ProductID < 0 {
			return SaleReturn{}, ErrProductRequired
		}
		if line.LotID < 0 {
			return SaleReturn{}, ErrLotRequired
		}
		if line.Quantity <= 0 {
			return SaleReturn{}, ErrQuantityNotPositive
		}
		if line.UnitPriceCents < 0 {
			return SaleReturn{}, ErrNegativePrice
		}
		line.SubtotalCents = int64(line.Quantity) * line.UnitPriceCents
		total += line.SubtotalCents
		lines[i] = line
	}
	r.Lines = lines
	r.TotalCents = total
	return r, nil
}
