package main

import (
	"errors"
	"image/color"
	"path/filepath"
	"testing"
	"time"

	"farmacia-go/internal/farmacia"
	"farmacia-go/internal/storage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestParsePesosToCents(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		want    int64
		wantErr bool
	}{
		{name: "whole pesos", text: "2599", want: 259900},
		{name: "comma decimals", text: "2599,50", want: 259950},
		{name: "dot decimals", text: "2599.50", want: 259950},
		{name: "one decimal rounds to cent", text: "2599.5", want: 259950},
		{name: "zero", text: "0", want: 0},
		{name: "spaces around", text: "  12,34  ", want: 1234},
		{name: "empty", text: "", wantErr: true},
		{name: "not a number", text: "abc", wantErr: true},
		{name: "two decimal separators", text: "1.2.3", wantErr: true},
		{name: "comma and dot mixed", text: "1,2.3", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePesosToCents(tt.text)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parsePesosToCents(%q) = %d, want error", tt.text, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parsePesosToCents(%q) error = %v, want nil", tt.text, err)
			}
			if got != tt.want {
				t.Errorf("parsePesosToCents(%q) = %d, want %d", tt.text, got, tt.want)
			}
		})
	}
}

func TestUserMessage(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "code required", err: farmacia.ErrCodeRequired, want: "El código es obligatorio."},
		{name: "name required", err: farmacia.ErrNameRequired, want: "El nombre es obligatorio."},
		{name: "negative price", err: farmacia.ErrNegativePrice, want: "El precio no puede ser negativo."},
		{name: "invalid pack size", err: farmacia.ErrInvalidPackSize, want: "Las unidades por caja deben ser al menos 1."},
		{name: "not found", err: storage.ErrNotFound, want: "El producto ya no existe."},
		{name: "unknown", err: errors.New("otro error"), want: "otro error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := userMessage(tt.err); got != tt.want {
				t.Errorf("userMessage(%v) = %q, want %q", tt.err, got, tt.want)
			}
		})
	}
}

func TestFormatCentsToPesos(t *testing.T) {
	tests := []struct {
		cents int64
		want  string
	}{
		{cents: 259900, want: "2599,00"},
		{cents: 0, want: "0,00"},
		{cents: 5, want: "0,05"},
		{cents: 50, want: "0,50"},
		{cents: 123456789, want: "1234567,89"},
		{cents: -150, want: "-1,50"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := formatCentsToPesos(tt.cents); got != tt.want {
				t.Errorf("formatCentsToPesos(%d) = %q, want %q", tt.cents, got, tt.want)
			}
		})
	}
}

func TestFormatPesos(t *testing.T) {
	tests := []struct {
		cents int64
		want  string
	}{
		{cents: 259900, want: "$ 2.599,00"},
		{cents: 1249900, want: "$ 12.499,00"},
		{cents: 0, want: "$ 0,00"},
		{cents: -150, want: "$ -1,50"},
	}
	for _, tt := range tests {
		if got := formatPesos(tt.cents); got != tt.want {
			t.Errorf("formatPesos(%d) = %q, want %q", tt.cents, got, tt.want)
		}
	}
}

func TestStockSummary(t *testing.T) {
	tests := []struct {
		stock, pack int
		want        string
	}{
		{stock: 260, pack: 20, want: "260 u. · 13 cajas"},
		{stock: 8, pack: 10, want: "8 u. · 8 sueltas"},
		{stock: 53, pack: 20, want: "53 u. · 2 cajas + 13 sueltas"},
		{stock: 0, pack: 10, want: "0 u. · 0 sueltas"},
	}
	for _, tt := range tests {
		if got := stockSummary(tt.stock, tt.pack); got != tt.want {
			t.Errorf("stockSummary(%d, %d) = %q, want %q", tt.stock, tt.pack, got, tt.want)
		}
	}
}

