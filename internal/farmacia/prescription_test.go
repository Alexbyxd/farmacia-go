package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestPrescriptionAndInsurerEnums(t *testing.T) {
	for _, text := range []string{"medica", "archivada", "valorada"} {
		if _, err := ParsePrescriptionKind(text); err != nil {
			t.Errorf("ParsePrescriptionKind(%q) error = %v", text, err)
		}
	}
	for _, text := range []string{"", "libre", "MEDICA"} {
		if _, err := ParsePrescriptionKind(text); !errors.Is(err, ErrInvalidPrescriptionKind) {
			t.Errorf("ParsePrescriptionKind(%q) error = %v, want %v", text, err, ErrInvalidPrescriptionKind)
		}
	}
	for _, text := range []string{"seguro", "caja", "sus"} {
		if _, err := ParseInsurerKind(text); err != nil {
			t.Errorf("ParseInsurerKind(%q) error = %v", text, err)
		}
	}
	for _, text := range []string{"", "obra", "SUS"} {
		if _, err := ParseInsurerKind(text); !errors.Is(err, ErrInvalidInsurerKind) {
			t.Errorf("ParseInsurerKind(%q) error = %v, want %v", text, err, ErrInvalidInsurerKind)
		}
	}
}

func TestDispenseCategoryPrescriptionRule(t *testing.T) {
	tests := []struct {
		name         string
		category     DispenseCategory
		wantRequired bool
		wantKind     PrescriptionKind
		wantRetained bool
		wantFlagged  bool
		wantInvalid  error
	}{
		{name: "otc needs nothing", category: DispenseOTC},
		{name: "receta needs medica", category: DispenseReceta, wantRequired: true, wantKind: PrescriptionMedica},
		{name: "archivada needs archivada and retained", category: DispenseArchivada, wantRequired: true, wantKind: PrescriptionArchivada, wantRetained: true},
		{name: "valorada needs valorada and retained", category: DispenseValorada, wantRequired: true, wantKind: PrescriptionValorada, wantRetained: true},
		{name: "restringido needs any prescription and is flagged", category: DispenseRestringido, wantRequired: true, wantFlagged: true},
		{name: "invalid category", category: "libre", wantInvalid: ErrInvalidDispenseCategory},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := DispenseRule(tt.category)
			if tt.wantInvalid != nil {
				if !errors.Is(err, tt.wantInvalid) {
					t.Fatalf("DispenseRule(%q) error = %v, want %v", tt.category, err, tt.wantInvalid)
				}
				return
			}
			if err != nil {
				t.Fatalf("DispenseRule(%q) error = %v", tt.category, err)
			}
			if rule.Required != tt.wantRequired || rule.Kind != tt.wantKind ||
				rule.Retained != tt.wantRetained || rule.Flagged != tt.wantFlagged {
				t.Errorf("DispenseRule(%q) = %+v", tt.category, rule)
			}
		})
	}
}

