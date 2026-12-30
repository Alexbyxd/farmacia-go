package farmacia

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestStockAvailable(t *testing.T) {
	stock := NewStock([]Lot{
		{ID: 1, ProductCode: "A", Batch: "L-1", Expires: date(2027, 3, 31), Quantity: 10},
		{ID: 2, ProductCode: "A", Batch: "L-2", Expires: date(2026, 12, 31), Quantity: 5},
		{ID: 3, ProductCode: "A", Batch: "L-3", Expires: date(2026, 1, 1), Quantity: 7},
		{ID: 4, ProductCode: "B", Batch: "L-4", Expires: date(2027, 3, 31), Quantity: 99},
	})

	tests := []struct {
		name    string
		product string
		at      time.Time
		want    int
	}{
		{name: "counts the live lots of the product", product: "A", at: date(2026, 6, 1), want: 15},
		{name: "an expired lot stops counting", product: "A", at: date(2027, 1, 15), want: 10},
		{name: "other products are not counted", product: "B", at: date(2026, 6, 1), want: 99},
		{name: "unknown product", product: "Z", at: date(2026, 6, 1), want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stock.Available(tt.product, tt.at); got != tt.want {
				t.Errorf("Available(%q, %v) = %d, want %d", tt.product, tt.at, got, tt.want)
			}
		})
	}
}

func TestStockTakeFEFO(t *testing.T) {
	stock := NewStock([]Lot{
		{ID: 1, ProductCode: "A", Batch: "L-1", Expires: date(2027, 3, 31), Quantity: 10},
		{ID: 2, ProductCode: "A", Batch: "L-2", Expires: date(2026, 9, 30), Quantity: 4},
		{ID: 3, ProductCode: "B", Batch: "L-3", Expires: date(2026, 5, 1), Quantity: 50},
	})

	got, err := stock.Take("A", 6, date(2026, 6, 1))
	if err != nil {
		t.Fatalf("Take() error = %v, want nil", err)
	}

	want := []Allocation{{LotID: 2, Quantity: 4}, {LotID: 1, Quantity: 2}}
	if !slices.Equal(got, want) {
		t.Errorf("Take() = %v, want %v", got, want)
	}
	if left := stock.Available("A", date(2026, 6, 1)); left != 8 {
		t.Errorf("Available() after Take() = %d, want 8", left)
	}
}

func TestStockTakeSkipsExpiredLots(t *testing.T) {
	stock := NewStock([]Lot{
		{ID: 1, ProductCode: "A", Batch: "L-1", Expires: date(2026, 1, 1), Quantity: 100},
		{ID: 2, ProductCode: "A", Batch: "L-2", Expires: date(2027, 1, 1), Quantity: 5},
	})

	got, err := stock.Take("A", 5, date(2026, 6, 1))
	if err != nil {
		t.Fatalf("Take() error = %v, want nil", err)
	}
	if want := []Allocation{{LotID: 2, Quantity: 5}}; !slices.Equal(got, want) {
		t.Errorf("Take() = %v, want %v", got, want)
	}
	if left := stock.Available("A", date(2026, 6, 1)); left != 0 {
		t.Errorf("Available() after Take() = %d, want 0", left)
	}
}

func TestStockTakeInsufficientLeavesStockUnchanged(t *testing.T) {
	stock := NewStock([]Lot{
		{ID: 1, ProductCode: "A", Batch: "L-1", Expires: date(2027, 1, 1), Quantity: 5},
		{ID: 2, ProductCode: "A", Batch: "L-2", Expires: date(2027, 6, 1), Quantity: 2},
	})

	got, err := stock.Take("A", 8, date(2026, 6, 1))
	if !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("Take() error = %v, want %v", err, ErrInsufficientStock)
	}
	if got != nil {
		t.Errorf("Take() = %v, want no allocations", got)
	}
	if !strings.Contains(err.Error(), `"A"`) {
		t.Errorf("error %q should name the product", err)
	}
	if left := stock.Available("A", date(2026, 6, 1)); left != 7 {
		t.Errorf("Available() after failed Take() = %d, want 7", left)
	}
	for _, l := range stock.Lots() {
		if l.ID == 1 && l.Quantity != 5 || l.ID == 2 && l.Quantity != 2 {
			t.Errorf("lot %d changed to %d units after a failed Take()", l.ID, l.Quantity)
		}
	}
}

func TestStockTakeRejectsNonPositiveQuantity(t *testing.T) {
	stock := NewStock([]Lot{
		{ID: 1, ProductCode: "A", Batch: "L-1", Expires: date(2027, 1, 1), Quantity: 5},
	})

	for _, units := range []int{0, -3} {
		if _, err := stock.Take("A", units, date(2026, 6, 1)); !errors.Is(err, ErrQuantityNotPositive) {
			t.Errorf("Take(%d) error = %v, want %v", units, err, ErrQuantityNotPositive)
		}
	}
	if left := stock.Available("A", date(2026, 6, 1)); left != 5 {
		t.Errorf("Available() after rejected Take() = %d, want 5", left)
	}
}

func TestStockReceive(t *testing.T) {
	stock := NewStock([]Lot{
		{ID: 1, ProductCode: "A", Batch: "L-1", Expires: date(2027, 3, 31), Quantity: 10},
	})

	// The same lot arriving again adds up on the lot already on hand.
	if err := stock.Receive(Lot{ID: 9, ProductCode: "A", Batch: "L-1", Expires: date(2027, 3, 31), Quantity: 5}); err != nil {
		t.Fatalf("Receive() error = %v, want nil", err)
	}
	if got := stock.Available("A", date(2026, 6, 1)); got != 15 {
		t.Errorf("Available() after receiving the same lot = %d, want 15", got)
	}
	if got := len(stock.Lots()); got != 1 {
		t.Errorf("len(Lots()) after receiving the same lot = %d, want 1", got)
	}

	// Another batch is a new lot.
	if err := stock.Receive(Lot{ID: 2, ProductCode: "A", Batch: "L-2", Expires: date(2027, 3, 31), Quantity: 20}); err != nil {
		t.Fatalf("Receive() error = %v, want nil", err)
	}
	if got := len(stock.Lots()); got != 2 {
		t.Errorf("len(Lots()) after a new batch = %d, want 2", got)
	}

	// Zero units is refused.
	if err := stock.Receive(Lot{ID: 3, ProductCode: "A", Batch: "L-3", Expires: date(2027, 3, 31)}); !errors.Is(err, ErrQuantityNotPositive) {
		t.Errorf("Receive() with zero units error = %v, want %v", err, ErrQuantityNotPositive)
	}
}

func TestNewStockCopiesTheSlice(t *testing.T) {
	lots := []Lot{
		{ID: 1, ProductCode: "A", Batch: "L-1", Expires: date(2027, 3, 31), Quantity: 10},
	}

	stock := NewStock(lots)
	lots[0].Quantity = 999

	if got := stock.Available("A", date(2026, 6, 1)); got != 10 {
		t.Errorf("Available() after the caller changed its slice = %d, want 10", got)
	}
}