func TestIsLowStock(t *testing.T) {
	if !isLowStock(8, 10) {
		t.Error("8 units with a minimum of 10 should be low stock")
	}
	if !isLowStock(10, 10) {
		t.Error("stock at the minimum should be low stock")
	}
	if isLowStock(30, 20) {
		t.Error("30 units with a minimum of 20 is not low stock")
	}
}

func TestDispenseCategoryLabel(t *testing.T) {
	tests := []struct {
		category farmacia.DispenseCategory
		want     string
	}{
		{farmacia.DispenseOTC, "venta libre"},
		{farmacia.DispenseReceta, "receta médica"},
		{farmacia.DispenseArchivada, "receta archivada (psicotrópico)"},
		{farmacia.DispenseValorada, "receta valorada (estupefaciente)"},
		{farmacia.DispenseRestringido, "uso restringido"},
	}
	for _, tt := range tests {
		if got := dispenseCategoryLabel(tt.category); got != tt.want {
			t.Errorf("dispenseCategoryLabel(%q) = %q, want %q", tt.category, got, tt.want)
		}
	}
}

func TestLotStatusLabel(t *testing.T) {
	tests := []struct {
		status farmacia.LotStatus
		want   string
	}{
		{farmacia.LotActive, "Activo"},
		{farmacia.LotQuarantine, "Cuarentena"},
		{farmacia.LotExpired, "Vencido"},
		{farmacia.LotWrittenOff, "Dado de baja"},
	}
	for _, tt := range tests {
		if got := lotStatusLabel(tt.status); got != tt.want {
			t.Errorf("lotStatusLabel(%q) = %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestLotExpiryAndDaysLabels(t *testing.T) {
	expires := time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC)
	if got := lotExpiryLabel(expires); got != "15/03/2027" {
		t.Errorf("lotExpiryLabel = %q, want %q", got, "15/03/2027")
	}
	now := time.Date(2027, 3, 1, 23, 59, 0, 0, time.UTC)
	tests := []struct {
		name    string
		expires time.Time
		want    string
	}{
		{name: "future", expires: time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC), want: "Vence en 14 días"},
		{name: "tomorrow", expires: time.Date(2027, 3, 2, 0, 0, 0, 0, time.UTC), want: "Vence mañana"},
		{name: "today", expires: time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC), want: "Vence hoy"},
		{name: "yesterday", expires: time.Date(2027, 2, 28, 0, 0, 0, 0, time.UTC), want: "Venció ayer"},
		{name: "past", expires: time.Date(2027, 2, 25, 0, 0, 0, 0, time.UTC), want: "Vencido hace 4 días"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lotDaysToExpiryLabel(tt.expires, now); got != tt.want {
				t.Errorf("lotDaysToExpiryLabel = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNextPriceValidFrom(t *testing.T) {
	now := time.Date(2027, 3, 1, 10, 0, 0, 0, time.UTC)
	if got := nextPriceValidFrom(now, nil); !got.Equal(now) {
		t.Errorf("without history = %v, want %v", got, now)
	}
	past := []farmacia.Price{{ID: 1, ValidFrom: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)}}
	if got := nextPriceValidFrom(now, past); !got.Equal(now) {
		t.Errorf("with older price = %v, want %v", got, now)
	}
	future := time.Date(2027, 3, 1, 11, 0, 0, 0, time.UTC)
	rows := []farmacia.Price{{ID: 1, ValidFrom: future}}
	if got := nextPriceValidFrom(now, rows); !got.Equal(future.Add(time.Nanosecond)) {
		t.Errorf("with future price = %v, want %v", got, future.Add(time.Nanosecond))
	}
}

func TestBuildProductRowsUsesSelectedBranchLotsAndCurrentPrice(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	products := []farmacia.Product{
		{ID: 1, Code: "FAR-1", Name: "Ibuprofeno", GenericName: "Ibuprofeno", PackSize: 20, DispenseCategory: farmacia.DispenseOTC, IsActive: true},
		{ID: 2, Code: "FAR-2", Name: "Loratadina", GenericName: "Loratadina", PackSize: 10, DispenseCategory: farmacia.DispenseOTC, IsActive: true},
	}
	lots := []farmacia.Lot{
		{ID: 1, ProductID: 1, BranchID: 1, BatchNumber: "L-1", ExpiresOn: time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC), QuantityOnHand: 120, Status: farmacia.LotActive},
		{ID: 2, ProductID: 1, BranchID: 1, BatchNumber: "L-2", ExpiresOn: time.Date(2027, 8, 1, 0, 0, 0, 0, time.UTC), QuantityOnHand: 140, Status: farmacia.LotActive},
		{ID: 3, ProductID: 1, BranchID: 1, BatchNumber: "L-OLD", ExpiresOn: time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC), QuantityOnHand: 50, Status: farmacia.LotActive},
		{ID: 4, ProductID: 2, BranchID: 1, BatchNumber: "L-3", ExpiresOn: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), QuantityOnHand: 8, Status: farmacia.LotActive},
		{ID: 5, ProductID: 1, BranchID: 2, BatchNumber: "L-B2", ExpiresOn: time.Date(2027, 5, 1, 0, 0, 0, 0, time.UTC), QuantityOnHand: 500, Status: farmacia.LotActive},
	}
	prices := []farmacia.Price{
		{ID: 1, ProductID: 1, PriceCents: 259900, ValidFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{ID: 2, ProductID: 1, PriceCents: 270000, ValidFrom: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)},
		{ID: 3, ProductID: 2, PriceCents: 215000, ValidFrom: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)},
	}
	rows := buildProductRows(products, lots, prices, now, 1)
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	if rows[0].Stock != 260 {
		t.Errorf("available stock in branch 1 = %d, want 260 (expired and other branch excluded)", rows[0].Stock)
	}
	if len(rows[0].Lots) != 3 {
		t.Errorf("lots = %d, want the 3 real lots of branch 1", len(rows[0].Lots))
	}
	if rows[0].Lots[0].ID != 3 {
		t.Errorf("first lot = %d, want the earliest expiry (lot 3)", rows[0].Lots[0].ID)
	}
	if rows[0].PriceCents != 270000 {
		t.Errorf("current price = %d, want 270000", rows[0].PriceCents)
	}
	if rows[1].Stock != 8 {
		t.Errorf("lot expiring today is still valid; stock = %d, want 8", rows[1].Stock)
	}
	if rows[1].PriceCents != 215000 {
		t.Errorf("second current price = %d, want 215000", rows[1].PriceCents)
	}

	branch2 := buildProductRows(products, lots, prices, now, 2)
	if branch2[0].Stock != 500 || len(branch2[0].Lots) != 1 {
		t.Errorf("branch 2 product 1 = stock %d, lots %d; want 500, 1", branch2[0].Stock, len(branch2[0].Lots))
	}
	if branch2[1].Stock != 0 || len(branch2[1].Lots) != 0 {
		t.Errorf("branch 2 product 2 = stock %d, lots %d; want 0, 0", branch2[1].Stock, len(branch2[1].Lots))
	}
}

