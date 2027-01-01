package farmacia

import (
	"errors"
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestLotStatus(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		wantErr error
	}{
		{name: "active", text: "active"},
		{name: "quarantine", text: "quarantine"},
		{name: "expired", text: "expired"},
		{name: "written off", text: "written_off"},
		{name: "empty", text: "", wantErr: ErrInvalidLotStatus},
		{name: "unknown", text: "lost", wantErr: ErrInvalidLotStatus},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseLotStatus(tt.text)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseLotStatus(%q) error = %v, want %v", tt.text, err, tt.wantErr)
			}
		})
	}
}

func TestNewLot(t *testing.T) {
	expires := date(2027, 3, 31)
	valid := Lot{
		ProductID:       1,
		BranchID:        1,
		BatchNumber:     "L-2404",
		ExpiresOn:       expires,
		InitialQuantity: 40,
		QuantityOnHand:  40,
	}
	tests := []struct {
		name    string
		mutate  func(*Lot)
		wantErr error
	}{
		{name: "valid lot"},
		{name: "zero quantity allowed", mutate: func(l *Lot) { l.InitialQuantity, l.QuantityOnHand = 0, 0 }},
		{name: "missing product", mutate: func(l *Lot) { l.ProductID = 0 }, wantErr: ErrProductRequired},
		{name: "missing branch", mutate: func(l *Lot) { l.BranchID = 0 }, wantErr: ErrBranchRequired},
		{name: "missing batch", mutate: func(l *Lot) { l.BatchNumber = " " }, wantErr: ErrBatchRequired},
		{name: "missing expiry", mutate: func(l *Lot) { l.ExpiresOn = time.Time{} }, wantErr: ErrExpiresRequired},
		{name: "negative cost", mutate: func(l *Lot) { l.ReceivedCostCents = -1 }, wantErr: ErrNegativePrice},
		{name: "negative initial", mutate: func(l *Lot) { l.InitialQuantity = -1 }, wantErr: ErrQuantityNegative},
		{name: "negative cached", mutate: func(l *Lot) { l.QuantityOnHand = -1 }, wantErr: ErrQuantityNegative},
		{name: "bad status", mutate: func(l *Lot) { l.Status = "lost" }, wantErr: ErrInvalidLotStatus},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := valid
			if tt.mutate != nil {
				tt.mutate(&l)
			}
			got, err := NewLot(l)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewLot() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && got.Status != LotActive {
				t.Errorf("NewLot() status = %q, want default %q", got.Status, LotActive)
			}
		})
	}
}

func TestLotExpiredExpiryDayIsValid(t *testing.T) {
	lot := Lot{ExpiresOn: date(2027, 3, 31)}
	tests := []struct {
		name string
		at   time.Time
		want bool
	}{
		{name: "before expiry day", at: time.Date(2027, 3, 30, 12, 0, 0, 0, time.UTC), want: false},
		{name: "on expiry day morning", at: time.Date(2027, 3, 31, 8, 0, 0, 0, time.UTC), want: false},
		{name: "on expiry day end", at: time.Date(2027, 3, 31, 23, 59, 59, 0, time.UTC), want: false},
		{name: "day after expiry", at: date(2027, 4, 1), want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lot.Expired(tt.at); got != tt.want {
				t.Errorf("Expired(%v) = %v, want %v", tt.at, got, tt.want)
			}
		})
	}
}

