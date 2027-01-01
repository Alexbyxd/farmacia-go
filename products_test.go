package main

import (
	"errors"
	"image/color"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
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

func testAppModels(t *testing.T, store *storage.Store) *appModels {
	t.Helper()
	data, err := loadCatalog(store)
	if err != nil {
		t.Fatalf("loadCatalog() error = %v", err)
	}
	return newAppModels(store, data)
}

func TestParseDateInput(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		want    time.Time
		wantErr bool
	}{
		{name: "iso date", text: "2027-03-15", want: time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC)},
		{name: "bolivian day first", text: "15/03/2027", want: time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC)},
		{name: "trimmed", text: "  2027-03-15  ", want: time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC)},
		{name: "empty", text: "", wantErr: true},
		{name: "not a date", text: "mañana", wantErr: true},
		{name: "impossible day", text: "2027-02-30", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseDateInput(tt.text)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseDateInput(%q) = %v, want error", tt.text, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseDateInput(%q) error = %v", tt.text, err)
			}
			if !got.Equal(tt.want) {
				t.Errorf("parseDateInput(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}

func TestSaveBranchCreatesEditsAndValidates(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "farmacia.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	models := testAppModels(t, store)
	branches := models.branches

	if err := branches.saveBranch(branchForm{Code: "", Name: "Casa central", IsActive: true}); err == nil || err.Error() != "El código es obligatorio." {
		t.Fatalf("blank code error = %v, want El código es obligatorio.", err)
	}
	if err := branches.saveBranch(branchForm{Code: "B1", Name: "", IsActive: true}); err == nil || err.Error() != "El nombre es obligatorio." {
		t.Fatalf("blank name error = %v, want El nombre es obligatorio.", err)
	}
	if got, err := store.Branches(); err != nil || len(got) != 0 {
		t.Fatalf("invalid branch saved: branches = %v, err = %v", got, err)
	}

	if err := branches.saveBranch(branchForm{
		Code: "B1", Name: "Casa central", Address: "Av. 16 de Julio 1", Phone: "777-1001", IsActive: true,
	}); err != nil {
		t.Fatalf("save new branch: %v", err)
	}
	stored, err := store.Branches()
	if err != nil || len(stored) != 1 {
		t.Fatalf("Branches() = %+v, err = %v", stored, err)
	}
	branch := stored[0]
	if branch.Code != "B1" || branch.Name != "Casa central" || branch.Address != "Av. 16 de Julio 1" || branch.Phone != "777-1001" || !branch.IsActive {
		t.Fatalf("stored branch = %+v", branch)
	}
	if branches.mode.Get() != branchListPage || branches.editing.Get() {
		t.Errorf("state after save = mode %q editing %v", branches.mode.Get(), branches.editing.Get())
	}
	if len(models.products.data.Get().Branches) != 1 {
		t.Errorf("catalogue branches = %d, want 1", len(models.products.data.Get().Branches))
	}

	if err := branches.saveBranch(branchForm{Code: "B1", Name: "Duplicada", IsActive: true}); err == nil || err.Error() != "Ya existe una sucursal con ese código." {
		t.Fatalf("duplicate code error = %v", err)
	}
	if got, _ := store.Branches(); len(got) != 1 {
		t.Fatalf("duplicate branch saved: %+v", got)
	}

	branches.startEdit(branch)
	branches.form.Update(func(f branchForm) branchForm {
		f.Name = "Casa central renovada"
		f.Address = "Calle Comercio 20"
		f.IsActive = false
		return f
	})
	if err := branches.saveBranch(branches.form.Get()); err != nil {
		t.Fatalf("save edited branch: %v", err)
	}
	stored, err = store.Branches()
	if err != nil || len(stored) != 1 {
		t.Fatalf("Branches() after edit = %+v, err = %v", stored, err)
	}
	edited := stored[0]
	if edited.ID != branch.ID || edited.Name != "Casa central renovada" || edited.Address != "Calle Comercio 20" || edited.IsActive {
		t.Errorf("edited branch = %+v", edited)
	}
}

func TestSaveSupplierCreatesEditsAndValidates(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "farmacia.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	models := testAppModels(t, store)
	suppliers := models.suppliers

	if err := suppliers.saveSupplier(supplierForm{Name: ""}); err == nil || err.Error() != "El nombre es obligatorio." {
		t.Fatalf("blank name error = %v", err)
	}
	if got, err := store.Suppliers(); err != nil || len(got) != 0 {
		t.Fatalf("invalid supplier saved: %+v, err = %v", got, err)
	}

	if err := suppliers.saveSupplier(supplierForm{
		Name: "Droguería Andina", TaxID: "NIT-102030", Phone: "222-3344",
		Email: "ventas@andina.bo", Address: "Zona Central 5", IsActive: true,
	}); err != nil {
		t.Fatalf("save new supplier: %v", err)
	}
	stored, err := store.Suppliers()
	if err != nil || len(stored) != 1 {
		t.Fatalf("Suppliers() = %+v, err = %v", stored, err)
	}
	supplier := stored[0]
	if supplier.Name != "Droguería Andina" || supplier.TaxID != "NIT-102030" || supplier.Phone != "222-3344" ||
		supplier.Email != "ventas@andina.bo" || supplier.Address != "Zona Central 5" || !supplier.IsActive {
		t.Fatalf("stored supplier = %+v", supplier)
	}
	if suppliers.mode.Get() != supplierListPage || suppliers.editing.Get() {
		t.Errorf("state after save = mode %q editing %v", suppliers.mode.Get(), suppliers.editing.Get())
	}
	if len(models.products.data.Get().Suppliers) != 1 {
		t.Errorf("catalogue suppliers = %d, want 1", len(models.products.data.Get().Suppliers))
	}

	suppliers.startEdit(supplier)
	suppliers.form.Update(func(f supplierForm) supplierForm {
		f.Phone = "222-9999"
		f.Email = "compras@andina.bo"
		f.IsActive = false
		return f
	})
	if err := suppliers.saveSupplier(suppliers.form.Get()); err != nil {
		t.Fatalf("save edited supplier: %v", err)
	}
	stored, err = store.Suppliers()
	if err != nil || len(stored) != 1 {
		t.Fatalf("Suppliers() after edit = %+v, err = %v", stored, err)
	}
	edited := stored[0]
	if edited.ID != supplier.ID || edited.Phone != "222-9999" || edited.Email != "compras@andina.bo" || edited.IsActive {
		t.Errorf("edited supplier = %+v", edited)
	}
}

func TestSavePurchaseReceivesStockAndShowsReceiptAndBranchLots(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "farmacia.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	branch, err := store.SaveBranch(farmacia.Branch{Code: "B1", Name: "Casa central", IsActive: true})
	if err != nil {
		t.Fatalf("save branch: %v", err)
	}
	supplier, err := store.SaveSupplier(farmacia.Supplier{Name: "Droguería Andina", IsActive: true})
	if err != nil {
		t.Fatalf("save supplier: %v", err)
	}
	product, err := store.SaveProduct(farmacia.Product{
		Code: "FAR-1", Name: "Ibuprofeno 400 mg", GenericName: "Ibuprofeno",
		PackSize: 20, DispenseCategory: farmacia.DispenseOTC, IsActive: true,
	})
	if err != nil {
		t.Fatalf("save product: %v", err)
	}
	models := testAppModels(t, store)
	purchases := models.purchases
	purchases.openNewForm()
	if len(purchases.lines.Get()) != 1 {
		t.Fatalf("new purchase lines = %d, want 1", len(purchases.lines.Get()))
	}

	header := purchaseHeaderForm{
		BranchID: strconv.FormatInt(branch.ID, 10), SupplierID: strconv.FormatInt(supplier.ID, 10),
		Number: "REC-0001", ReceivedOn: "15/03/2027", Note: "Entrega inicial",
	}
	first := purchases.lines.Get()[0]
	first.form.Set(purchaseLineForm{
		ProductID: strconv.FormatInt(product.ID, 10), BatchNumber: "L1",
		ExpiresOn: "2028-01-31", Quantity: "10", UnitCost: "12,50",
	})
	purchases.addLine()
	second := purchases.lines.Get()[1]
	second.form.Set(purchaseLineForm{
		ProductID: strconv.FormatInt(product.ID, 10), BatchNumber: "L1",
		ExpiresOn: "2028-01-31", Quantity: "5", UnitCost: "12,50",
	})

	if err := purchases.savePurchase(header); err != nil {
		t.Fatalf("savePurchase() error = %v", err)
	}
	if purchases.mode.Get() != purchaseDetailPage {
		t.Errorf("mode after save = %q, want %q", purchases.mode.Get(), purchaseDetailPage)
	}
	receipt := purchases.receipt.Get()
	if receipt.ID == 0 || receipt.Number != "REC-0001" || receipt.BranchID != branch.ID ||
		receipt.SupplierID != supplier.ID || receipt.TotalCents != 18750 || len(receipt.Items) != 2 {
		t.Fatalf("saved receipt = %+v", receipt)
	}
	if !receipt.ReceivedAt.Equal(time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("received at = %v", receipt.ReceivedAt)
	}
	if receipt.Items[0].LotID == 0 || receipt.Items[0].LotID != receipt.Items[1].LotID {
		t.Errorf("receipt items should reuse one lot: %+v", receipt.Items)
	}
	if receipt.Items[0].SubtotalCents != 12500 || receipt.Items[1].SubtotalCents != 6250 {
		t.Errorf("receipt subtotals = %d, %d", receipt.Items[0].SubtotalCents, receipt.Items[1].SubtotalCents)
	}

	lots, err := store.LotsByBranch(branch.ID)
	if err != nil || len(lots) != 1 {
		t.Fatalf("LotsByBranch() = %+v, err = %v", lots, err)
	}
	if lots[0].ID != receipt.Items[0].LotID || lots[0].QuantityOnHand != 15 || lots[0].InitialQuantity != 15 {
		t.Errorf("reused lot = %+v", lots[0])
	}
	if got := purchases.branchLots.Get(); len(got) != 1 || got[0].ID != lots[0].ID || got[0].QuantityOnHand != 15 {
		t.Errorf("shown branch lots = %+v", got)
	}
	if got := purchases.receiptItems.Get(); len(got) != 2 || got[0].ProductName != "Ibuprofeno 400 mg" {
		t.Errorf("shown receipt items = %+v", got)
	}
	if got := purchases.branchLotRows.Get(); len(got) != 1 || got[0].ProductName != "Ibuprofeno 400 mg" {
		t.Errorf("shown branch lot rows = %+v", got)
	}
	movements, err := store.StockMovementsByBranch(branch.ID)
	if err != nil || len(movements) != 2 {
		t.Fatalf("StockMovementsByBranch() = %+v, err = %v", movements, err)
	}
	for _, movement := range movements {
		if movement.Kind != farmacia.MovementReceipt || movement.RefType != "purchase_receipt" || movement.LotID != lots[0].ID {
			t.Errorf("movement = %+v", movement)
		}
	}
	if movements[0].Quantity != 10 || movements[1].Quantity != 5 {
		t.Errorf("movement quantities = %d, %d", movements[0].Quantity, movements[1].Quantity)
	}
	if dataLots := models.products.data.Get().Lots; len(dataLots) != 1 || dataLots[0].QuantityOnHand != 15 {
		t.Errorf("catalogue lots after receipt = %+v", dataLots)
	}
	if receipts := models.products.data.Get().Receipts; len(receipts) != 1 || receipts[0].ID != receipt.ID {
		t.Errorf("catalogue receipts after receipt = %+v", receipts)
	}
	purchases.backToList()
	if err := purchases.openReceipt(receipt.ID); err != nil {
		t.Fatalf("openReceipt() error = %v", err)
	}
	if purchases.mode.Get() != purchaseDetailPage || purchases.receipt.Get().ID != receipt.ID {
		t.Errorf("open receipt state = mode %q receipt %+v", purchases.mode.Get(), purchases.receipt.Get())
	}
}

func TestSavePurchaseValidationLeavesNoReceipts(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "farmacia.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	branch, err := store.SaveBranch(farmacia.Branch{Code: "B1", Name: "Casa central", IsActive: true})
	if err != nil {
		t.Fatalf("save branch: %v", err)
	}
	supplier, err := store.SaveSupplier(farmacia.Supplier{Name: "Droguería Andina", IsActive: true})
	if err != nil {
		t.Fatalf("save supplier: %v", err)
	}
	product, err := store.SaveProduct(farmacia.Product{
		Code: "FAR-1", Name: "Ibuprofeno", PackSize: 20, DispenseCategory: farmacia.DispenseOTC, IsActive: true,
	})
	if err != nil {
		t.Fatalf("save product: %v", err)
	}
	models := testAppModels(t, store)
	purchases := models.purchases
	header := purchaseHeaderForm{
		BranchID: strconv.FormatInt(branch.ID, 10), SupplierID: strconv.FormatInt(supplier.ID, 10),
		Number: "REC-0002", ReceivedOn: "2027-03-15",
	}
	purchases.openNewForm()
	if err := purchases.savePurchase(purchaseHeaderForm{
		SupplierID: header.SupplierID, Number: header.Number, ReceivedOn: header.ReceivedOn,
	}); err == nil || err.Error() != "Elegí una sucursal." {
		t.Fatalf("missing branch error = %v", err)
	}
	if err := purchases.savePurchase(purchaseHeaderForm{
		BranchID: header.BranchID, Number: header.Number, ReceivedOn: header.ReceivedOn,
	}); err == nil || err.Error() != "Elegí un proveedor." {
		t.Fatalf("missing supplier error = %v", err)
	}
	if err := purchases.savePurchase(purchaseHeaderForm{
		BranchID: header.BranchID, SupplierID: header.SupplierID, ReceivedOn: header.ReceivedOn,
	}); err == nil || err.Error() != "El número de comprobante es obligatorio." {
		t.Fatalf("missing number error = %v", err)
	}
	purchases.openNewForm()
	purchases.lines.Set([]*purchaseLine{})
	if err := purchases.savePurchase(header); err == nil || err.Error() != "Agregá al menos un ítem." {
		t.Fatalf("no lines error = %v", err)
	}

	purchases.openNewForm()
	purchases.lines.Get()[0].form.Set(purchaseLineForm{
		ProductID: strconv.FormatInt(product.ID, 10), BatchNumber: "L1",
		ExpiresOn: "31/02/2028", Quantity: "10", UnitCost: "12,50",
	})
	if err := purchases.savePurchase(header); err == nil || err.Error() != "Fecha de vencimiento inválida: usá AAAA-MM-DD o DD/MM/AAAA." {
		t.Fatalf("bad expiry error = %v", err)
	}

	purchases.lines.Get()[0].form.Set(purchaseLineForm{
		ProductID: strconv.FormatInt(product.ID, 10), BatchNumber: "",
		ExpiresOn: "2028-01-31", Quantity: "10", UnitCost: "12,50",
	})
	if err := purchases.savePurchase(header); err == nil || err.Error() != "El número de lote es obligatorio." {
		t.Fatalf("missing batch error = %v", err)
	}
	receipts, err := store.PurchaseReceipts()
	if err != nil || len(receipts) != 0 {
		t.Fatalf("receipts after invalid saves = %+v, err = %v", receipts, err)
	}
	if lots, err := store.Lots(); err != nil || len(lots) != 0 {
		t.Fatalf("lots after invalid saves = %+v, err = %v", lots, err)
	}
}

func appendFixtureProduct(t *testing.T, store *storage.Store, branchID, supplierID int64, code, name string, category farmacia.DispenseCategory, priceCents int64, batches map[string]int) farmacia.Product {
	t.Helper()
	product, err := store.SaveProduct(farmacia.Product{
		Code: code, Name: name, GenericName: name, PackSize: 10,
		DispenseCategory: category, IsActive: true,
	})
	if err != nil {
		t.Fatalf("save product %s: %v", code, err)
	}
	if _, err := store.AddPrice(farmacia.Price{
		ProductID: product.ID, PriceCents: priceCents,
		ValidFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("add price %s: %v", code, err)
	}
	if len(batches) == 0 {
		return product
	}
	names := make([]string, 0, len(batches))
	for batch := range batches {
		names = append(names, batch)
	}
	sort.Strings(names)
	items := make([]farmacia.PurchaseReceiptItem, 0, len(batches))
	for index, batch := range names {
		expires := time.Date(2027, time.Month(index+1), 15, 0, 0, 0, 0, time.UTC)
		items = append(items, farmacia.PurchaseReceiptItem{
			ProductID: product.ID, BatchNumber: batch, ExpiresOn: expires,
			Quantity: batches[batch], UnitCostCents: 100,
		})
	}
	if _, err := store.ReceivePurchase(farmacia.PurchaseReceipt{
		SupplierID: supplierID, BranchID: branchID, Number: "REC-" + code,
		ReceivedAt: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), Items: items,
	}); err != nil {
		t.Fatalf("receive purchase %s: %v", code, err)
	}
	return product
}

func TestDispenseSaleWarningCoversBlockedCategories(t *testing.T) {
	if got := dispenseSaleWarning(farmacia.DispenseOTC); got != "" {
		t.Errorf("otc warning = %q, want empty", got)
	}
	wants := map[farmacia.DispenseCategory]string{
		farmacia.DispenseReceta:      "Requiere receta médica (venta permitida; control en etapa 3)",
		farmacia.DispenseArchivada:   "Requiere receta archivada (venta permitida; control en etapa 3)",
		farmacia.DispenseValorada:    "Requiere receta valorada (venta permitida; control en etapa 3)",
		farmacia.DispenseRestringido: "Expendio restringido (venta permitida; control en etapa 3)",
	}
	for category, want := range wants {
		if got := dispenseSaleWarning(category); got != want {
			t.Errorf("dispenseSaleWarning(%q) = %q, want %q", category, got, want)
		}
	}
}

func TestSaleModelPickerShowsCategoryStockAndWarnsBlockedLine(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "farmacia.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	branch, err := store.SaveBranch(farmacia.Branch{Code: "B1", Name: "Casa central", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	pos, err := store.SavePointOfSale(farmacia.PointOfSale{BranchID: branch.ID, Code: "C1", Name: "Caja 1", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.OpenCashSession(farmacia.CashSession{
		PointOfSaleID: pos.ID, OpenedAt: time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC), OpeningCents: 10000,
	}); err != nil {
		t.Fatal(err)
	}
	supplier, err := store.SaveSupplier(farmacia.Supplier{Name: "Droguería Andina", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	otc := appendFixtureProduct(t, store, branch.ID, supplier.ID, "FAR-1", "Ibuprofeno 400 mg",
		farmacia.DispenseOTC, 1500, map[string]int{"L-OTC": 5})
	blocked := appendFixtureProduct(t, store, branch.ID, supplier.ID, "FAR-2", "Diazepam 5 mg",
		farmacia.DispenseReceta, 2200, map[string]int{"L-REC": 4})

	models := testAppModels(t, store)
	sales := models.ventas.sale
	picker := sales.pickerRows.Get()
	if len(picker) != 2 {
		t.Fatalf("picker rows = %d, want 2", len(picker))
	}
	byCode := map[string]saleProductRow{}
	for _, row := range picker {
		byCode[row.Product.Code] = row
	}
	if byCode["FAR-1"].Stock != 5 || byCode["FAR-1"].CategoryLabel != "venta libre" || byCode["FAR-1"].PriceCents != 1500 {
		t.Errorf("otc picker row = %+v", byCode["FAR-1"])
	}
	if byCode["FAR-2"].Stock != 4 || byCode["FAR-2"].Warning != dispenseSaleWarning(farmacia.DispenseReceta) {
		t.Errorf("blocked picker row = %+v", byCode["FAR-2"])
	}

	sales.search.Set("diazepam")
	if got := sales.pickerRows.Get(); len(got) != 1 || got[0].Product.ID != blocked.ID {
		t.Fatalf("search picker = %+v", got)
	}
	sales.search.Set("")

	sales.addProduct(otc)
	sales.addProduct(blocked)
	if len(sales.lines.Get()) != 2 {
		t.Fatalf("lines = %d, want 2", len(sales.lines.Get()))
	}
	sales.lines.Get()[0].form.Update(func(f saleLineForm) saleLineForm {
		f.Quantity = "2"
		return f
	})
	rows := sales.cartRows.Get()
	if len(rows) != 2 {
		t.Fatalf("cart rows = %+v", rows)
	}
	if rows[0].SubtotalCents != 3000 || rows[0].Quantity != 2 || rows[0].Warning != "" ||
		!strings.Contains(rows[0].LotsLabel, "L-OTC") {
		t.Errorf("otc cart row = %+v", rows[0])
	}
	if rows[1].Warning != dispenseSaleWarning(farmacia.DispenseReceta) || rows[1].SubtotalCents != 2200 {
		t.Errorf("blocked cart row = %+v", rows[1])
	}
	if got, want := sales.totalText.Get(), formatPesos(5200); got != want {
		t.Errorf("total text = %q, want %q", got, want)
	}
	if sales.totalCents.Get() != 5200 {
		t.Errorf("total cents = %d, want 5200", sales.totalCents.Get())
	}
}

func TestSaleModelSavesWithPaymentsShowsReceiptAndUpdatesStock(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "farmacia.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	branch, err := store.SaveBranch(farmacia.Branch{Code: "B1", Name: "Casa central", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	pos, err := store.SavePointOfSale(farmacia.PointOfSale{BranchID: branch.ID, Code: "C1", Name: "Caja 1", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	session, err := store.OpenCashSession(farmacia.CashSession{
		PointOfSaleID: pos.ID, OpenedAt: time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC), OpeningCents: 5000,
	})
	if err != nil {
		t.Fatal(err)
	}
	supplier, err := store.SaveSupplier(farmacia.Supplier{Name: "Droguería Andina", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	product := appendFixtureProduct(t, store, branch.ID, supplier.ID, "FAR-1", "Ibuprofeno 400 mg",
		farmacia.DispenseOTC, 1500, map[string]int{"L-1": 2, "L-2": 5})
	customer, err := store.SaveCustomer(farmacia.Customer{
		Name: "Ana Pérez", DocType: farmacia.CustomerCI, DocNumber: "1234567",
		Phone: "77712345", Address: "Calle 1",
	})
	if err != nil {
		t.Fatal(err)
	}

	models := testAppModels(t, store)
	sales := models.ventas.sale
	sales.addProduct(product)
	sales.lines.Get()[0].form.Set(saleLineForm{ProductID: strconv.FormatInt(product.ID, 10), Quantity: "3"})
	sales.header.Set(saleHeaderForm{DocType: string(farmacia.DocRecibo), CustomerID: strconv.FormatInt(customer.ID, 10)})
	sales.payments.Get()[0].form.Set(salePaymentForm{Method: string(farmacia.PaymentCash), Amount: "20,00"})
	sales.addPayment()
	sales.payments.Get()[1].form.Set(salePaymentForm{
		Method: string(farmacia.PaymentCard), Amount: "25,00", Reference: "POS-99",
	})
	if got, want := sales.remainingText.Get(), "Pago completo"; got != want {
		t.Errorf("remaining text = %q, want %q", got, want)
	}
	if err := sales.saveSale(sales.header.Get()); err != nil {
		t.Fatalf("saveSale() error = %v", err)
	}
	if sales.mode.Get() != saleReceiptPage {
		t.Errorf("mode = %q, want %q", sales.mode.Get(), saleReceiptPage)
	}
	receipt := sales.receipt.Get()
	if receipt.ID == 0 || receipt.DocNumber != "R-000001" || receipt.TotalCents != 4500 ||
		receipt.CashSessionID != session.ID || receipt.CustomerName != "Ana Pérez" ||
		len(receipt.Lines) != 2 || len(receipt.Payments) != 2 {
		t.Fatalf("receipt = %+v", receipt)
	}
	receiptRows := sales.receiptRows.Get()
	if len(receiptRows) != 2 || receiptRows[0].ProductName != "Ibuprofeno 400 mg" ||
		!strings.Contains(receiptRows[0].LotLabel, "L-1") || receiptRows[1].Line.Quantity != 1 {
		t.Errorf("receipt rows = %+v", receiptRows)
	}
	if len(sales.lines.Get()) != 0 {
		t.Errorf("cart not cleared after sale: %d lines", len(sales.lines.Get()))
	}
	lots, err := store.LotsByBranch(branch.ID)
	if err != nil {
		t.Fatal(err)
	}
	totalQty := 0
	for _, lot := range lots {
		totalQty += lot.QuantityOnHand
	}
	if totalQty != 4 {
		t.Errorf("stock after sale = %d, want 4", totalQty)
	}
	if len(sales.data.Get().Sales) != 1 || sales.data.Get().Sales[0].ID != receipt.ID {
		t.Errorf("shared catalogue sales = %+v", sales.data.Get().Sales)
	}
}

func TestSaleModelValidatesAndOpensCashSession(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "farmacia.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	branch, err := store.SaveBranch(farmacia.Branch{Code: "B1", Name: "Casa central", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	pos1, err := store.SavePointOfSale(farmacia.PointOfSale{BranchID: branch.ID, Code: "C1", Name: "Caja 1", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	pos2, err := store.SavePointOfSale(farmacia.PointOfSale{BranchID: branch.ID, Code: "C2", Name: "Caja 2", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.OpenCashSession(farmacia.CashSession{
		PointOfSaleID: pos1.ID, OpenedAt: time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC), OpeningCents: 0,
	}); err != nil {
		t.Fatal(err)
	}
	supplier, err := store.SaveSupplier(farmacia.Supplier{Name: "Droguería Andina", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	product := appendFixtureProduct(t, store, branch.ID, supplier.ID, "FAR-1", "Ibuprofeno",
		farmacia.DispenseOTC, 1000, map[string]int{"L-1": 10})

	models := testAppModels(t, store)
	sales := models.ventas.sale
	if !sales.hasOpenSession.Get() {
		t.Fatal("expected open session on the first point of sale")
	}
	if err := sales.saveSale(saleHeaderForm{DocType: string(farmacia.DocRecibo)}); err == nil || err.Error() != "Agregá al menos un ítem." {
		t.Fatalf("empty cart error = %v", err)
	}
	sales.addProduct(product)
	sales.lines.Get()[0].form.Set(saleLineForm{ProductID: strconv.FormatInt(product.ID, 10), Quantity: "0"})
	if err := sales.saveSale(saleHeaderForm{DocType: string(farmacia.DocRecibo)}); err == nil || err.Error() != "La cantidad debe ser mayor a cero." {
		t.Fatalf("zero quantity error = %v", err)
	}
	sales.lines.Get()[0].form.Set(saleLineForm{ProductID: strconv.FormatInt(product.ID, 10), Quantity: "1"})
	sales.payments.Set([]*salePaymentDraft{})
	if err := sales.saveSale(saleHeaderForm{DocType: string(farmacia.DocRecibo)}); err == nil || err.Error() != "Agregá al menos un pago." {
		t.Fatalf("missing payment error = %v", err)
	}
	sales.addPayment()
	sales.payments.Get()[0].form.Set(salePaymentForm{Method: string(farmacia.PaymentCash), Amount: "9,00"})
	if err := sales.saveSale(saleHeaderForm{DocType: string(farmacia.DocRecibo)}); err == nil || err.Error() != "Los pagos no coinciden con el total de la venta." {
		t.Fatalf("mismatch error = %v", err)
	}
	sales.payments.Get()[0].form.Set(salePaymentForm{Method: string(farmacia.PaymentCash), Amount: ""})
	if err := sales.saveSale(saleHeaderForm{DocType: string(farmacia.DocRecibo)}); err == nil || err.Error() != "Ingresá el importe del pago 1." {
		t.Fatalf("blank payment error = %v", err)
	}
	if sales, err := store.Sales(); err != nil || len(sales) != 0 {
		t.Fatalf("invalid saves created sales: %+v, err = %v", sales, err)
	}

	sales.pos.Set(strconv.FormatInt(pos2.ID, 10))
	if sales.hasOpenSession.Get() {
		t.Fatal("second point of sale should have no open session")
	}
	if err := sales.saveSale(saleHeaderForm{DocType: string(farmacia.DocRecibo)}); err == nil || err.Error() != "Abrí un turno de caja antes de vender." {
		t.Fatalf("no session error = %v", err)
	}
	sales.openAmount.Set("abc")
	if err := sales.openSaleSession(); err == nil || err.Error() != "Monto de apertura inválido." {
		t.Fatalf("bad opening amount error = %v", err)
	}
	sales.openAmount.Set("150,00")
	if err := sales.openSaleSession(); err != nil {
		t.Fatalf("openSaleSession() error = %v", err)
	}
	if !sales.hasOpenSession.Get() || sales.openSession.Get().OpeningCents != 15000 ||
		sales.openSession.Get().PointOfSaleID != pos2.ID {
		t.Errorf("opened session = %+v", sales.openSession.Get())
	}
}

func TestCashModelOpensRegistersMovesAndClosesWithCountedAmount(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "farmacia.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	branch, err := store.SaveBranch(farmacia.Branch{Code: "B1", Name: "Casa central", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	pos, err := store.SavePointOfSale(farmacia.PointOfSale{BranchID: branch.ID, Code: "C1", Name: "Caja 1", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	supplier, err := store.SaveSupplier(farmacia.Supplier{Name: "Droguería Andina", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	product := appendFixtureProduct(t, store, branch.ID, supplier.ID, "FAR-1", "Ibuprofeno",
		farmacia.DispenseOTC, 3000, map[string]int{"L-1": 5})

	models := testAppModels(t, store)
	cash := models.ventas.cash
	if !cash.hasPOS.Get() || cash.hasSession.Get() {
		t.Fatalf("initial cash state hasPOS=%v hasSession=%v", cash.hasPOS.Get(), cash.hasSession.Get())
	}
	cash.openAmount.Set("100,00")
	if err := cash.openCashSession(); err != nil {
		t.Fatalf("openCashSession() error = %v", err)
	}
	if !cash.hasSession.Get() || cash.expectedText.Get() != formatPesos(10000) {
		t.Fatalf("opened cash state = session %+v expected %q", cash.session.Get(), cash.expectedText.Get())
	}
	cash.movKind.Set(string(farmacia.CashIn))
	cash.movAmount.Set("20,00")
	cash.movReason.Set("aporte")
	if err := cash.addCashMovement(); err != nil {
		t.Fatalf("addCashMovement() error = %v", err)
	}
	if movements := cash.movements.Get(); len(movements) != 1 || movements[0].AmountCents != 2000 || movements[0].Reason != "aporte" {
		t.Fatalf("movements = %+v", movements)
	}
	if cash.expectedText.Get() != formatPesos(12000) {
		t.Errorf("expected after movement = %q, want %q", cash.expectedText.Get(), formatPesos(12000))
	}
	session := cash.session.Get()
	if _, err := store.Sell(farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		SoldAt: time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC), DocType: farmacia.DocRecibo,
		Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 1, UnitPriceCents: 3000}},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 3000}},
	}); err != nil {
		t.Fatalf("seed sale: %v", err)
	}
	if err := reloadCatalog(store, models.products); err != nil {
		t.Fatal(err)
	}
	if cash.expectedText.Get() != formatPesos(15000) {
		t.Errorf("expected with cash sale = %q, want %q", cash.expectedText.Get(), formatPesos(15000))
	}
	cash.closeCounted.Set("")
	if err := cash.closeCashSession(); err == nil || err.Error() != "Ingresá el monto contado al cierre." {
		t.Fatalf("blank counted error = %v", err)
	}
	if !cash.hasSession.Get() {
		t.Fatal("session closed despite validation error")
	}
	cash.closeCounted.Set("145,00")
	if err := cash.closeCashSession(); err != nil {
		t.Fatalf("closeCashSession() error = %v", err)
	}
	if cash.hasSession.Get() {
		t.Error("hasSession still true after close")
	}
	if !strings.Contains(cash.closeMessage.Get(), "Contado $ 145,00") ||
		!strings.Contains(cash.closeMessage.Get(), "Faltante $ 5,00") {
		t.Errorf("close message = %q", cash.closeMessage.Get())
	}
	stored, err := store.CashSession(session.ID)
	if err != nil || stored.Status != farmacia.CashClosed || stored.ClosingCents != 14500 {
		t.Fatalf("stored closed session = %+v, err = %v", stored, err)
	}
	movements, err := store.CashMovementsBySession(session.ID)
	if err != nil || len(movements) != 2 || movements[1].Kind != farmacia.CashOut ||
		movements[1].AmountCents != 500 || movements[1].Reason != "Ajuste de cierre (faltante)" {
		t.Fatalf("movements after close = %+v, err = %v", movements, err)
	}
}

