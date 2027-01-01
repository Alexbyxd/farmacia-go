package farmacia

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

// LotStatus says whether a lot may be used.
type LotStatus string

const (
	LotActive     LotStatus = "active"
	LotQuarantine LotStatus = "quarantine"
	LotExpired    LotStatus = "expired"
	LotWrittenOff LotStatus = "written_off"
)

// Valid reports whether the status is one of the four allowed values.
func (s LotStatus) Valid() bool {
	switch s {
	case LotActive, LotQuarantine, LotExpired, LotWrittenOff:
		return true
	}
	return false
}

// ParseLotStatus converts stored text into a valid lot status.
func ParseLotStatus(text string) (LotStatus, error) {
	s := LotStatus(text)
	if !s.Valid() {
		return "", ErrInvalidLotStatus
	}
	return s, nil
}

// Lot is a batch of one product in one branch. QuantityOnHand is the cached
// sum of the lot's stock movements; Quantity counts single units, never boxes.
type Lot struct {
	ID                int64
	ProductID         int64
	BranchID          int64
	BatchNumber       string
	ExpiresOn         time.Time
	ManufacturedOn    time.Time
	SupplierID        int64
	ReceivedCostCents int64
	InitialQuantity   int
	QuantityOnHand    int
	Location          string
	Status            LotStatus
	Note              string
}

// NewLot validates a lot. A lot with zero units is allowed: it is how an
// emptied lot is stored.
func NewLot(l Lot) (Lot, error) {
	if l.ProductID <= 0 {
		return Lot{}, ErrProductRequired
	}
	if l.BranchID <= 0 {
		return Lot{}, ErrBranchRequired
	}
	if strings.TrimSpace(l.BatchNumber) == "" {
		return Lot{}, ErrBatchRequired
	}
	if l.ExpiresOn.IsZero() {
		return Lot{}, ErrExpiresRequired
	}
	if l.ReceivedCostCents < 0 {
		return Lot{}, ErrNegativePrice
	}
	if l.InitialQuantity < 0 || l.QuantityOnHand < 0 {
		return Lot{}, ErrQuantityNegative
	}
	if l.Status == "" {
		l.Status = LotActive
	}
	if !l.Status.Valid() {
		return Lot{}, ErrInvalidLotStatus
	}
	return l, nil
}

// Expired reports whether the lot can no longer be sold on the given day.
// The expiry day itself is still valid: a lot expires at the end of that day.
func (l Lot) Expired(at time.Time) bool {
	return day(at).After(day(l.ExpiresOn))
}

// Allocatable reports whether the lot is active, has units and is not expired.
func (l Lot) Allocatable(at time.Time) bool {
	return l.Status == LotActive && l.QuantityOnHand > 0 && !l.Expired(at)
}

// Allocation is the number of units a FEFO allocation took from one lot.
type Allocation struct {
	LotID    int64
	Quantity int
}

// AllocateFEFO allocates units of one product in one branch from active,
// non-expired lots ordered by expiry day and then lot id. It does not mutate
// the lots; callers apply the allocations as stock movements.
func AllocateFEFO(lots []Lot, productID, branchID int64, quantity int, at time.Time) ([]Allocation, error) {
	if quantity <= 0 {
		return nil, ErrQuantityNotPositive
	}
	candidates := make([]Lot, 0, len(lots))
	available := 0
	for _, l := range lots {
		if l.ProductID != productID || l.BranchID != branchID {
			continue
		}
		if !l.Allocatable(at) {
			continue
		}
		candidates = append(candidates, l)
		available += l.QuantityOnHand
	}
	if available < quantity {
		return nil, fmt.Errorf("%w: %d units of product %d in branch %d requested, %d available",
			ErrInsufficientStock, quantity, productID, branchID, available)
	}

	slices.SortFunc(candidates, func(a, b Lot) int {
		if c := day(a.ExpiresOn).Compare(day(b.ExpiresOn)); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	allocations := make([]Allocation, 0, len(candidates))
	remaining := quantity
	for _, l := range candidates {
		if remaining == 0 {
			break
		}
		take := min(l.QuantityOnHand, remaining)
		remaining -= take
		allocations = append(allocations, Allocation{LotID: l.ID, Quantity: take})
	}
	return allocations, nil
}

// day drops the clock time, keeping the calendar day in its own location.
func day(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
