package farmacia

import (
	"fmt"
	"strings"
	"time"
)

// PrescriptionKind is the legal kind of prescription presented in Bolivia.
type PrescriptionKind string

const (
	PrescriptionMedica    PrescriptionKind = "medica"
	PrescriptionArchivada PrescriptionKind = "archivada"
	PrescriptionValorada  PrescriptionKind = "valorada"
)

// Valid reports whether the kind is medica, archivada or valorada.
func (k PrescriptionKind) Valid() bool {
	switch k {
	case PrescriptionMedica, PrescriptionArchivada, PrescriptionValorada:
		return true
	}
	return false
}

// RequiresRetention reports whether the pharmacy must keep the prescription:
// archivada for psychotropics and valorada for narcotics.
func (k PrescriptionKind) RequiresRetention() bool {
	return k == PrescriptionArchivada || k == PrescriptionValorada
}

// ParsePrescriptionKind converts stored text into a valid prescription kind.
func ParsePrescriptionKind(text string) (PrescriptionKind, error) {
	k := PrescriptionKind(text)
	if !k.Valid() {
		return "", ErrInvalidPrescriptionKind
	}
	return k, nil
}

// Prescriber is a doctor authorised to write prescriptions. LicenseNumber is
// the professional registration number (matricula).
type Prescriber struct {
	ID            int64
	Name          string
	LicenseNumber string
	Specialty     string
	IsActive      bool
}

// NewPrescriber validates a prescriber's name and licence number.
func NewPrescriber(p Prescriber) (Prescriber, error) {
	if strings.TrimSpace(p.Name) == "" {
		return Prescriber{}, ErrNameRequired
	}
	if strings.TrimSpace(p.LicenseNumber) == "" {
		return Prescriber{}, ErrLicenseRequired
	}
	return p, nil
}

// PrescriptionItem is one prescribed medicine. ProductID may be zero when the
// prescription names a product not in the catalogue; PrescribedName is then
// required. QuantityDispensed accumulates across dispensings and may never
// exceed QuantityPrescribed.
type PrescriptionItem struct {
	ID                 int64
	PrescriptionID     int64
	ProductID          int64
	PrescribedName     string
	QuantityPrescribed int
	QuantityDispensed  int
	Instructions       string
}

// CheckDispense reports whether dispensing quantity more units of this item is
// allowed without exceeding the prescribed quantity.
func (i PrescriptionItem) CheckDispense(quantity int) error {
	return CheckDispenseQuantity(i, quantity)
}

// CheckDispenseQuantity enforces that a new dispense is positive and does not
// take the item past its prescribed quantity.
func CheckDispenseQuantity(item PrescriptionItem, quantity int) error {
	if quantity <= 0 {
		return ErrQuantityNotPositive
	}
	if item.QuantityDispensed+quantity > item.QuantityPrescribed {
		return fmt.Errorf("%w: dispensing %d, %d already dispensed of %d prescribed",
			ErrDispenseExceedsPrescribed, quantity, item.QuantityDispensed, item.QuantityPrescribed)
	}
	return nil
}

// Prescription is a medical prescription with its items. Retained records that
// the pharmacy kept the physical prescription, as required for archivada and
// valorada kinds.
type Prescription struct {
	ID              int64
	CustomerID      int64
	PrescriberID    int64
	Kind            PrescriptionKind
	IssuedOn        time.Time
	ValidUntil      time.Time
	Retained        bool
	RecetarioNumber string
	Folio           string
	PatientDoc      string
	PatientAddress  string
	PatientPhone    string
	Notes           string
	Items           []PrescriptionItem
}

