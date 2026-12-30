package farmacia

import (
	"errors"
	"testing"
)

func TestNewProduct(t *testing.T) {
	tests := []struct {
		name       string
		code       string
		product    string
		priceCents int64
		packSize   int
		wantErr    error
	}{
		{
			name:       "valid product",
			code:       "7790001",
			product:    "Ibuprofeno 400mg",
			priceCents: 259900,
			packSize:   20,
		},
		{
			name:       "product sold by unit",
			code:       "7790002",
			product:    "Alcohol en gel 500ml",
			priceCents: 350000,
			packSize:   1,
		},
		{
			name:       "empty code",
			code:       "   ",
			product:    "Ibuprofeno 400mg",
			priceCents: 259900,
			packSize:   20,
			wantErr:    ErrCodeRequired,
		},
		{
			name:       "blank name",
			code:       "7790001",
			product:    "  ",
			priceCents: 259900,
			packSize:   20,
			wantErr:    ErrNameRequired,
		},
		{
			name:       "negative price",
			code:       "7790001",
			product:    "Ibuprofeno 400mg",
			priceCents: -1,
			packSize:   20,
			wantErr:    ErrNegativePrice,
		},
		{
			name:       "pack size zero",
			code:       "7790001",
			product:    "Ibuprofeno 400mg",
			priceCents: 259900,
			packSize:   0,
			wantErr:    ErrInvalidPackSize,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewProduct(tt.code, tt.product, tt.priceCents, tt.packSize)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewProduct() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Code != tt.code || got.Name != tt.product || got.PriceCents != tt.priceCents || got.PackSize != tt.packSize {
				t.Fatalf("NewProduct() = %+v, want code %q name %q price %d pack %d",
					got, tt.code, tt.product, tt.priceCents, tt.packSize)
			}
		})
	}
}

func TestProductBoxes(t *testing.T) {
	p := Product{Code: "7790001", Name: "Ibuprofeno 400mg", PriceCents: 100, PackSize: 20}

	tests := []struct {
		units int
		boxes int
		loose int
	}{
		{units: 0, boxes: 0, loose: 0},
		{units: 19, boxes: 0, loose: 19},
		{units: 20, boxes: 1, loose: 0},
		{units: 53, boxes: 2, loose: 13},
	}

	for _, tt := range tests {
		boxes, loose := p.Boxes(tt.units)
		if boxes != tt.boxes || loose != tt.loose {
			t.Errorf("Boxes(%d) = %d boxes, %d loose; want %d, %d", tt.units, boxes, loose, tt.boxes, tt.loose)
		}
	}

	if got, want := p.BoxPriceCents(), int64(2000); got != want {
		t.Errorf("BoxPriceCents() = %d, want %d", got, want)
	}
}
