package farmacia

import (
	"fmt"
	"strings"
	"time"
)

// SaleStatus is the lifecycle state of a sale.
type SaleStatus string

const (
	SaleCompleted SaleStatus = "completed"
	SaleVoided    SaleStatus = "voided"
)

// Valid reports whether the status is completed or voided.
func (s SaleStatus) Valid() bool {
	return s == SaleCompleted || s == SaleVoided
}

// ParseSaleStatus converts stored text into a valid sale status.
func ParseSaleStatus(text string) (SaleStatus, error) {
	s := SaleStatus(text)
	if !s.Valid() {
		return "", ErrInvalidSaleStatus
	}
	return s, nil
}

// DocType is the kind of internal receipt printed for a sale.
type DocType string

const (
	DocRecibo DocType = "recibo"
	DocNota   DocType = "nota"
)

// Valid reports whether the document type is recibo or nota.
func (t DocType) Valid() bool {
	return t == DocRecibo || t == DocNota
}

// ParseDocType converts stored text into a valid document type.
func ParseDocType(text string) (DocType, error) {
	t := DocType(text)
	if !t.Valid() {
		return "", ErrInvalidSaleDocType
	}
	return t, nil
}

// FormatDocNumber builds the internal receipt number shown on screen, for
// example recibo 1 in a branch is R-000001.
func FormatDocNumber(docType DocType, number int) string {
	prefix := "R"
	if docType == DocNota {
		prefix = "N"
	}
	return fmt.Sprintf("%s-%06d", prefix, number)
}

// PaymentMethod is how a customer paid part of a sale.
type PaymentMethod string

const (
	PaymentCash     PaymentMethod = "cash"
	PaymentCard     PaymentMethod = "card"
	PaymentQR       PaymentMethod = "qr"
	PaymentTransfer PaymentMethod = "transfer"
	PaymentCoverage PaymentMethod = "coverage"
)

// Valid reports whether the method is one of the five allowed values.
func (m PaymentMethod) Valid() bool {
	switch m {
	case PaymentCash, PaymentCard, PaymentQR, PaymentTransfer, PaymentCoverage:
		return true
	}
	return false
}

// ParsePaymentMethod converts stored text into a valid payment method.
func ParsePaymentMethod(text string) (PaymentMethod, error) {
	m := PaymentMethod(text)
	if !m.Valid() {
		return "", ErrInvalidPaymentMethod
	}
	return m, nil
}

// SaleLine is one lot's contribution to a sale. Prices and discounts are
// snapshots in cents: changing a product's price later does not alter a sale.
type SaleLine struct {
	ID             int64
	SaleID         int64
	ProductID      int64
	LotID          int64
	Quantity       int
	UnitPriceCents int64
	DiscountCents  int64
	SubtotalCents  int64
}

// Payment is one part of what a customer paid for a sale.
type Payment struct {
	ID          int64
	SaleID      int64
	Method      PaymentMethod
	AmountCents int64
	Reference   string
}

// Sale is an internal receipt with its lines and payments.
type Sale struct {
	ID                int64
	BranchID          int64
	PointOfSaleID     int64
	CashSessionID     int64
	Number            int
	CustomerID        int64
	UserID            int64
	SoldAt            time.Time
	SubtotalCents     int64
	DiscountCents     int64
	TotalCents        int64
	Status            SaleStatus
	DocType           DocType
	DocNumber         string
	CustomerDocType   CustomerDocType
	CustomerDocNumber string
	CustomerName      string
	Lines             []SaleLine
	Payments          []Payment
	PrescriptionID    int64
	Coverage          *SaleCoverage
}

// validateSaleHeader validates the fields shared by a sale request and a
// stored sale, filling in status defaults.
func validateSaleHeader(s Sale) (Sale, error) {
	if s.BranchID <= 0 {
		return Sale{}, ErrBranchRequired
	}
	if s.PointOfSaleID <= 0 {
		return Sale{}, ErrPointOfSaleRequired
	}
	if s.CashSessionID <= 0 {
		return Sale{}, ErrCashSessionRequired
	}
	if s.SoldAt.IsZero() {
		return Sale{}, ErrDateRequired
	}
	if !s.DocType.Valid() {
		return Sale{}, ErrInvalidSaleDocType
	}
	if s.Status == "" {
		s.Status = SaleCompleted
	}
	if !s.Status.Valid() {
		return Sale{}, ErrInvalidSaleStatus
	}
	if s.Number < 0 {
		return Sale{}, ErrNumberRequired
	}
	if s.CustomerDocType != "" {
		if !s.CustomerDocType.Valid() {
			return Sale{}, ErrInvalidDocType
		}
		if strings.TrimSpace(s.CustomerDocNumber) == "" {
			return Sale{}, ErrDocNumberRequired
		}
	} else if strings.TrimSpace(s.CustomerDocNumber) != "" {
		return Sale{}, ErrInvalidDocType
	}
	return s, nil
}

func newConcreteSaleLine(line SaleLine) (SaleLine, error) {
	if line.ProductID <= 0 {
		return SaleLine{}, ErrProductRequired
	}
	if line.LotID <= 0 {
		return SaleLine{}, ErrLotRequired
	}
	if line.Quantity <= 0 {
		return SaleLine{}, ErrQuantityNotPositive
	}
	if line.UnitPriceCents < 0 {
		return SaleLine{}, ErrNegativePrice
	}
	if line.DiscountCents < 0 {
		return SaleLine{}, ErrNegativeDiscount
	}
	gross := int64(line.Quantity) * line.UnitPriceCents
	if line.DiscountCents > gross {
		return SaleLine{}, ErrDiscountExceedsSubtotal
	}
	line.SubtotalCents = gross - line.DiscountCents
	return line, nil
}

