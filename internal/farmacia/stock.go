package farmacia

import (
	"cmp"
	"fmt"
	"slices"
	"time"
)

// Allocation is the number of units a Take took from one lot.
type Allocation struct {
	LotID    int64
	Quantity int
}

// Stock is a set of lots held on hand. Its methods are safe to call through a
// value for reading and through a pointer for changes.
type Stock struct {
	lots []Lot
}

// NewStock creates a stock from the given lots. It clones the slice so later
// changes to the caller's slice do not affect the stock.
func NewStock(lots []Lot) Stock {
	return Stock{lots: slices.Clone(lots)}
}

// Lots returns a copy of the lots in the stock.
func (s Stock) Lots() []Lot {
	return slices.Clone(s.lots)
}

// Available returns the units of a product in lots that are not expired at the
// given day.
func (s Stock) Available(productCode string, at time.Time) int {
	total := 0
	for _, l := range s.lots {
		if l.ProductCode == productCode && !l.Expired(at) {
			total += l.Quantity
		}
	}
	return total
}

// Receive adds units to the stock. A lot with the same product, batch and
// expiry day adds to the existing lot; otherwise it is appended as a new lot.
func (s *Stock) Receive(l Lot) error {
	if l.Quantity <= 0 {
		return ErrQuantityNotPositive
	}
	for i := range s.lots {
		existing := &s.lots[i]
		if existing.ProductCode == l.ProductCode &&
			existing.Batch == l.Batch &&
			day(existing.Expires).Equal(day(l.Expires)) {
			existing.Quantity += l.Quantity
			return nil
		}
	}
	s.lots = append(s.lots, l)
	return nil
}

// Take removes units of a product following FEFO order, nearest expiry first.
// An insufficient stock returns an error wrapping ErrInsufficientStock and
// leaves every lot unchanged.
func (s *Stock) Take(productCode string, units int, at time.Time) ([]Allocation, error) {
	if units <= 0 {
		return nil, ErrQuantityNotPositive
	}

	candidates := make([]int, 0)
	available := 0
	for i, l := range s.lots {
		if l.ProductCode == productCode && l.Quantity > 0 && !l.Expired(at) {
			candidates = append(candidates, i)
			available += l.Quantity
		}
	}
	if available < units {
		return nil, fmt.Errorf("%w: %d units of %q requested, %d available", ErrInsufficientStock, units, productCode, available)
	}

	slices.SortFunc(candidates, func(a, b int) int {
		if c := s.lots[a].Expires.Compare(s.lots[b].Expires); c != 0 {
			return c
		}
		return cmp.Compare(s.lots[a].ID, s.lots[b].ID)
	})

	allocations := make([]Allocation, 0, len(candidates))
	remaining := units
	for _, i := range candidates {
		if remaining == 0 {
			break
		}
		take := min(s.lots[i].Quantity, remaining)
		s.lots[i].Quantity -= take
		remaining -= take
		allocations = append(allocations, Allocation{LotID: s.lots[i].ID, Quantity: take})
	}
	return allocations, nil
}
