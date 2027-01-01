package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestSaleEnums(t *testing.T) {
	for _, text := range []string{"recibo", "nota"} {
		if _, err := ParseDocType(text); err != nil {
			t.Errorf("ParseDocType(%q) error = %v", text, err)
		}
	}
	for _, text := range []string{"", "factura", "RECIBO"} {
		if _, err := ParseDocType(text); !errors.Is(err, ErrInvalidSaleDocType) {
			t.Errorf("ParseDocType(%q) error = %v, want %v", text, err, ErrInvalidSaleDocType)
		}
	}
	for _, text := range []string{"completed", "voided"} {
		if _, err := ParseSaleStatus(text); err != nil {
			t.Errorf("ParseSaleStatus(%q) error = %v", text, err)
		}
	}
	for _, text := range []string{"", "draft", "COMPLETED"} {
		if _, err := ParseSaleStatus(text); !errors.Is(err, ErrInvalidSaleStatus) {
			t.Errorf("ParseSaleStatus(%q) error = %v, want %v", text, err, ErrInvalidSaleStatus)
		}
	}
	for _, text := range []string{"cash", "card", "qr", "transfer", "coverage"} {
		if _, err := ParsePaymentMethod(text); err != nil {
			t.Errorf("ParsePaymentMethod(%q) error = %v", text, err)
		}
	}
	for _, text := range []string{"", "cheque", "Cash"} {
		if _, err := ParsePaymentMethod(text); !errors.Is(err, ErrInvalidPaymentMethod) {
			t.Errorf("ParsePaymentMethod(%q) error = %v, want %v", text, err, ErrInvalidPaymentMethod)
		}
	}
}

func TestFormatDocNumber(t *testing.T) {
	tests := []struct {
		docType DocType
		number  int
		want    string
	}{
		{DocRecibo, 1, "R-000001"},
		{DocNota, 42, "N-000042"},
		{DocRecibo, 1234567, "R-1234567"},
	}
	for _, tt := range tests {
		if got := FormatDocNumber(tt.docType, tt.number); got != tt.want {
			t.Errorf("FormatDocNumber(%q, %d) = %q, want %q", tt.docType, tt.number, got, tt.want)
		}
	}
}