func TestCashModelCreatesPointOfSaleAndValidates(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "farmacia.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	branch, err := store.SaveBranch(farmacia.Branch{Code: "B1", Name: "Casa central", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	models := testAppModels(t, store)
	cash := models.ventas.cash
	if cash.hasPOS.Get() {
		t.Fatal("new branch should have no points of sale")
	}
	cash.posForm.Set(posForm{Code: "", Name: "Caja 1"})
	if err := cash.savePointOfSale(cash.posForm.Get()); err == nil || err.Error() != "El código es obligatorio." {
		t.Fatalf("blank code error = %v", err)
	}
	cash.posForm.Set(posForm{Code: "C1", Name: ""})
	if err := cash.savePointOfSale(cash.posForm.Get()); err == nil || err.Error() != "El nombre es obligatorio." {
		t.Fatalf("blank name error = %v", err)
	}
	if pos, err := store.PointsOfSale(); err != nil || len(pos) != 0 {
		t.Fatalf("invalid point of sale saved: %+v, err = %v", pos, err)
	}
	cash.posForm.Set(posForm{Code: "C1", Name: "Caja 1"})
	if err := cash.savePointOfSale(cash.posForm.Get()); err != nil {
		t.Fatalf("savePointOfSale() error = %v", err)
	}
	pos, err := store.PointsOfSale()
	if err != nil || len(pos) != 1 || pos[0].BranchID != branch.ID || pos[0].Code != "C1" || pos[0].Name != "Caja 1" {
		t.Fatalf("points of sale = %+v, err = %v", pos, err)
	}
	if !cash.hasPOS.Get() || cash.pos.Get() != strconv.FormatInt(pos[0].ID, 10) {
		t.Errorf("cash selected pos = %q hasPOS=%v, want %d", cash.pos.Get(), cash.hasPOS.Get(), pos[0].ID)
	}
}

