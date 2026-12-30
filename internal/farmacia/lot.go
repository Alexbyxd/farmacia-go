package farmacia

import (
	"strings"
	"time"
)

// Lot is a batch of one product with its own expiry date and the units still
// in stock. Quantity counts single units, never boxes.
type Lot struct {
	ID          int64
	ProductCode string
	Batch       string
	Expires     time.Time
	Quantity    int
}

// NewLot validates a lot. A lot with zero units is allowed: it is how an
// emptied lot is stored.
func NewLot(id int64, productCode, batch string, expires time.Time, quantity int) (Lot, error) {
	if strings.TrimSpace(productCode) == "" {
		return Lot{}, ErrCodeRequired
	}
	if strings.TrimSpace(batch) == "" {
		return Lot{}, ErrBatchRequired
	}
	if expires.IsZero() {
		return Lot{}, ErrExpiresRequired
	}
	if quantity < 0 {
		return Lot{}, ErrQuantityNegative
	}
	return Lot{
		ID:          id,
		ProductCode: productCode,
		Batch:       batch,
		Expires:     expires,
		Quantity:    quantity,
	}, nil
}

// Expired reports whether the lot can no longer be sold on the given day.
// The expiry day itself is still valid: a lot expires at the end of that day.
func (l Lot) Expired(at time.Time) bool {
	return day(at).After(day(l.Expires))
}

// day drops the clock time, keeping the calendar day in its own location.
func day(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