func TestNewSale(t *testing.T) {
	at := time.Date(2026, 6, 1, 10, 30, 0, 0, time.UTC)
	validLine := SaleLine{ProductID: 1, LotID: 10, Quantity: 2, UnitPriceCents: 1500, DiscountCents: 100}
	validPayment := Payment{Method: PaymentCash, AmountCents: 1400}
	valid := Sale{
		BranchID: 1, PointOfSaleID: 1, CashSessionID: 1,
		SoldAt: at, DocType: DocRecibo,
		Lines: []SaleLine{validLine},
		Payments: []Payment{
			validPayment,
			{Method: PaymentCard, AmountCents: 1500},
		},
	}
	tests := []struct {
		name       string
		mutate     func(*Sale)
		wantErr    error
		wantSubtot int64
		wantDisc   int64
		wantTotal  int64
		wantStatus SaleStatus
	}{
		{name: "valid with two payments", wantSubtot: 3000, wantDisc: 100, wantTotal: 2900, wantStatus: SaleCompleted},
		{name: "zero total needs no payment", mutate: func(s *Sale) {
			s.Lines[0].UnitPriceCents, s.Lines[0].DiscountCents = 0, 0
			s.Payments = nil
		}, wantSubtot: 0, wantDisc: 0, wantTotal: 0, wantStatus: SaleCompleted},
		{name: "missing branch", mutate: func(s *Sale) { s.BranchID = 0 }, wantErr: ErrBranchRequired},
		{name: "missing point of sale", mutate: func(s *Sale) { s.PointOfSaleID = 0 }, wantErr: ErrPointOfSaleRequired},
		{name: "missing cash session", mutate: func(s *Sale) { s.CashSessionID = 0 }, wantErr: ErrCashSessionRequired},
		{name: "missing date", mutate: func(s *Sale) { s.SoldAt = time.Time{} }, wantErr: ErrDateRequired},
		{name: "missing doc type", mutate: func(s *Sale) { s.DocType = "" }, wantErr: ErrInvalidSaleDocType},
		{name: "bad doc type", mutate: func(s *Sale) { s.DocType = "factura" }, wantErr: ErrInvalidSaleDocType},
		{name: "no lines", mutate: func(s *Sale) { s.Lines = nil }, wantErr: ErrNoLines},
		{name: "line missing product", mutate: func(s *Sale) { s.Lines[0].ProductID = 0 }, wantErr: ErrProductRequired},
		{name: "line missing lot", mutate: func(s *Sale) { s.Lines[0].LotID = 0 }, wantErr: ErrLotRequired},
		{name: "line zero quantity", mutate: func(s *Sale) { s.Lines[0].Quantity = 0 }, wantErr: ErrQuantityNotPositive},
		{name: "line negative price", mutate: func(s *Sale) { s.Lines[0].UnitPriceCents = -1 }, wantErr: ErrNegativePrice},
		{name: "line negative discount", mutate: func(s *Sale) { s.Lines[0].DiscountCents = -1 }, wantErr: ErrNegativeDiscount},
		{name: "line discount exceeds gross", mutate: func(s *Sale) { s.Lines[0].DiscountCents = 3001 }, wantErr: ErrDiscountExceedsSubtotal},
		{name: "no payments", mutate: func(s *Sale) { s.Payments = nil }, wantErr: ErrNoPayments},
		{name: "payments short", mutate: func(s *Sale) { s.Payments[0].AmountCents = 1000 }, wantErr: ErrPaymentsMismatch},
		{name: "payments over", mutate: func(s *Sale) { s.Payments[1].AmountCents = 2000 }, wantErr: ErrPaymentsMismatch},
		{name: "bad payment method", mutate: func(s *Sale) { s.Payments[0].Method = "cheque" }, wantErr: ErrInvalidPaymentMethod},
		{name: "zero payment amount", mutate: func(s *Sale) { s.Payments[0].AmountCents = 0 }, wantErr: ErrInvalidAmount},
		{name: "bad customer doc type", mutate: func(s *Sale) { s.CustomerDocType = "dni" }, wantErr: ErrInvalidDocType},
		{name: "customer doc number without type", mutate: func(s *Sale) { s.CustomerDocNumber = "123" }, wantErr: ErrInvalidDocType},
		{name: "customer doc type without number", mutate: func(s *Sale) { s.CustomerDocType = CustomerCI }, wantErr: ErrDocNumberRequired},
		{name: "valid customer snapshot", mutate: func(s *Sale) {
			s.CustomerDocType, s.CustomerDocNumber = CustomerCI, "123456"
		}, wantSubtot: 3000, wantDisc: 100, wantTotal: 2900, wantStatus: SaleCompleted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := valid
			s.Lines = append([]SaleLine(nil), valid.Lines...)
			s.Payments = append([]Payment(nil), valid.Payments...)
			if tt.mutate != nil {
				tt.mutate(&s)
			}
			got, err := NewSale(s)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewSale() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.SubtotalCents != tt.wantSubtot || got.DiscountCents != tt.wantDisc || got.TotalCents != tt.wantTotal {
				t.Errorf("totals = subtotal %d discount %d total %d; want %d %d %d",
					got.SubtotalCents, got.DiscountCents, got.TotalCents, tt.wantSubtot, tt.wantDisc, tt.wantTotal)
			}
			if got.Lines[0].SubtotalCents != int64(got.Lines[0].Quantity)*got.Lines[0].UnitPriceCents-got.Lines[0].DiscountCents {
				t.Errorf("line subtotal = %d", got.Lines[0].SubtotalCents)
			}
			if got.Status != tt.wantStatus {
				t.Errorf("status = %q, want %q", got.Status, tt.wantStatus)
			}
		})
	}
}