func validateSaleRequestLine(line SaleLine) error {
	if line.ProductID <= 0 {
		return ErrProductRequired
	}
	if line.Quantity <= 0 {
		return ErrQuantityNotPositive
	}
	if line.UnitPriceCents < 0 {
		return ErrNegativePrice
	}
	if line.DiscountCents < 0 {
		return ErrNegativeDiscount
	}
	if line.DiscountCents > int64(line.Quantity)*line.UnitPriceCents {
		return ErrDiscountExceedsSubtotal
	}
	return nil
}

func finalizeSale(s Sale) (Sale, error) {
	var subtotal, discount, total int64
	for _, line := range s.Lines {
		gross := int64(line.Quantity) * line.UnitPriceCents
		subtotal += gross
		discount += line.DiscountCents
		total += line.SubtotalCents
	}
	s.SubtotalCents = subtotal
	s.DiscountCents = discount
	s.TotalCents = total

	if len(s.Payments) == 0 && total > 0 {
		return Sale{}, ErrNoPayments
	}
	var paid int64
	for i, payment := range s.Payments {
		if !payment.Method.Valid() {
			return Sale{}, ErrInvalidPaymentMethod
		}
		if payment.AmountCents <= 0 {
			return Sale{}, ErrInvalidAmount
		}
		paid += payment.AmountCents
		s.Payments[i] = payment
	}
	if paid != total {
		return Sale{}, fmt.Errorf("%w: paid %d, total %d", ErrPaymentsMismatch, paid, total)
	}
	if s.Coverage != nil {
		c := *s.Coverage
		if c.PolicyID <= 0 {
			return Sale{}, ErrPolicyRequired
		}
		if c.CoveredCents < 0 || c.CopayCents < 0 {
			return Sale{}, ErrNegativeAmount
		}
		if c.CoveredCents > total || c.CopayCents > total || c.CoveredCents+c.CopayCents > total {
			return Sale{}, ErrCoverageExceedsTotal
		}
		if c.CoveredCents+c.CopayCents != total {
			switch {
			case c.CopayCents == 0:
				c.CopayCents = total - c.CoveredCents
			case c.CoveredCents == 0:
				c.CoveredCents = total - c.CopayCents
			default:
				return Sale{}, ErrCoverageMismatch
			}
		}
		var coveragePaid int64
		for _, payment := range s.Payments {
			if payment.Method == PaymentCoverage {
				coveragePaid += payment.AmountCents
			}
		}
		if coveragePaid != c.CoveredCents {
			return Sale{}, fmt.Errorf("%w: coverage payment %d, covered %d",
				ErrCoveragePaymentMismatch, coveragePaid, c.CoveredCents)
		}
		s.Coverage = &c
	}
	return s, nil
}

// SaleRequestTotalCents is the expected total of a sale request before FEFO
// allocation: each line's quantity times unit price minus its discount.
func SaleRequestTotalCents(s Sale) int64 {
	var total int64
	for _, line := range s.Lines {
		total += int64(line.Quantity)*line.UnitPriceCents - line.DiscountCents
	}
	return total
}

// NewSale validates a finished sale whose lines already name their lots, and
// freezes its subtotal, discount and total in cents.
func NewSale(s Sale) (Sale, error) {
	validated, err := validateSaleHeader(s)
	if err != nil {
		return Sale{}, err
	}
	if len(validated.Lines) == 0 {
		return Sale{}, ErrNoLines
	}
	lines := make([]SaleLine, len(validated.Lines))
	for i, line := range validated.Lines {
		validatedLine, err := newConcreteSaleLine(line)
		if err != nil {
			return Sale{}, err
		}
		lines[i] = validatedLine
	}
	validated.Lines = lines
	return finalizeSale(validated)
}

// PrepareSale turns a sale request whose lines name a product and quantity
// into one sale line per lot, allocating each product FEFO from the branch's
// active non-expired lots. It does not mutate the lots it is given.
func PrepareSale(s Sale, lots []Lot) (Sale, error) {
	validated, err := validateSaleHeader(s)
	if err != nil {
		return Sale{}, err
	}
	if len(validated.Lines) == 0 {
		return Sale{}, ErrNoLines
	}

	working := make([]Lot, len(lots))
	copy(working, lots)
	plan := make([]SaleLine, 0, len(validated.Lines))
	for _, requested := range validated.Lines {
		if err := validateSaleRequestLine(requested); err != nil {
			return Sale{}, err
		}
		allocations, err := AllocateFEFO(working, requested.ProductID, validated.BranchID, requested.Quantity, validated.SoldAt)
		if err != nil {
			return Sale{}, err
		}
		var allocatedDiscount int64
		for i, allocation := range allocations {
			discount := requested.DiscountCents * int64(allocation.Quantity) / int64(requested.Quantity)
			if i == len(allocations)-1 {
				discount = requested.DiscountCents - allocatedDiscount
			}
			allocatedDiscount += discount
			plan = append(plan, SaleLine{
				ProductID:      requested.ProductID,
				LotID:          allocation.LotID,
				Quantity:       allocation.Quantity,
				UnitPriceCents: requested.UnitPriceCents,
				DiscountCents:  discount,
			})
			for j := range working {
				if working[j].ID == allocation.LotID {
					working[j].QuantityOnHand -= allocation.Quantity
					break
				}
			}
		}
	}
	validated.Lines = plan
	// Validate the concrete lines (lot ids, subtotals) as NewSale would.
	lines := make([]SaleLine, len(validated.Lines))
	for i, line := range validated.Lines {
		validatedLine, err := newConcreteSaleLine(line)
		if err != nil {
			return Sale{}, err
		}
		lines[i] = validatedLine
	}
	validated.Lines = lines
	return finalizeSale(validated)
}
