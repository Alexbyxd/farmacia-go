package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestMovementKindsAndSigns(t *testing.T) {
	tests := []struct {
		kind     MovementKind
		wantSign int
	}{
		{MovementReceipt, 1},
		{MovementSaleReturn, 1},
		{MovementAdjustmentIn, 1},
		{MovementTransferIn, 1},
		{MovementSale, -1},
		{MovementSupplierReturn, -1},
		{MovementAdjustmentOut, -1},
		{MovementTransferOut, -1},
		{MovementExpiryWriteoff, -1},
		{MovementDamage, -1},
		{MovementKind("unknown"), 0},
		{MovementKind(""), 0},
	}
	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			if got := tt.kind.Sign(); got != tt.wantSign {
				t.Errorf("Sign() = %d, want %d", got, tt.wantSign)
			}
			if got := tt.kind.Valid(); got != (tt.wantSign != 0) {
				t.Errorf("Valid() = %v, want %v", got, tt.wantSign != 0)
			}
		})
	}
}

func TestNewMovement(t *testing.T) {
	at := date(2026, 6, 1)
	valid := StockMovement{LotID: 1, BranchID: 1, Kind: MovementReceipt, Quantity: 5, At: at}
	tests := []struct {
		name    string
		mutate  func(*StockMovement)
		wantErr error
	}{
		{name: "valid inbound"},
		{name: "valid outbound", mutate: func(m *StockMovement) { m.Kind, m.Quantity = MovementSale, -2 }},
		{name: "missing lot", mutate: func(m *StockMovement) { m.LotID = 0 }, wantErr: ErrLotRequired},
		{name: "missing branch", mutate: func(m *StockMovement) { m.BranchID = 0 }, wantErr: ErrBranchRequired},
		{name: "invalid kind", mutate: func(m *StockMovement) { m.Kind = "transfer" }, wantErr: ErrInvalidMovementKind},
		{name: "zero quantity", mutate: func(m *StockMovement) { m.Quantity = 0 }, wantErr: ErrQuantityZero},
		{name: "positive outbound", mutate: func(m *StockMovement) { m.Kind, m.Quantity = MovementSale, 1 }, wantErr: ErrInvalidMovementSign},
		{name: "negative inbound", mutate: func(m *StockMovement) { m.Kind, m.Quantity = MovementReceipt, -1 }, wantErr: ErrInvalidMovementSign},
		{name: "missing date", mutate: func(m *StockMovement) { m.At = time.Time{} }, wantErr: ErrDateRequired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := valid
			if tt.mutate != nil {
				tt.mutate(&m)
			}
			_, err := NewMovement(m)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewMovement() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestNextQuantityOnHand(t *testing.T) {
	tests := []struct {
		name    string
		current int
		kind    MovementKind
		delta   int
		want    int
		wantErr error
	}{
		{name: "receipt adds", current: 5, kind: MovementReceipt, delta: 3, want: 8},
		{name: "sale subtracts", current: 5, kind: MovementSale, delta: -2, want: 3},
		{name: "can reach zero", current: 5, kind: MovementAdjustmentOut, delta: -5, want: 0},
		{name: "cannot go negative", current: 5, kind: MovementSale, delta: -6, want: 5, wantErr: ErrInsufficientStock},
		{name: "negative current rejected", current: -1, kind: MovementReceipt, delta: 2, want: -1, wantErr: ErrNegativeStock},
		{name: "zero delta rejected", current: 5, kind: MovementReceipt, delta: 0, want: 5, wantErr: ErrQuantityZero},
		{name: "wrong sign rejected", current: 5, kind: MovementSale, delta: 2, want: 5, wantErr: ErrInvalidMovementSign},
		{name: "unknown kind rejected", current: 5, kind: "other", delta: 2, want: 5, wantErr: ErrInvalidMovementKind},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := StockMovement{LotID: 1, Kind: tt.kind, Quantity: tt.delta}
			got, err := m.NextQuantityOnHand(tt.current)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NextQuantityOnHand() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("NextQuantityOnHand() = %d, want %d", got, tt.want)
			}
		})
	}
}