func TestProductsModelBranchSelectorDrivesStockAndLots(t *testing.T) {
	data := catalogData{
		Products: []farmacia.Product{
			{ID: 1, Code: "FAR-1", Name: "Ibuprofeno", GenericName: "Ibuprofeno", PackSize: 20, DispenseCategory: farmacia.DispenseOTC},
		},
		Lots: []farmacia.Lot{
			{ID: 1, ProductID: 1, BranchID: 10, BatchNumber: "B1", ExpiresOn: time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC), QuantityOnHand: 10, Status: farmacia.LotActive},
			{ID: 2, ProductID: 1, BranchID: 20, BatchNumber: "B2", ExpiresOn: time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC), QuantityOnHand: 40, Status: farmacia.LotActive},
		},
		Prices: []farmacia.Price{{ID: 1, ProductID: 1, PriceCents: 259900, ValidFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}},
		Branches: []farmacia.Branch{
			{ID: 10, Code: "CASA", Name: "Casa central", IsActive: true},
			{ID: 20, Code: "SOPO", Name: "Sucursal Sopocachi", IsActive: true},
		},
		Laboratories: []farmacia.Laboratory{{ID: 1, Name: "Genfar"}},
	}
	model := newProductsModel(nil, data)
	if got := model.branch.Get(); got != "10" {
		t.Fatalf("initial branch = %q, want %q", got, "10")
	}
	rows := model.rows.Get()
	if len(rows) != 1 || rows[0].Stock != 10 || len(rows[0].Lots) != 1 || rows[0].Lots[0].BatchNumber != "B1" {
		t.Fatalf("branch 10 rows = %+v", rows)
	}
	if rows[0].BranchName != "Casa central" {
		t.Errorf("branch name = %q, want Casa central", rows[0].BranchName)
	}
	model.branch.Set("20")
	rows = model.rows.Get()
	if len(rows) != 1 || rows[0].Stock != 40 || len(rows[0].Lots) != 1 || rows[0].Lots[0].BatchNumber != "B2" {
		t.Fatalf("branch 20 rows = %+v", rows)
	}
	if rows[0].BranchName != "Sucursal Sopocachi" {
		t.Errorf("branch name = %q, want Sucursal Sopocachi", rows[0].BranchName)
	}
}

