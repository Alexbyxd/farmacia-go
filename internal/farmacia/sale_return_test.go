package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestNewSaleReturn(t *testing.T) {
	at := time.Date(2026, 6, 2, 12, 0, 0, 0, time.UTC)
	validLine := SaleReturnLine{SaleLineID: 10, ProductID: 1, LotID: 5, Quantity: 2, UnitPriceCents: 1500}
	valid := SaleReturn{
		SaleID: 1, BranchID: 1, ReturnedAt: at, Reason: "cliente",
		Restock: true, Lines: []SaleReturnLine{validLine},
	}
	tests := []struct {
		name     string
		mutate   func(*SaleReturn)
		wantErr  error
		wantKind MovementKind
		wantTot  int64
	}{
		{name: "valid with restock", wantKind: MovementDamage, wantTot: 3000},
		{name: "valid without restock uses expiry writeoff", mutate: func(r *SaleReturn) {
			r.Restock, r.WriteoffKind = false, MovementExpiryWriteoff
		}, wantKind: MovementExpiryWriteoff, wantTot: 3000},
		{name: "without restock defaults to damage", mutate: func(r *SaleReturn) { r.Restock = false }, wantKind: MovementDamage, wantTot: 3000},
		{name: "invalid writeoff kind", mutate: func(r *SaleReturn) {
			r.Restock, r.WriteoffKind = false, MovementSale
		}, wantErr: ErrInvalidWriteoffKind},
		{name: "missing sale", mutate: func(r *SaleReturn) { r.SaleID = 0 }, wantErr: ErrSaleRequired},
		{name: "negative branch", mutate: func(r *SaleReturn) { r.BranchID = -1 }, wantErr: ErrBranchRequired},
		{name: "missing date", mutate: func(r *SaleReturn) { r.ReturnedAt = time.Time{} }, wantErr: ErrDateRequired},
		{name: "no lines", mutate: func(r *SaleReturn) { r.Lines = nil }, wantErr: ErrNoLines},
		{name: "line missing sale line", mutate: func(r *SaleReturn) { r.Lines[0].SaleLineID = 0 }, wantErr: ErrSaleLineRequired},
		{name: "line zero quantity", mutate: func(r *SaleReturn) { r.Lines[0].Quantity = 0 }, wantErr: ErrQuantityNotPositive},
		{name: "line negative price", mutate: func(r *SaleReturn) { r.Lines[0].UnitPriceCents = -1 }, wantErr: ErrNegativePrice},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := valid
			r.Lines = append([]SaleReturnLine(nil), valid.Lines...)
			if tt.mutate != nil {
				tt.mutate(&r)
			}
			got, err := NewSaleReturn(r)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewSaleReturn() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.TotalCents != tt.wantTot || got.Lines[0].SubtotalCents != tt.wantTot {
				t.Errorf("totals = total %d line %d, want %d", got.TotalCents, got.Lines[0].SubtotalCents, tt.wantTot)
			}
			if got.WriteoffKind != tt.wantKind {
				t.Errorf("writeoff kind = %q, want %q", got.WriteoffKind, tt.wantKind)
			}
		})
	}
}
