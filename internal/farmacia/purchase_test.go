package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestNewPurchase(t *testing.T) {
	date := time.Date(2026, 4, 10, 0, 0, 0, 0, time.UTC)
	expires := time.Date(2027, 3, 31, 0, 0, 0, 0, time.UTC)
	valid := PurchaseLine{ProductCode: "7790001", Batch: "L-2404", Expires: expires, Quantity: 60, PurchaseCents: 150000}

	tests := []struct {
		name     string
		supplier string
		date     time.Time
		lines    []PurchaseLine
		wantErr  error
	}{
		{
			name:     "valid purchase",
			supplier: "Droguería Norte",
			date:     date,
			lines:    []PurchaseLine{valid},
		},
		{
			name:     "missing supplier",
			supplier: " ",
			date:     date,
			lines:    []PurchaseLine{valid},
			wantErr:  ErrSupplierRequired,
		},
		{
			name:     "missing date",
			supplier: "Droguería Norte",
			lines:    []PurchaseLine{valid},
			wantErr:  ErrDateRequired,
		},
		{
			name:     "no lines",
			supplier: "Droguería Norte",
			date:     date,
			wantErr:  ErrNoLines,
		},
		{
			name:     "line without product code",
			supplier: "Droguería Norte",
			date:     date,
			lines:    []PurchaseLine{{Batch: "L-1", Expires: expires, Quantity: 1, PurchaseCents: 1}},
			wantErr:  ErrCodeRequired,
		},
		{
			name:     "line with zero quantity",
			supplier: "Droguería Norte",
			date:     date,
			lines:    []PurchaseLine{{ProductCode: "7790001", Batch: "L-1", Expires: expires, Quantity: 0, PurchaseCents: 1}},
			wantErr:  ErrQuantityNotPositive,
		},
		{
			name:     "line with negative cost",
			supplier: "Droguería Norte",
			date:     date,
			lines:    []PurchaseLine{{ProductCode: "7790001", Batch: "L-1", Expires: expires, Quantity: 1, PurchaseCents: -1}},
			wantErr:  ErrNegativePrice,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewPurchase(tt.supplier, tt.date, tt.lines)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewPurchase() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Supplier != tt.supplier || len(got.Lines) != len(tt.lines) {
				t.Fatalf("NewPurchase() = %+v, want supplier %q with %d lines", got, tt.supplier, len(tt.lines))
			}
		})
	}
}

func TestPurchaseTotalCents(t *testing.T) {
	p := Purchase{
		Supplier: "Droguería Norte",
		Lines: []PurchaseLine{
			{ProductCode: "7790001", Quantity: 60, PurchaseCents: 150000},
			{ProductCode: "7790002", Quantity: 3, PurchaseCents: 259900},
		},
	}

	if got, want := p.TotalCents(), int64(9779700); got != want {
		t.Errorf("TotalCents() = %d, want %d", got, want)
	}
}
