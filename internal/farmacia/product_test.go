package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestDispenseCategory(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		wantErr error
	}{
		{name: "otc", text: "otc"},
		{name: "receta", text: "receta"},
		{name: "archivada", text: "archivada"},
		{name: "valorada", text: "valorada"},
		{name: "restringido", text: "restringido"},
		{name: "empty", text: "", wantErr: ErrInvalidDispenseCategory},
		{name: "unknown", text: "libre", wantErr: ErrInvalidDispenseCategory},
		{name: "case sensitive", text: "OTC", wantErr: ErrInvalidDispenseCategory},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDispenseCategory(tt.text)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseDispenseCategory(%q) error = %v, want %v", tt.text, err, tt.wantErr)
			}
			if tt.wantErr == nil && string(got) != tt.text {
				t.Errorf("ParseDispenseCategory(%q) = %q", tt.text, got)
			}
		})
	}
}

func TestNewProduct(t *testing.T) {
	valid := Product{
		Code:             "7790001",
		Name:             "Ibuprofeno 400mg",
		GenericName:      "Ibuprofeno",
		Form:             "comprimido",
		Strength:         "400mg",
		PackSize:         20,
		DispenseCategory: DispenseOTC,
		MinStock:         5,
		IsActive:         true,
	}

	tests := []struct {
		name    string
		mutate  func(*Product)
		wantErr error
	}{
		{name: "valid product"},
		{name: "valid prescription categories", mutate: func(p *Product) { p.DispenseCategory = DispenseArchivada }},
		{name: "empty code", mutate: func(p *Product) { p.Code = "   " }, wantErr: ErrCodeRequired},
		{name: "blank name", mutate: func(p *Product) { p.Name = "  " }, wantErr: ErrNameRequired},
		{name: "pack size zero", mutate: func(p *Product) { p.PackSize = 0 }, wantErr: ErrInvalidPackSize},
		{name: "negative min stock", mutate: func(p *Product) { p.MinStock = -1 }, wantErr: ErrNegativeMinStock},
		{name: "missing category", mutate: func(p *Product) { p.DispenseCategory = "" }, wantErr: ErrInvalidDispenseCategory},
		{name: "unknown category", mutate: func(p *Product) { p.DispenseCategory = "fiscal" }, wantErr: ErrInvalidDispenseCategory},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := valid
			if tt.mutate != nil {
				tt.mutate(&p)
			}
			got, err := NewProduct(p)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewProduct() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.GenericName != p.GenericName || got.DispenseCategory != p.DispenseCategory || got.Form != p.Form || got.Strength != p.Strength {
				t.Errorf("NewProduct() lost ADCI/category fields: %+v", got)
			}
			if got.Unit != "unit" {
				t.Errorf("NewProduct() Unit = %q, want default %q", got.Unit, "unit")
			}
		})
	}
}

func TestNewPrice(t *testing.T) {
	at := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		price   Price
		wantErr error
	}{
		{name: "valid", price: Price{ProductID: 1, PriceCents: 259900, ValidFrom: at}},
		{name: "zero price", price: Price{ProductID: 1, PriceCents: 0, ValidFrom: at}},
		{name: "missing product", price: Price{PriceCents: 100, ValidFrom: at}, wantErr: ErrProductRequired},
		{name: "negative", price: Price{ProductID: 1, PriceCents: -1, ValidFrom: at}, wantErr: ErrNegativePrice},
		{name: "missing date", price: Price{ProductID: 1, PriceCents: 100}, wantErr: ErrDateRequired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewPrice(tt.price)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewPrice() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestCurrentPriceUsesLatestValidFrom(t *testing.T) {
	jan := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	mar := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	apr := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		prices []Price
		wantID int64
		wantOK bool
	}{
		{name: "empty", prices: nil, wantOK: false},
		{name: "single", prices: []Price{{ID: 1, PriceCents: 100, ValidFrom: jan}}, wantID: 1, wantOK: true},
		{
			name: "unordered history picks latest date",
			prices: []Price{
				{ID: 2, PriceCents: 200, ValidFrom: mar},
				{ID: 1, PriceCents: 100, ValidFrom: jan},
				{ID: 3, PriceCents: 300, ValidFrom: apr},
			},
			wantID: 3, wantOK: true,
		},
		{
			name: "same date picks highest id",
			prices: []Price{
				{ID: 9, PriceCents: 100, ValidFrom: mar},
				{ID: 4, PriceCents: 200, ValidFrom: mar},
			},
			wantID: 9, wantOK: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := CurrentPrice(tt.prices)
			if ok != tt.wantOK {
				t.Fatalf("CurrentPrice() ok = %v, want %v", ok, tt.wantOK)
			}
			if ok && got.ID != tt.wantID {
				t.Errorf("CurrentPrice() id = %d, want %d", got.ID, tt.wantID)
			}
		})
	}
}

func TestProductBoxes(t *testing.T) {
	p := Product{PackSize: 20}
	tests := []struct {
		units, boxes, loose int
	}{
		{0, 0, 0},
		{19, 0, 19},
		{20, 1, 0},
		{53, 2, 13},
	}
	for _, tt := range tests {
		boxes, loose := p.Boxes(tt.units)
		if boxes != tt.boxes || loose != tt.loose {
			t.Errorf("Boxes(%d) = %d, %d; want %d, %d", tt.units, boxes, loose, tt.boxes, tt.loose)
		}
	}
	if got := p.BoxPriceCents(100); got != 2000 {
		t.Errorf("BoxPriceCents(100) = %d, want 2000", got)
	}
}