func TestPrepareSaleAllocatesFEFOAndFreezesSnapshots(t *testing.T) {
	soldAt := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	lots := []Lot{
		{ID: 1, ProductID: 1, BranchID: 1, Status: LotActive, ExpiresOn: date(2026, 8, 31), QuantityOnHand: 2},
		{ID: 2, ProductID: 1, BranchID: 1, Status: LotActive, ExpiresOn: date(2026, 12, 31), QuantityOnHand: 5},
		{ID: 3, ProductID: 1, BranchID: 1, Status: LotActive, ExpiresOn: date(2026, 5, 31), QuantityOnHand: 10},
		{ID: 4, ProductID: 1, BranchID: 2, Status: LotActive, ExpiresOn: date(2026, 6, 30), QuantityOnHand: 10},
		{ID: 5, ProductID: 1, BranchID: 1, Status: LotQuarantine, ExpiresOn: date(2026, 7, 31), QuantityOnHand: 10},
	}
	base := Sale{
		BranchID: 1, PointOfSaleID: 1, CashSessionID: 1, SoldAt: soldAt, DocType: DocRecibo,
		Lines:    []SaleLine{{ProductID: 1, Quantity: 4, UnitPriceCents: 1000}},
		Payments: []Payment{{Method: PaymentCash, AmountCents: 4000}},
	}
	t.Run("spans two lots in expiry order", func(t *testing.T) {
		before := append([]Lot(nil), lots...)
		got, err := PrepareSale(base, lots)
		if err != nil {
			t.Fatalf("PrepareSale() error = %v", err)
		}
		if len(got.Lines) != 2 {
			t.Fatalf("lines = %+v, want 2 allocations", got.Lines)
		}
		if got.Lines[0].LotID != 1 || got.Lines[0].Quantity != 2 ||
			got.Lines[1].LotID != 2 || got.Lines[1].Quantity != 2 {
			t.Errorf("allocations = %+v, want lot 1 x2 then lot 2 x2", got.Lines)
		}
		if got.SubtotalCents != 4000 || got.TotalCents != 4000 || got.DiscountCents != 0 {
			t.Errorf("totals = %d/%d/%d", got.SubtotalCents, got.DiscountCents, got.TotalCents)
		}
		for i := range lots {
			if lots[i] != before[i] {
				t.Errorf("PrepareSale mutated input lot %d", i)
			}
		}
	})
	t.Run("splits line discount across lots", func(t *testing.T) {
		sale := base
		sale.Lines = []SaleLine{{ProductID: 1, Quantity: 5, UnitPriceCents: 1000, DiscountCents: 1000}}
		sale.Payments = []Payment{{Method: PaymentCash, AmountCents: 4000}}
		got, err := PrepareSale(sale, lots)
		if err != nil {
			t.Fatalf("PrepareSale() error = %v", err)
		}
		if len(got.Lines) != 2 {
			t.Fatalf("lines = %+v", got.Lines)
		}
		if got.Lines[0].DiscountCents != 400 || got.Lines[0].SubtotalCents != 1600 ||
			got.Lines[1].DiscountCents != 600 || got.Lines[1].SubtotalCents != 2400 {
			t.Errorf("split lines = %+v", got.Lines)
		}
		if got.SubtotalCents != 5000 || got.DiscountCents != 1000 || got.TotalCents != 4000 {
			t.Errorf("totals = %d/%d/%d", got.SubtotalCents, got.DiscountCents, got.TotalCents)
		}
	})
	t.Run("insufficient stock", func(t *testing.T) {
		sale := base
		sale.Lines = []SaleLine{{ProductID: 1, Quantity: 8, UnitPriceCents: 1000}}
		sale.Payments = []Payment{{Method: PaymentCash, AmountCents: 8000}}
		if _, err := PrepareSale(sale, lots); !errors.Is(err, ErrInsufficientStock) {
			t.Fatalf("PrepareSale() error = %v, want ErrInsufficientStock", err)
		}
	})
	t.Run("non positive quantity", func(t *testing.T) {
		sale := base
		sale.Lines = []SaleLine{{ProductID: 1, Quantity: 0, UnitPriceCents: 1000}}
		sale.Payments = nil
		if _, err := PrepareSale(sale, lots); !errors.Is(err, ErrQuantityNotPositive) {
			t.Fatalf("PrepareSale() error = %v, want ErrQuantityNotPositive", err)
		}
	})
}