func TestValidateDispensePrescriptionKindAndValidity(t *testing.T) {
	at := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	base := Prescription{
		ID: 1, PrescriberID: 1, Kind: PrescriptionMedica,
		IssuedOn:   time.Date(2026, 5, 20, 0, 0, 0, 0, time.UTC),
		ValidUntil: time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC),
		Items:      []PrescriptionItem{{ProductID: 1, QuantityPrescribed: 5}},
	}
	withKind := func(kind PrescriptionKind) *Prescription {
		p := base
		p.Kind = kind
		if kind == PrescriptionArchivada || kind == PrescriptionValorada {
			p.PatientDoc = "1234567"
		}
		return &p
	}
	tests := []struct {
		name       string
		category   DispenseCategory
		card       *Prescription
		at         time.Time
		wantErr    error
		wantRetain bool
		wantFlag   bool
	}{
		{name: "otc without prescription", category: DispenseOTC, card: nil, at: at},
		{name: "receta without prescription", category: DispenseReceta, card: nil, at: at, wantErr: ErrPrescriptionRequired},
		{name: "receta with medica", category: DispenseReceta, card: withKind(PrescriptionMedica), at: at},
		{name: "receta with archivada rejected", category: DispenseReceta, card: withKind(PrescriptionArchivada), at: at, wantErr: ErrPrescriptionKindMismatch},
		{name: "archivada with medica rejected", category: DispenseArchivada, card: withKind(PrescriptionMedica), at: at, wantErr: ErrPrescriptionKindMismatch},
		{name: "archivada with archivada retained", category: DispenseArchivada, card: withKind(PrescriptionArchivada), at: at, wantRetain: true},
		{name: "valorada with valorada retained", category: DispenseValorada, card: withKind(PrescriptionValorada), at: at, wantRetain: true},
		{name: "valorada with archivada rejected", category: DispenseValorada, card: withKind(PrescriptionArchivada), at: at, wantErr: ErrPrescriptionKindMismatch},
		{name: "restringido with medica flagged", category: DispenseRestringido, card: withKind(PrescriptionMedica), at: at, wantFlag: true},
		{name: "restringido with archivada retained for archived card", category: DispenseRestringido, card: withKind(PrescriptionArchivada), at: at, wantFlag: true},
		{name: "restringido without prescription", category: DispenseRestringido, card: nil, at: at, wantErr: ErrPrescriptionRequired},
		{name: "expired prescription on next day", category: DispenseReceta, card: withKind(PrescriptionMedica), at: time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC), wantErr: ErrPrescriptionExpired},
		{name: "valid on last day", category: DispenseReceta, card: withKind(PrescriptionMedica), at: time.Date(2026, 6, 20, 23, 0, 0, 0, time.UTC)},
		{name: "not yet valid before issue", category: DispenseReceta, card: withKind(PrescriptionMedica), at: time.Date(2026, 5, 19, 23, 0, 0, 0, time.UTC), wantErr: ErrPrescriptionNotYetValid},
		{name: "valid on issue day", category: DispenseReceta, card: withKind(PrescriptionMedica), at: time.Date(2026, 5, 20, 0, 0, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := ValidateDispense(tt.category, tt.card, tt.at)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateDispense() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if rule.Retained != tt.wantRetain || rule.Flagged != tt.wantFlag {
				t.Errorf("ValidateDispense() rule = %+v, want retain=%v flag=%v", rule, tt.wantRetain, tt.wantFlag)
			}
		})
	}
}

func TestPrescriptionValidityWindowAndRetention(t *testing.T) {
	p := Prescription{
		ID: 1, PrescriberID: 1, Kind: PrescriptionArchivada,
		IssuedOn:   time.Date(2026, 5, 20, 0, 0, 0, 0, time.UTC),
		ValidUntil: time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC),
		PatientDoc: "1234567", PatientAddress: "Calle 1", PatientPhone: "777",
		Items: []PrescriptionItem{{ProductID: 1, QuantityPrescribed: 5}},
	}
	if !p.ValidOn(time.Date(2026, 5, 20, 0, 0, 0, 0, time.UTC)) {
		t.Error("ValidOn(issue day) = false, want true")
	}
	if !p.ValidOn(time.Date(2026, 6, 20, 23, 59, 0, 0, time.UTC)) {
		t.Error("ValidOn(valid_until day) = false, want true")
	}
	if p.ValidOn(time.Date(2026, 5, 19, 0, 0, 0, 0, time.UTC)) {
		t.Error("ValidOn(day before issue) = true, want false")
	}
	if p.ValidOn(time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)) {
		t.Error("ValidOn(day after valid_until) = true, want false")
	}
	if !p.Kind.RequiresRetention() || PrescriptionMedica.RequiresRetention() {
		t.Errorf("RequiresRetention: medica=%v archivada=%v", PrescriptionMedica.RequiresRetention(), PrescriptionArchivada.RequiresRetention())
	}
}