func TestLotAllocatableRespectsStatusAndExpiry(t *testing.T) {
	at := date(2026, 6, 1)
	tests := []struct {
		name string
		lot  Lot
		want bool
	}{
		{name: "active live lot", lot: Lot{Status: LotActive, ExpiresOn: date(2027, 1, 1), QuantityOnHand: 5}, want: true},
		{name: "expiry day is valid", lot: Lot{Status: LotActive, ExpiresOn: date(2026, 6, 1), QuantityOnHand: 5}, want: true},
		{name: "quarantine skipped", lot: Lot{Status: LotQuarantine, ExpiresOn: date(2027, 1, 1), QuantityOnHand: 5}, want: false},
		{name: "expired status skipped", lot: Lot{Status: LotExpired, ExpiresOn: date(2027, 1, 1), QuantityOnHand: 5}, want: false},
		{name: "written off skipped", lot: Lot{Status: LotWrittenOff, ExpiresOn: date(2027, 1, 1), QuantityOnHand: 5}, want: false},
		{name: "past expiry skipped", lot: Lot{Status: LotActive, ExpiresOn: date(2026, 5, 31), QuantityOnHand: 5}, want: false},
		{name: "empty lot skipped", lot: Lot{Status: LotActive, ExpiresOn: date(2027, 1, 1), QuantityOnHand: 0}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.lot.Allocatable(at); got != tt.want {
				t.Errorf("Allocatable() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAllocateFEFO(t *testing.T) {
	at := date(2026, 6, 1)
	lots := []Lot{
		{ID: 1, ProductID: 1, BranchID: 1, Status: LotActive, ExpiresOn: date(2027, 3, 31), QuantityOnHand: 10},
		{ID: 2, ProductID: 1, BranchID: 1, Status: LotActive, ExpiresOn: date(2026, 9, 30), QuantityOnHand: 4},
		{ID: 3, ProductID: 2, BranchID: 1, Status: LotActive, ExpiresOn: date(2026, 5, 1), QuantityOnHand: 50},
		{ID: 4, ProductID: 1, BranchID: 2, Status: LotActive, ExpiresOn: date(2026, 5, 1), QuantityOnHand: 50},
	}
	tests := []struct {
		name      string
		lots      []Lot
		productID int64
		branchID  int64
		quantity  int
		want      []Allocation
		wantErr   error
	}{
		{
			name: "nearest expiry first then lot id", lots: lots,
			productID: 1, branchID: 1, quantity: 6,
			want: []Allocation{{LotID: 2, Quantity: 4}, {LotID: 1, Quantity: 2}},
		},
		{
			name: "tie on expiry uses lot id",
			lots: []Lot{
				{ID: 9, ProductID: 1, BranchID: 1, Status: LotActive, ExpiresOn: date(2027, 1, 1), QuantityOnHand: 2},
				{ID: 3, ProductID: 1, BranchID: 1, Status: LotActive, ExpiresOn: date(2027, 1, 1), QuantityOnHand: 2},
			},
			productID: 1, branchID: 1, quantity: 3,
			want: []Allocation{{LotID: 3, Quantity: 2}, {LotID: 9, Quantity: 1}},
		},
		{
			name:      "expiry day is still valid",
			lots:      []Lot{{ID: 1, ProductID: 1, BranchID: 1, Status: LotActive, ExpiresOn: date(2026, 6, 1), QuantityOnHand: 5}},
			productID: 1, branchID: 1, quantity: 5,
			want: []Allocation{{LotID: 1, Quantity: 5}},
		},
		{
			name: "skips expired quarantine written off and wrong branch",
			lots: []Lot{
				{ID: 1, ProductID: 1, BranchID: 1, Status: LotActive, ExpiresOn: date(2026, 5, 31), QuantityOnHand: 100},
				{ID: 2, ProductID: 1, BranchID: 1, Status: LotQuarantine, ExpiresOn: date(2027, 1, 1), QuantityOnHand: 100},
				{ID: 3, ProductID: 1, BranchID: 1, Status: LotWrittenOff, ExpiresOn: date(2027, 1, 1), QuantityOnHand: 100},
				{ID: 4, ProductID: 1, BranchID: 2, Status: LotActive, ExpiresOn: date(2027, 1, 1), QuantityOnHand: 100},
				{ID: 5, ProductID: 1, BranchID: 1, Status: LotActive, ExpiresOn: date(2027, 1, 1), QuantityOnHand: 5},
			},
			productID: 1, branchID: 1, quantity: 5,
			want: []Allocation{{LotID: 5, Quantity: 5}},
		},
		{
			name: "insufficient stock", lots: lots,
			productID: 1, branchID: 1, quantity: 15,
			wantErr: ErrInsufficientStock,
		},
		{
			name: "non positive quantity", lots: lots,
			productID: 1, branchID: 1, quantity: 0,
			wantErr: ErrQuantityNotPositive,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := append([]Lot(nil), tt.lots...)
			got, err := AllocateFEFO(tt.lots, tt.productID, tt.branchID, tt.quantity, at)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("AllocateFEFO() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if got != nil {
					t.Errorf("AllocateFEFO() = %v, want no allocations", got)
				}
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("AllocateFEFO() = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("AllocateFEFO()[%d] = %+v, want %+v", i, got[i], tt.want[i])
				}
			}
			for i := range tt.lots {
				if tt.lots[i] != before[i] {
					t.Errorf("AllocateFEFO() mutated input lot %d", i)
				}
			}
		})
	}
}