func TestFilterCatalog(t *testing.T) {
	rows := []productRow{
		{Product: farmacia.Product{Code: "FAR-00414", Name: "Amoxicilina", GenericName: "Amoxicilina trihidrato", PackSize: 14}, LaboratoryName: "Genfar", PriceCents: 648000},
		{Product: farmacia.Product{Code: "FAR-00412", Name: "Ibuprofeno", PackSize: 20}, PriceCents: 259900},
		{Product: farmacia.Product{Code: "FAR-00416", Name: "Loratadina", PackSize: 10}, PriceCents: 215000},
		{Product: farmacia.Product{Code: "FAR-00420", Name: "Protector solar", PackSize: 6}, PriceCents: 1249900},
	}

	byCode := filterCatalog(rows, catalogFilters{Sort: "code", PageSize: 2, Page: 2})
	if byCode.Total != 4 || byCode.Matches != 4 || byCode.Page != 2 || byCode.PageCount != 2 {
		t.Fatalf("by code page 2 = %+v", byCode)
	}
	if len(byCode.Rows) != 2 || byCode.Rows[0].Product.Code != "FAR-00416" || byCode.Rows[1].Product.Code != "FAR-00420" {
		t.Errorf("by code page 2 rows = %+v", byCode.Rows)
	}
	if byCode.First != 3 || byCode.Last != 4 {
		t.Errorf("range = %d-%d, want 3-4", byCode.First, byCode.Last)
	}

	byPrice := filterCatalog(rows, catalogFilters{Sort: "price", PageSize: 10, Page: 1})
	if byPrice.Rows[0].Product.Code != "FAR-00416" || byPrice.Rows[3].Product.Code != "FAR-00420" {
		t.Errorf("by price order = %+v", byPrice.Rows)
	}

	byName := filterCatalog(rows, catalogFilters{Sort: "name", PageSize: 10, Page: 1})
	if byName.Rows[0].Product.Name != "Amoxicilina" || byName.Rows[3].Product.Name != "Protector solar" {
		t.Errorf("by name order = %+v", byName.Rows)
	}

	filtered := filterCatalog(rows, catalogFilters{Query: "lorat", PackSize: "10", Sort: "code", PageSize: 10, Page: 1})
	if filtered.Total != 4 || filtered.Matches != 1 || len(filtered.Rows) != 1 || filtered.Rows[0].Product.Code != "FAR-00416" {
		t.Errorf("filtered = %+v", filtered)
	}

	byPack := filterCatalog(rows, catalogFilters{PackSize: "20", Sort: "name", PageSize: 10, Page: 1})
	if byPack.Matches != 1 || byPack.Rows[0].Product.Code != "FAR-00412" {
		t.Errorf("by pack = %+v", byPack)
	}

	byGeneric := filterCatalog(rows, catalogFilters{Query: "trihidrato", Sort: "code", PageSize: 10, Page: 1})
	if byGeneric.Matches != 1 || byGeneric.Rows[0].Product.Code != "FAR-00414" {
		t.Errorf("by generic name = %+v", byGeneric)
	}
	byLab := filterCatalog(rows, catalogFilters{Query: "genfar", Sort: "code", PageSize: 10, Page: 1})
	if byLab.Matches != 1 || byLab.Rows[0].Product.Code != "FAR-00414" {
		t.Errorf("by laboratory = %+v", byLab)
	}

	empty := filterCatalog(rows, catalogFilters{Query: "nada", Sort: "code", PageSize: 10, Page: 5})
	if empty.Matches != 0 || empty.Page != 1 || empty.PageCount != 1 || empty.First != 0 || empty.Last != 0 || len(empty.Rows) != 0 {
		t.Errorf("empty = %+v", empty)
	}

	clamped := filterCatalog(rows, catalogFilters{Sort: "code", PageSize: 2, Page: 99})
	if clamped.Page != 2 || clamped.Rows[0].Product.Code != "FAR-00416" {
		t.Errorf("clamped page = %+v", clamped)
	}
}