func TestNewPrescriptionValidation(t *testing.T) {
	issued := time.Date(2026, 5, 20, 0, 0, 0, 0, time.UTC)
	validUntil := time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC)
	valid := Prescription{
		PrescriberID: 1, Kind: PrescriptionMedica,
		IssuedOn: issued, ValidUntil: validUntil,
		Items: []PrescriptionItem{{ProductID: 1, QuantityPrescribed: 5}},
	}
	tests := []struct {
		name    string
		mutate  func(*Prescription)
		wantErr error
	}{
		{name: "valid medica"},
		{name: "archivada with patient doc", mutate: func(p *Prescription) {
			p.Kind = PrescriptionArchivada
			p.PatientDoc = "1234567"
			p.PatientAddress = "Calle 1"
			p.PatientPhone = "777"
		}},
		{name: "valorada with patient doc", mutate: func(p *Prescription) {
			p.Kind = PrescriptionValorada
			p.PatientDoc = "7654321"
			p.PatientAddress = "Calle 1"
			p.PatientPhone = "777"
		}},
		{name: "archivada without patient contact", mutate: func(p *Prescription) {
			p.Kind = PrescriptionArchivada
			p.PatientDoc = "7654321"
			p.PatientAddress = ""
			p.PatientPhone = ""
		}, wantErr: ErrPatientContactRequired},
		{name: "archivada without patient doc", mutate: func(p *Prescription) { p.Kind = PrescriptionArchivada }, wantErr: ErrPatientDocRequired},
		{name: "valorada without patient doc", mutate: func(p *Prescription) { p.Kind = PrescriptionValorada }, wantErr: ErrPatientDocRequired},
		{name: "bad kind", mutate: func(p *Prescription) { p.Kind = "libre" }, wantErr: ErrInvalidPrescriptionKind},
		{name: "missing prescriber", mutate: func(p *Prescription) { p.PrescriberID = 0 }, wantErr: ErrPrescriberRequired},
		{name: "missing issued date", mutate: func(p *Prescription) { p.IssuedOn = time.Time{} }, wantErr: ErrDateRequired},
		{name: "missing valid until", mutate: func(p *Prescription) { p.ValidUntil = time.Time{} }, wantErr: ErrDateRequired},
		{name: "valid until before issued", mutate: func(p *Prescription) { p.ValidUntil = issued.AddDate(0, 0, -1) }, wantErr: ErrInvalidValidityWindow},
		{name: "no items", mutate: func(p *Prescription) { p.Items = nil }, wantErr: ErrNoLines},
		{name: "item without product or name", mutate: func(p *Prescription) { p.Items[0].ProductID = 0 }, wantErr: ErrPrescribedNameRequired},
		{name: "item with name only allowed", mutate: func(p *Prescription) {
			p.Items[0].ProductID = 0
			p.Items[0].PrescribedName = "Ibuprofeno 400 mg"
		}},
		{name: "item zero prescribed quantity", mutate: func(p *Prescription) { p.Items[0].QuantityPrescribed = 0 }, wantErr: ErrQuantityNotPositive},
		{name: "item negative dispensed", mutate: func(p *Prescription) { p.Items[0].QuantityDispensed = -1 }, wantErr: ErrQuantityNegative},
		{name: "item dispensed over prescribed", mutate: func(p *Prescription) {
			p.Items[0].QuantityPrescribed = 2
			p.Items[0].QuantityDispensed = 3
		}, wantErr: ErrDispenseExceedsPrescribed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := valid
			p.Items = append([]PrescriptionItem(nil), valid.Items...)
			if tt.mutate != nil {
				tt.mutate(&p)
			}
			if _, err := NewPrescription(p); !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewPrescription() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestDispenseQuantityExceedsPrescribedRejected(t *testing.T) {
	tests := []struct {
		name       string
		prescribed int
		dispensed  int
		request    int
		wantErr    error
	}{
		{name: "up to prescribed allowed", prescribed: 5, dispensed: 0, request: 5},
		{name: "remaining allowed", prescribed: 5, dispensed: 3, request: 2},
		{name: "over remaining rejected", prescribed: 5, dispensed: 3, request: 3, wantErr: ErrDispenseExceedsPrescribed},
		{name: "already fully dispensed rejected", prescribed: 2, dispensed: 2, request: 1, wantErr: ErrDispenseExceedsPrescribed},
		{name: "zero request rejected", prescribed: 5, dispensed: 0, request: 0, wantErr: ErrQuantityNotPositive},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := PrescriptionItem{ProductID: 1, QuantityPrescribed: tt.prescribed, QuantityDispensed: tt.dispensed}
			if err := item.CheckDispense(tt.request); !errors.Is(err, tt.wantErr) {
				t.Fatalf("CheckDispense() error = %v, want %v", err, tt.wantErr)
			}
			if err := CheckDispenseQuantity(item, tt.request); !errors.Is(err, tt.wantErr) {
				t.Fatalf("CheckDispenseQuantity() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPrescriberAndInsurerValidation(t *testing.T) {
	if _, err := NewPrescriber(Prescriber{Name: "Dra. Perez", LicenseNumber: "MP-123", Specialty: "Cardiologia", IsActive: true}); err != nil {
		t.Fatalf("NewPrescriber(valid) error = %v", err)
	}
	for _, tt := range []struct {
		name    string
		p       Prescriber
		wantErr error
	}{
		{name: "missing name", p: Prescriber{LicenseNumber: "MP-1"}, wantErr: ErrNameRequired},
		{name: "missing license", p: Prescriber{Name: "Dra"}, wantErr: ErrLicenseRequired},
	} {
		if _, err := NewPrescriber(tt.p); !errors.Is(err, tt.wantErr) {
			t.Errorf("NewPrescriber(%s) error = %v, want %v", tt.name, err, tt.wantErr)
		}
	}
	for _, kind := range []InsurerKind{InsurerSeguro, InsurerCaja, InsurerSUS} {
		if _, err := NewInsurer(Insurer{Name: "Caja", Kind: kind, IsActive: true}); err != nil {
			t.Errorf("NewInsurer(%q) error = %v", kind, err)
		}
	}
	if _, err := NewInsurer(Insurer{Name: "X", Kind: "otra"}); !errors.Is(err, ErrInvalidInsurerKind) {
		t.Errorf("NewInsurer(bad kind) error = %v, want %v", err, ErrInvalidInsurerKind)
	}
	if _, err := NewInsurer(Insurer{Kind: InsurerSUS}); !errors.Is(err, ErrNameRequired) {
		t.Errorf("NewInsurer(missing name) error = %v, want %v", err, ErrNameRequired)
	}
}

func TestPatientPolicyRules(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	valid := PatientPolicy{CustomerID: 1, InsurerID: 1, AffiliateNumber: "AFF-1", CoveragePercent: 80, ValidFrom: from, ValidTo: to}
	tests := []struct {
		name    string
		mutate  func(*PatientPolicy)
		wantErr error
	}{
		{name: "valid"},
		{name: "0 percent allowed", mutate: func(p *PatientPolicy) { p.CoveragePercent = 0 }},
		{name: "100 percent allowed", mutate: func(p *PatientPolicy) { p.CoveragePercent = 100 }},
		{name: "negative percent", mutate: func(p *PatientPolicy) { p.CoveragePercent = -1 }, wantErr: ErrInvalidCoveragePercent},
		{name: "over 100 percent", mutate: func(p *PatientPolicy) { p.CoveragePercent = 101 }, wantErr: ErrInvalidCoveragePercent},
		{name: "missing customer", mutate: func(p *PatientPolicy) { p.CustomerID = 0 }, wantErr: ErrCustomerRequired},
		{name: "missing insurer", mutate: func(p *PatientPolicy) { p.InsurerID = 0 }, wantErr: ErrInsurerRequired},
		{name: "missing valid from", mutate: func(p *PatientPolicy) { p.ValidFrom = time.Time{} }, wantErr: ErrDateRequired},
		{name: "valid to before valid from", mutate: func(p *PatientPolicy) { p.ValidTo = from.AddDate(0, 0, -1) }, wantErr: ErrInvalidPolicyWindow},
		{name: "open ended valid to", mutate: func(p *PatientPolicy) { p.ValidTo = time.Time{} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := valid
			if tt.mutate != nil {
				tt.mutate(&p)
			}
			if _, err := NewPatientPolicy(p); !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewPatientPolicy() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
	policy := valid
	if !policy.ValidOn(from) || !policy.ValidOn(to) {
		t.Error("policy should be valid on both window boundaries")
	}
	if policy.ValidOn(from.AddDate(0, 0, -1)) || policy.ValidOn(to.AddDate(0, 0, 1)) {
		t.Error("policy should be invalid outside its window")
	}
	open := valid
	open.ValidTo = time.Time{}
	if !open.ValidOn(to.AddDate(2, 0, 0)) {
		t.Error("open-ended policy should be valid after valid_from")
	}
}

func TestCoverageSplitAndSaleCoverageTotals(t *testing.T) {
	tests := []struct {
		name        string
		total       int64
		percent     int
		wantCovered int64
		wantCopay   int64
		wantErr     error
	}{
		{name: "80 percent of 10000", total: 10000, percent: 80, wantCovered: 8000, wantCopay: 2000},
		{name: "0 percent", total: 10000, percent: 0, wantCovered: 0, wantCopay: 10000},
		{name: "100 percent", total: 10000, percent: 100, wantCovered: 10000, wantCopay: 0},
		{name: "floors cents", total: 101, percent: 33, wantCovered: 33, wantCopay: 68},
		{name: "negative total", total: -1, percent: 80, wantErr: ErrNegativeAmount},
		{name: "invalid percent low", total: 100, percent: -1, wantErr: ErrInvalidCoveragePercent},
		{name: "invalid percent high", total: 100, percent: 101, wantErr: ErrInvalidCoveragePercent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			covered, copay, err := CoverageSplit(tt.total, tt.percent)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CoverageSplit() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && (covered != tt.wantCovered || copay != tt.wantCopay || covered+copay != tt.total) {
				t.Errorf("CoverageSplit() = %d/%d, want %d/%d", covered, copay, tt.wantCovered, tt.wantCopay)
			}
		})
	}
	if _, err := NewSaleCoverage(SaleCoverage{PolicyID: 0, CoveredCents: 100, CopayCents: 900}, 1000); !errors.Is(err, ErrPolicyRequired) {
		t.Errorf("NewSaleCoverage(missing policy) error = %v, want %v", err, ErrPolicyRequired)
	}
	if _, err := NewSaleCoverage(SaleCoverage{PolicyID: 1, CoveredCents: 600, CopayCents: 500}, 1000); !errors.Is(err, ErrCoverageExceedsTotal) {
		t.Errorf("NewSaleCoverage(over total) error = %v, want %v", err, ErrCoverageExceedsTotal)
	}
	if _, err := NewSaleCoverage(SaleCoverage{PolicyID: 1, CoveredCents: 400, CopayCents: 500}, 1000); !errors.Is(err, ErrCoverageMismatch) {
		t.Errorf("NewSaleCoverage(short) error = %v, want %v", err, ErrCoverageMismatch)
	}
}

func TestNewSaleCoveragePaymentMustMatchSplit(t *testing.T) {
	at := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	base := Sale{
		BranchID: 1, PointOfSaleID: 1, CashSessionID: 1, SoldAt: at, DocType: DocRecibo,
		Lines: []SaleLine{{ProductID: 1, LotID: 1, Quantity: 2, UnitPriceCents: 5000}},
		Payments: []Payment{
			{Method: PaymentCoverage, AmountCents: 8000, Reference: "AUT-1"},
			{Method: PaymentCash, AmountCents: 2000},
		},
		Coverage: &SaleCoverage{PolicyID: 1, CoveredCents: 8000, CopayCents: 2000, AuthorizationNumber: "AUT-1"},
	}
	if got, err := NewSale(base); err != nil || got.TotalCents != 10000 || got.Coverage == nil || got.Coverage.CoveredCents != 8000 {
		t.Fatalf("NewSale(with coverage) = %+v, %v", got, err)
	}
	over := base
	over.Payments = []Payment{
		{Method: PaymentCoverage, AmountCents: 8000, Reference: "AUT-1"},
		{Method: PaymentCash, AmountCents: 2500},
	}
	if _, err := NewSale(over); !errors.Is(err, ErrPaymentsMismatch) {
		t.Errorf("NewSale(payments exceed total) error = %v, want %v", err, ErrPaymentsMismatch)
	}
	wrongCoveragePayment := base
	wrongCoveragePayment.Payments = []Payment{
		{Method: PaymentCoverage, AmountCents: 7000, Reference: "AUT-1"},
		{Method: PaymentCash, AmountCents: 3000},
	}
	if _, err := NewSale(wrongCoveragePayment); !errors.Is(err, ErrCoveragePaymentMismatch) {
		t.Errorf("NewSale(coverage payment mismatch) error = %v, want %v", err, ErrCoveragePaymentMismatch)
	}
	badSplit := base
	badSplit.Coverage = &SaleCoverage{PolicyID: 1, CoveredCents: 9000, CopayCents: 2000, AuthorizationNumber: "AUT-1"}
	if _, err := NewSale(badSplit); !errors.Is(err, ErrCoverageExceedsTotal) {
		t.Errorf("NewSale(coverage exceeds total) error = %v, want %v", err, ErrCoverageExceedsTotal)
	}
}
