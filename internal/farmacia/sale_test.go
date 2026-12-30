package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestNewSale(t *testing.T) {
	date := time.Date(2026, 4, 10, 14, 30, 0, 0, time.UTC)
	valid := SaleLine{ProductCode: "7790001", Quantity: 2, PriceCents: 259900}

	tests := []struct {
		name    string
		date    time.Time
		lines   []SaleLine
		wantErr error
	}{
		{
			name:  "valid sale",
			date:  date,
			lines: []SaleLine{valid},
		},
		{
			name:    "missing date",
			lines:   []SaleLine{valid},
			wantErr: ErrDateRequired,
		},
		{
			name:    "no lines",
			date:    date,
			wantErr: ErrNoLines,
		},
		{
			name:    "line without product code",
			date:    date,
			lines:   []SaleLine{{Quantity: 1, PriceCents: 100}},
			wantErr: ErrCodeRequired,
		},
		{
			name:    "line with zero quantity",
			date:    date,
			lines:   []SaleLine{{ProductCode: "7790001", Quantity: 0, PriceCents: 100}},
			wantErr: ErrQuantityNotPositive,
		},
		{
			name:    "line with negative price",
			date:    date,
			lines:   []SaleLine{{ProductCode: "7790001", Quantity: 1, PriceCents: -1}},
			wantErr: ErrNegativePrice,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewSale(tt.date, tt.lines)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewSale() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if len(got.Lines) != len(tt.lines) {
				t.Fatalf("NewSale() has %d lines, want %d", len(got.Lines), len(tt.lines))
			}
		})
	}
}

func TestSaleTotalCents(t *testing.T) {
	s := Sale{
		Date: time.Date(2026, 4, 10, 14, 30, 0, 0, time.UTC),
		Lines: []SaleLine{
			{ProductCode: "7790001", Quantity: 2, PriceCents: 259900},
			{ProductCode: "7790002", Quantity: 1, PriceCents: 350000},
		},
	}

	if got, want := s.TotalCents(), int64(869800); got != want {
		t.Errorf("TotalCents() = %d, want %d", got, want)
	}
}
