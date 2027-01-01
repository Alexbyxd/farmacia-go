package farmacia

import "time"

// CashSessionStatus is whether a till shift is open or closed.
type CashSessionStatus string

const (
	CashOpen   CashSessionStatus = "open"
	CashClosed CashSessionStatus = "closed"
)

// Valid reports whether the status is open or closed.
func (s CashSessionStatus) Valid() bool {
	return s == CashOpen || s == CashClosed
}

// ParseCashSessionStatus converts stored text into a valid session status.
func ParseCashSessionStatus(text string) (CashSessionStatus, error) {
	s := CashSessionStatus(text)
	if !s.Valid() {
		return "", ErrInvalidCashSessionStatus
	}
	return s, nil
}

// CashSession is one shift at a point of sale. ClosingCents records the
// drawer total when the shift closes: the expected total from
// CloseCashSession, or the counted total from CloseCashSessionCounted.
type CashSession struct {
	ID            int64
	PointOfSaleID int64
	OpenedBy      int64
	OpenedAt      time.Time
	OpeningCents  int64
	ClosedBy      int64
	ClosedAt      time.Time
	ClosingCents  int64
	Status        CashSessionStatus
}

// NewCashSession validates a cash session and defaults its status to open.
func NewCashSession(c CashSession) (CashSession, error) {
	if c.PointOfSaleID <= 0 {
		return CashSession{}, ErrPointOfSaleRequired
	}
	if c.OpenedAt.IsZero() {
		return CashSession{}, ErrDateRequired
	}
	if c.OpeningCents < 0 {
		return CashSession{}, ErrNegativeAmount
	}
	if c.ClosingCents < 0 {
		return CashSession{}, ErrNegativeAmount
	}
	if c.Status == "" {
		c.Status = CashOpen
	}
	if !c.Status.Valid() {
		return CashSession{}, ErrInvalidCashSessionStatus
	}
	return c, nil
}

// CashMovementKind is whether cash entered or left the drawer.
type CashMovementKind string

const (
	CashIn  CashMovementKind = "in"
	CashOut CashMovementKind = "out"
)

// Valid reports whether the movement kind is in or out.
func (k CashMovementKind) Valid() bool {
	return k == CashIn || k == CashOut
}

// ParseCashMovementKind converts stored text into a valid movement kind.
func ParseCashMovementKind(text string) (CashMovementKind, error) {
	k := CashMovementKind(text)
	if !k.Valid() {
		return "", ErrInvalidCashMovementKind
	}
	return k, nil
}

// CashMovement is a manual cash entry or withdrawal during a shift.
type CashMovement struct {
	ID          int64
	SessionID   int64
	Kind        CashMovementKind
	AmountCents int64
	Reason      string
	UserID      int64
	At          time.Time
}

// NewCashMovement validates a cash movement; AmountCents is always positive
// and Kind says which direction it goes.
func NewCashMovement(m CashMovement) (CashMovement, error) {
	if m.SessionID <= 0 {
		return CashMovement{}, ErrCashSessionRequired
	}
	if !m.Kind.Valid() {
		return CashMovement{}, ErrInvalidCashMovementKind
	}
	if m.AmountCents <= 0 {
		return CashMovement{}, ErrInvalidAmount
	}
	if m.At.IsZero() {
		return CashMovement{}, ErrDateRequired
	}
	return m, nil
}

// ExpectedCashCents is what the drawer should hold at closing time: the
// opening float, plus cash movements, plus completed cash sales.
func ExpectedCashCents(openingCents int64, movements []CashMovement, cashSalesCents int64) int64 {
	expected := openingCents
	for _, m := range movements {
		if m.Kind == CashIn {
			expected += m.AmountCents
		} else if m.Kind == CashOut {
			expected -= m.AmountCents
		}
	}
	return expected + cashSalesCents
}