func TestPackSizes(t *testing.T) {
	products := []farmacia.Product{
		{Code: "A", PackSize: 20},
		{Code: "B", PackSize: 8},
	}
	got := packSizes(products)
	want := []int{6, 8, 10, 12, 14, 20, 30}
	if len(got) != len(want) {
		t.Fatalf("packSizes = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("packSizes = %v, want %v", got, want)
		}
	}
}

func TestSaveProductStoresCatalogueFieldsAndAppendsPriceHistory(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "farmacia.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	model := newProductsModel(store, catalogData{})
	form := productForm{
		Code:              "FAR-100",
		Name:              "Ibuprofeno 400 mg",
		GenericName:       "Ibuprofeno",
		DispenseCategory:  string(farmacia.DispenseReceta),
		Laboratory:        "Genfar",
		Form:              "Tableta",
		Strength:          "400 mg",
		PackSize:          "20",
		Unit:              "tableta",
		RegistroSanitario: "RS-123",
		MinStock:          "10",
		Price:             "25,99",
		IsActive:          true,
	}
	if err := model.saveProduct(form); err != nil {
		t.Fatalf("save new product: %v", err)
	}
	products, err := store.Products()
	if err != nil || len(products) != 1 {
		t.Fatalf("products = %v, err = %v", products, err)
	}
	product := products[0]
	if product.Code != "FAR-100" || product.Name != "Ibuprofeno 400 mg" ||
		product.GenericName != "Ibuprofeno" || product.DispenseCategory != farmacia.DispenseReceta ||
		product.Form != "Tableta" || product.Strength != "400 mg" || product.PackSize != 20 ||
		product.Unit != "tableta" || product.RegistroSanitario != "RS-123" || product.MinStock != 10 {
		t.Errorf("stored product = %+v", product)
	}
	labs, err := store.Laboratories()
	if err != nil || len(labs) != 1 || labs[0].Name != "Genfar" || product.LaboratoryID != labs[0].ID {
		t.Fatalf("laboratories = %v, product lab id = %d, err = %v", labs, product.LaboratoryID, err)
	}
	history, err := store.PriceHistory(product.ID)
	if err != nil || len(history) != 1 || history[0].PriceCents != 2599 {
		t.Fatalf("price history = %v, err = %v", history, err)
	}

	edit := form
	edit.ID = product.ID
	edit.Barcode = product.Barcode
	edit.Name = "Ibuprofeno 400 mg c/20"
	edit.Price = "27,50"
	if err := model.saveProduct(edit); err != nil {
		t.Fatalf("save edit with new price: %v", err)
	}
	history, err = store.PriceHistory(product.ID)
	if err != nil || len(history) != 2 {
		t.Fatalf("price history after edit = %v, err = %v", history, err)
	}
	if history[0].PriceCents != 2599 || history[1].PriceCents != 2750 {
		t.Errorf("price history changed = %+v", history)
	}
	if !history[1].ValidFrom.After(history[0].ValidFrom) {
		t.Errorf("new price valid_from %v is not after %v", history[1].ValidFrom, history[0].ValidFrom)
	}

	edit.Price = ""
	edit.MinStock = "15"
	if err := model.saveProduct(edit); err != nil {
		t.Fatalf("save edit without new price: %v", err)
	}
	history, err = store.PriceHistory(product.ID)
	if err != nil || len(history) != 2 {
		t.Fatalf("price history after edit without price = %v, err = %v", history, err)
	}
	updated, err := store.Product(product.ID)
	if err != nil || updated.MinStock != 15 || updated.Name != "Ibuprofeno 400 mg c/20" {
		t.Errorf("updated product = %+v, err = %v", updated, err)
	}
	labs, err = store.Laboratories()
	if err != nil || len(labs) != 1 {
		t.Errorf("laboratories after editing same name = %v, err = %v", labs, err)
	}
}