// NewPrescription validates a prescription and its items.
func NewPrescription(p Prescription) (Prescription, error) {
	if !p.Kind.Valid() {
		return Prescription{}, ErrInvalidPrescriptionKind
	}
	if p.PrescriberID <= 0 {
		return Prescription{}, ErrPrescriberRequired
	}
	if p.IssuedOn.IsZero() || p.ValidUntil.IsZero() {
		return Prescription{}, ErrDateRequired
	}
	if day(p.ValidUntil).Before(day(p.IssuedOn)) {
		return Prescription{}, ErrInvalidValidityWindow
	}
	// Retained prescriptions (archivada for psychotropics, valorada for
	// narcotics) must carry the patient's identity document, address and phone
	// (D.S. 25235 art. 91).
	if p.Kind.RequiresRetention() {
		if strings.TrimSpace(p.PatientDoc) == "" {
			return Prescription{}, ErrPatientDocRequired
		}
		if strings.TrimSpace(p.PatientAddress) == "" || strings.TrimSpace(p.PatientPhone) == "" {
			return Prescription{}, ErrPatientContactRequired
		}
	}
	if len(p.Items) == 0 {
		return Prescription{}, ErrNoLines
	}
	items := make([]PrescriptionItem, len(p.Items))
	for i, item := range p.Items {
		if item.ProductID < 0 {
			return Prescription{}, ErrProductRequired
		}
		if item.ProductID == 0 && strings.TrimSpace(item.PrescribedName) == "" {
			return Prescription{}, ErrPrescribedNameRequired
		}
		if item.QuantityPrescribed <= 0 {
			return Prescription{}, ErrQuantityNotPositive
		}
		if item.QuantityDispensed < 0 {
			return Prescription{}, ErrQuantityNegative
		}
		if item.QuantityDispensed > item.QuantityPrescribed {
			return Prescription{}, ErrDispenseExceedsPrescribed
		}
		items[i] = item
	}
	p.Items = items
	return p, nil
}

// ValidOn reports whether the prescription is inside its validity window on
// the given day. The issue and valid_until days are inclusive.
func (p Prescription) ValidOn(at time.Time) bool {
	if p.IssuedOn.IsZero() || p.ValidUntil.IsZero() {
		return false
	}
	d := day(at)
	return !d.Before(day(p.IssuedOn)) && !d.After(day(p.ValidUntil))
}

// DispenseRequirement is the prescription rule for a dispense category.
type DispenseRequirement struct {
	Required bool
	Kind     PrescriptionKind
	Retained bool
	Flagged  bool
}

// DispenseRule returns the prescription rule for each legal dispense category.
// OTC needs nothing; receta needs a medica prescription; archivada and
// valorada need their matching kind and are retained by the pharmacy;
// restringido requires a prescription and is flagged.
func DispenseRule(category DispenseCategory) (DispenseRequirement, error) {
	switch category {
	case DispenseOTC:
		return DispenseRequirement{}, nil
	case DispenseReceta:
		return DispenseRequirement{Required: true, Kind: PrescriptionMedica}, nil
	case DispenseArchivada:
		return DispenseRequirement{Required: true, Kind: PrescriptionArchivada, Retained: true}, nil
	case DispenseValorada:
		return DispenseRequirement{Required: true, Kind: PrescriptionValorada, Retained: true}, nil
	case DispenseRestringido:
		return DispenseRequirement{Required: true, Flagged: true}, nil
	default:
		return DispenseRequirement{}, ErrInvalidDispenseCategory
	}
}

// ValidateDispense checks that a prescription satisfies the rule for a
// dispense category on the given day.
func ValidateDispense(category DispenseCategory, prescription *Prescription, at time.Time) (DispenseRequirement, error) {
	rule, err := DispenseRule(category)
	if err != nil {
		return DispenseRequirement{}, err
	}
	if !rule.Required {
		return rule, nil
	}
	if prescription == nil || !prescription.Kind.Valid() {
		return rule, ErrPrescriptionRequired
	}
	if rule.Kind != "" && prescription.Kind != rule.Kind {
		return rule, fmt.Errorf("%w: category %s needs %s, got %s",
			ErrPrescriptionKindMismatch, category, rule.Kind, prescription.Kind)
	}
	if at.IsZero() {
		return rule, ErrDateRequired
	}
	d := day(at)
	if d.Before(day(prescription.IssuedOn)) {
		return rule, ErrPrescriptionNotYetValid
	}
	if d.After(day(prescription.ValidUntil)) {
		return rule, ErrPrescriptionExpired
	}
	return rule, nil
}

// Dispensing is one immutable row of the controlled-drugs book: a quantity of
// one lot dispensed against a prescription and sale, numbered with the next
// folio for the prescription's kind.
type Dispensing struct {
	ID             int64
	PrescriptionID int64
	SaleID         int64
	ProductID      int64
	LotID          int64
	Quantity       int
	Folio          int
	DispensedBy    int64
	At             time.Time
}

// InsurerKind is the kind of social insurance or public health payer.
type InsurerKind string

