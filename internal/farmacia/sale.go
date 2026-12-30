package farmacia

import (
	"strings"
	"time"
)

// Sale is a sale of units to a customer. Each line keeps the price charged at
// the moment of the sale, so a later price change does not rewrite history.
type Sale struct {
	Date  time.Time
	Lines []SaleLine
}

// SaleLine is one product sold, with the unit price the customer paid.
type SaleLine struct {
	ProductCode string
	Quantity    int
	PriceCents  int64
}

// NewSale validates the date and every line.
func NewSale(date time.Time, lines []SaleLine) (Sale, error) {
	if date.IsZero() {
		return Sale{}, ErrDateRequired
	}
	if len(lines) == 0 {
		return Sale{}, ErrNoLines
	}
	for _, line := range lines {
		if strings.TrimSpace(line.ProductCode) == "" {
			return Sale{}, ErrCodeRequired
		}
		if line.Quantity <= 0 {
			return Sale{}, ErrQuantityNotPositive
		}
		if line.PriceCents < 0 {
			return Sale{}, ErrNegativePrice
		}
	}
	return Sale{Date: date, Lines: lines}, nil
}

// TotalCents is what the customer pays: quantity times unit price,
// summed over every line.
func (s Sale) TotalCents() int64 {
	var total int64
	for _, line := range s.Lines {
		total += int64(line.Quantity) * line.PriceCents
	}
	return total
}