func TestCustomersModelSavesEditsAndValidates(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "farmacia.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	models := testAppModels(t, store)
	customers := models.ventas.customers

	if err := customers.saveCustomer(customerForm{Name: "", DocType: "ci", DocNumber: "123"}); err == nil || err.Error() != "El nombre es obligatorio." {
		t.Fatalf("blank name error = %v", err)
	}
	if err := customers.saveCustomer(customerForm{Name: "Ana", DocType: "dni", DocNumber: "123"}); err == nil || err.Error() != "El tipo de documento no es válido." {
		t.Fatalf("bad doc type error = %v", err)
	}
	if err := customers.saveCustomer(customerForm{Name: "Ana", DocType: "ci", DocNumber: " "}); err == nil || err.Error() != "El número de documento es obligatorio." {
		t.Fatalf("blank doc number error = %v", err)
	}
	if got, err := store.Customers(); err != nil || len(got) != 0 {
		t.Fatalf("invalid customers saved: %+v, err = %v", got, err)
	}
	if err := customers.saveCustomer(customerForm{
		Name: "Ana Pérez", DocType: "ci", DocNumber: "1234567",
		Phone: "77712345", Address: "Calle 1",
	}); err != nil {
		t.Fatalf("save new customer: %v", err)
	}
	stored, err := store.Customers()
	if err != nil || len(stored) != 1 {
		t.Fatalf("Customers() = %+v, err = %v", stored, err)
	}
	ana := stored[0]
	if ana.Name != "Ana Pérez" || ana.DocType != farmacia.CustomerCI || ana.DocNumber != "1234567" ||
		ana.Phone != "77712345" || ana.Address != "Calle 1" {
		t.Fatalf("stored customer = %+v", ana)
	}
	if customers.mode.Get() != customerListPage || customers.editing.Get() {
		t.Errorf("customer state after save = mode %q editing %v", customers.mode.Get(), customers.editing.Get())
	}
	if err := customers.saveCustomer(customerForm{Name: "Otra", DocType: "ci", DocNumber: "1234567"}); err == nil || err.Error() != "Ya existe un cliente con ese documento." {
		t.Fatalf("duplicate doc error = %v", err)
	}
	customers.startEdit(ana)
	customers.form.Update(func(f customerForm) customerForm {
		f.Phone = "70000000"
		f.Address = "Av. 16 de Julio 10"
		return f
	})
	if err := customers.saveCustomer(customers.form.Get()); err != nil {
		t.Fatalf("save edited customer: %v", err)
	}
	stored, err = store.Customers()
	if err != nil || len(stored) != 1 || stored[0].ID != ana.ID ||
		stored[0].Phone != "70000000" || stored[0].Address != "Av. 16 de Julio 10" {
		t.Fatalf("edited customer = %+v, err = %v", stored, err)
	}
	if len(customers.data.Get().Customers) != 1 {
		t.Errorf("shared catalogue customers = %d, want 1", len(customers.data.Get().Customers))
	}
}
