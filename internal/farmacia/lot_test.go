package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestNewLot(t *testing.T) {
	expires := time.Date(2027, 3, 31, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		productCode string
		batch       string
		expires     time.Time
		quantity    int
		wantErr     error
	}{
		{
			name:        "valid lot",
			productCode: "7790001",
			batch:       "L-2404",
			expires:     expires,
			quantity:    40,
		},
		{
			name:        "empty quantity is allowed",
			productCode: "7790001",
			batch:       "L-2404",
			expires:     expires,
			quantity:    0,
		},
		{
			name:        "missing product code",
			productCode: " ",
			batch:       "L-2404",
			expires:     expires,
			quantity:    40,
			wantErr:     ErrCodeRequired,
		},
		{
			name:        "missing batch",
			productCode: "7790001",
			batch:       "",
			expires:     expires,
			quantity:    40,
			wantErr:     ErrBatchRequired,
		},
		{
			name:        "missing expiry date",
			productCode: "7790001",
			batch:       "L-2404",
			quantity:    40,
			wantErr:     ErrExpiresRequired,
		},
		{
			name:        "negative quantity",
			productCode: "7790001",
			batch:       "L-2404",
			expires:     expires,
			quantity:    -1,
			wantErr:     ErrQuantityNegative,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewLot(1, tt.productCode, tt.batch, tt.expires, tt.quantity)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewLot() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.ProductCode != tt.productCode || got.Batch != tt.batch || got.Quantity != tt.quantity || !got.Expires.Equal(tt.expires) {
				t.Fatalf("NewLot() = %+v, want product %q batch %q expires %v quantity %d",
					got, tt.productCode, tt.batch, tt.expires, tt.quantity)
			}
		})
	}
}

func TestLotExpired(t *testing.T) {
	expires := time.Date(2027, 3, 31, 0, 0, 0, 0, time.UTC)
	lot := Lot{ID: 1, ProductCode: "7790001", Batch: "L-2404", Expires: expires, Quantity: 10}

	tests := []struct {
		name string
		at   time.Time
		want bool
	}{
		{name: "before expiry day", at: time.Date(2027, 3, 30, 12, 0, 0, 0, time.UTC), want: false},
		{name: "on expiry day", at: time.Date(2027, 3, 31, 23, 59, 0, 0, time.UTC), want: false},
		{name: "day after expiry", at: time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lot.Expired(tt.at); got != tt.want {
				t.Errorf("Expired(%v) = %v, want %v", tt.at, got, tt.want)
			}
		})
	}
}