func TestSidebarColorsFollowTheme(t *testing.T) {
	family := appTheme()
	if got := sidebarMutedColor(family.Light); got != fluidui.RGB(0x9fb0a8) {
		t.Errorf("light sidebar muted = %v, want #9fb0a8", got)
	}
	if got := sidebarMutedColor(family.Dark); got != fluidui.RGB(0x90a5b8) {
		t.Errorf("dark sidebar muted = %v, want #90a5b8", got)
	}
	if bg, ink := sidebarBrandColors(family.Light); bg != family.Light.SidebarPrimary || ink != family.Light.Accent {
		t.Errorf("light brand colors = %v/%v, want %v/%v", bg, ink, family.Light.SidebarPrimary, family.Light.Accent)
	}
	if bg, ink := sidebarBrandColors(family.Dark); bg != family.Dark.SidebarPrimary || ink != family.Dark.Primary {
		t.Errorf("dark brand colors = %v/%v, want %v/%v", bg, ink, family.Dark.SidebarPrimary, family.Dark.Primary)
	}
}

func TestRowActionPalette(t *testing.T) {
	family := appTheme()
	clear := color.NRGBA{}
	tests := []struct {
		name          string
		theme         fluidui.Theme
		remove, hover bool
		want          [3]color.NRGBA
	}{
		{
			name: "edit light", theme: family.Light,
			want: [3]color.NRGBA{family.Light.Card, family.Light.Border, family.Light.Foreground},
		},
		{
			name: "edit light hover", theme: family.Light, hover: true,
			want: [3]color.NRGBA{fluidui.RGB(0xf0f6f2), family.Light.Input, family.Light.Foreground},
		},
		{
			name: "delete light", theme: family.Light, remove: true,
			want: [3]color.NRGBA{family.Light.Card, fluidui.RGB(0xe3a7a1), family.Light.Destructive},
		},
		{
			name: "delete light hover", theme: family.Light, remove: true, hover: true,
			want: [3]color.NRGBA{fluidui.RGB(0xfdecea), family.Light.Destructive, fluidui.RGB(0x8f1c13)},
		},
		{
			name: "edit dark", theme: family.Dark,
			want: [3]color.NRGBA{clear, clear, family.Dark.MutedForeground},
		},
		{
			name: "edit dark hover", theme: family.Dark, hover: true,
			want: [3]color.NRGBA{fluidui.RGB(0x142230), clear, family.Dark.Foreground},
		},
		{
			name: "delete dark", theme: family.Dark, remove: true,
			want: [3]color.NRGBA{clear, clear, family.Dark.Destructive},
		},
		{
			name: "delete dark hover", theme: family.Dark, remove: true, hover: true,
			want: [3]color.NRGBA{fluidui.RGB(0x32191d), clear, fluidui.RGB(0xfca5a5)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bg, border, ink := rowActionPalette(tt.theme, tt.remove, tt.hover)
			got := [3]color.NRGBA{bg, border, ink}
			if got != tt.want {
				t.Errorf("rowActionPalette = %v, want %v", got, tt.want)
			}
		})
	}
}