const (
	InsurerSeguro InsurerKind = "seguro"
	InsurerCaja   InsurerKind = "caja"
	InsurerSUS    InsurerKind = "sus"
)

// Valid reports whether the insurer kind is seguro, caja or sus.
func (k InsurerKind) Valid() bool {
	switch k {
	case InsurerSeguro, InsurerCaja, InsurerSUS:
		return true
	}
	return false
}

// ParseInsurerKind converts stored text into a valid insurer kind.
func ParseInsurerKind(text string) (InsurerKind, error) {
	k := InsurerKind(text)
	if !k.Valid() {
		return "", ErrInvalidInsurerKind
	}
	return k, nil
}

// Insurer is an entity that covers part of a sale.
type Insurer struct {
	ID       int64
	Name     string
	Kind     InsurerKind
	IsActive bool
}

// NewInsurer validates an insurer's name and kind.
func NewInsurer(i Insurer) (Insurer, error) {
	if strings.TrimSpace(i.Name) == "" {
		return Insurer{}, ErrNameRequired
	}
	if !i.Kind.Valid() {
		return Insurer{}, ErrInvalidInsurerKind
	}
	return i, nil
}

// PatientPolicy links a customer to an insurer with a coverage percentage and
// a validity window. CoveragePercent is between 0 and 100; a zero ValidTo is
// open ended.
type PatientPolicy struct {
	ID              int64
	CustomerID      int64
	InsurerID       int64
	AffiliateNumber string
	CoveragePercent int
	ValidFrom       time.Time
	ValidTo         time.Time
}

// NewPatientPolicy validates a policy's parties, coverage percent and window.
func NewPatientPolicy(p PatientPolicy) (PatientPolicy, error) {
	if p.CustomerID <= 0 {
		return PatientPolicy{}, ErrCustomerRequired
	}
	if p.InsurerID <= 0 {
		return PatientPolicy{}, ErrInsurerRequired
	}
	if p.CoveragePercent < 0 || p.CoveragePercent > 100 {
		return PatientPolicy{}, ErrInvalidCoveragePercent
	}
	if p.ValidFrom.IsZero() {
		return PatientPolicy{}, ErrDateRequired
	}
	if !p.ValidTo.IsZero() && day(p.ValidTo).Before(day(p.ValidFrom)) {
		return PatientPolicy{}, ErrInvalidPolicyWindow
	}
	return p, nil
}

// ValidOn reports whether the policy covers the given day. Both window
// boundaries are inclusive; a zero ValidTo never expires.
func (p PatientPolicy) ValidOn(at time.Time) bool {
	if p.ValidFrom.IsZero() {
		return false
	}
	d := day(at)
	if d.Before(day(p.ValidFrom)) {
		return false
	}
	if !p.ValidTo.IsZero() && d.After(day(p.ValidTo)) {
		return false
	}
	return true
}

// SaleCoverage is the coverage applied to a sale: the insurer pays
// CoveredCents and the patient pays CopayCents. On a sale request CoveredCents
// may be left to be calculated from the policy percentage.
type SaleCoverage struct {
	ID                  int64
	SaleID              int64
	PolicyID            int64
	CoveredCents        int64
	CopayCents          int64
	AuthorizationNumber string
}

// NewSaleCoverage validates a coverage split against a sale total.
func NewSaleCoverage(c SaleCoverage, totalCents int64) (SaleCoverage, error) {
	if c.PolicyID <= 0 {
		return SaleCoverage{}, ErrPolicyRequired
	}
	if c.CoveredCents < 0 || c.CopayCents < 0 {
		return SaleCoverage{}, ErrNegativeAmount
	}
	if c.CoveredCents+c.CopayCents > totalCents {
		return SaleCoverage{}, ErrCoverageExceedsTotal
	}
	if c.CoveredCents+c.CopayCents != totalCents {
		return SaleCoverage{}, ErrCoverageMismatch
	}
	return c, nil
}

// CoverageSplit calculates how a total is split between an insurer and the
// patient for a coverage percentage. Fractions of a cent round down.
func CoverageSplit(totalCents int64, percent int) (coveredCents, copayCents int64, err error) {
	if totalCents < 0 {
		return 0, 0, ErrNegativeAmount
	}
	if percent < 0 || percent > 100 {
		return 0, 0, ErrInvalidCoveragePercent
	}
	coveredCents = totalCents * int64(percent) / 100
	return coveredCents, totalCents - coveredCents, nil
}
