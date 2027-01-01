package storage

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"farmacia-go/internal/farmacia"
)

func testDate(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func countRows(t *testing.T, s *Store, table string) int {
	t.Helper()
	var n int
	if err := s.db.Raw("SELECT COUNT(*) FROM " + table).Row().Scan(&n); err != nil {
		t.Fatalf("counting %s: %v", table, err)
	}
	return n
}

func mustSaveProduct(t *testing.T, s *Store, code, name string) {
	t.Helper()
	p := farmacia.Product{Code: code, Name: name, PriceCents: 100, PackSize: 10}
	if err := s.SaveProduct(p); err != nil {
		t.Fatalf("SaveProduct(%q) error = %v", code, err)
	}
}

func TestOpenTwiceOnAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "farmacia.db")

	s1, err := Open(path)
	if err != nil {
		t.Fatalf("first Open() error = %v", err)
	}
	if err := s1.Close(); err != nil {
		t.Fatalf("first Close() error = %v", err)
	}

	s2, err := Open(path)
	if err != nil {
		t.Fatalf("second Open() error = %v", err)
	}
	t.Cleanup(func() { s2.Close() })
}

func TestSaveProductAndList(t *testing.T) {
	s := openTest(t)

	products := []farmacia.Product{
		{Code: "B", Name: "Ibuprofen", PriceCents: 500, PackSize: 20},
		{Code: "A", Name: "Aspirin", PriceCents: 100, PackSize: 10},
		{Code: "C", Name: "Aspirin", PriceCents: 150, PackSize: 10},
	}
	for _, p := range products {
		if err := s.SaveProduct(p); err != nil {
			t.Fatalf("SaveProduct(%q) error = %v", p.Code, err)
		}
	}

	got, err := s.Products()
	if err != nil {
		t.Fatalf("Products() error = %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len(Products()) = %d, want 3", len(got))
	}
	wantCodes := []string{"A", "C", "B"}
	for i, code := range wantCodes {
		if got[i].Code != code {
			t.Errorf("Products()[%d].Code = %q, want %q", i, got[i].Code, code)
		}
	}

	updated := farmacia.Product{Code: "B", Name: "Ibuprofen 400", PriceCents: 650, PackSize: 24}
	if err := s.SaveProduct(updated); err != nil {
		t.Fatalf("SaveProduct(update) error = %v", err)
	}
	got, err = s.Products()
	if err != nil {
		t.Fatalf("Products() after update error = %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len(Products()) after update = %d, want 3", len(got))
	}
	var found bool
	for _, p := range got {
		if p.Code == "B" {
			found = true
			if p != updated {
				t.Errorf("product B after update = %+v, want %+v", p, updated)
			}
		}
	}
	if !found {
		t.Error("product B missing after update")
	}
}

func TestDeleteProduct(t *testing.T) {
	s := openTest(t)
	mustSaveProduct(t, s, "A", "Aspirin")
	mustSaveProduct(t, s, "B", "Ibuprofen")

	if err := s.DeleteProduct("A"); err != nil {
		t.Fatalf("DeleteProduct(%q) error = %v", "A", err)
	}

	got, err := s.Products()
	if err != nil {
		t.Fatalf("Products() error = %v", err)
	}
	if len(got) != 1 || got[0].Code != "B" {
		t.Fatalf("Products() = %+v, want only B", got)
	}

	if err := s.DeleteProduct("A"); !errors.Is(err, ErrNotFound) {
		t.Errorf("second DeleteProduct(%q) error = %v, want ErrNotFound", "A", err)
	}
}

func TestDeleteProductInUseFails(t *testing.T) {
	s := openTest(t)
	mustSaveProduct(t, s, "A", "Aspirin")

	p := farmacia.Purchase{
		Supplier: "ACME",
		Date:     time.Date(2026, 3, 15, 10, 30, 0, 0, time.UTC),
		Lines: []farmacia.PurchaseLine{
			{ProductCode: "A", Batch: "L-1", Expires: testDate(2027, 1, 31), Quantity: 10, PurchaseCents: 90},
		},
	}
	if _, err := s.ReceivePurchase(p); err != nil {
		t.Fatalf("ReceivePurchase() error = %v", err)
	}

	err := s.DeleteProduct("A")
	if err == nil {
		t.Fatal("DeleteProduct() error = nil, want an error for a product in use")
	}
	if errors.Is(err, ErrNotFound) {
		t.Errorf("DeleteProduct() error = %v, want a reference error, not ErrNotFound", err)
	}

	products, err := s.Products()
	if err != nil {
		t.Fatalf("Products() error = %v", err)
	}
	if len(products) != 1 || products[0].Code != "A" {
		t.Errorf("Products() = %+v, want A still present", products)
	}

	lots, err := s.Lots()
	if err != nil {
		t.Fatalf("Lots() error = %v", err)
	}
	if len(lots) != 1 || lots[0].Quantity != 10 {
		t.Errorf("Lots() = %+v, want one lot of 10 units", lots)
	}
}

func TestReceivePurchaseStoresLinesAndLots(t *testing.T) {
	s := openTest(t)
	mustSaveProduct(t, s, "A", "Aspirin")

	date := time.Date(2026, 3, 15, 10, 30, 0, 0, time.UTC)
	p := farmacia.Purchase{
		Supplier: "ACME",
		Date:     date,
		Lines: []farmacia.PurchaseLine{
			{ProductCode: "A", Batch: "L-1", Expires: testDate(2027, 1, 31), Quantity: 10, PurchaseCents: 90},
		},
	}

	id, err := s.ReceivePurchase(p)
	if err != nil {
		t.Fatalf("ReceivePurchase() error = %v", err)
	}
	if id <= 0 {
		t.Errorf("ReceivePurchase() id = %d, want > 0", id)
	}

	var supplier, dateText string
	if err := s.db.Raw("SELECT supplier, date FROM purchases WHERE id = ?", id).Row().Scan(&supplier, &dateText); err != nil {
		t.Fatalf("reading purchase: %v", err)
	}
	if supplier != "ACME" {
		t.Errorf("purchase supplier = %q, want %q", supplier, "ACME")
	}
	storedDate, err := time.Parse(time.RFC3339, dateText)
	if err != nil {
		t.Fatalf("parsing purchase date %q: %v", dateText, err)
	}
	if !storedDate.Equal(date) {
		t.Errorf("purchase date = %v, want %v", storedDate, date)
	}

	var lineCode, lineBatch, lineExpires string
	var lineQty int
	var lineCents int64
	if err := s.db.Raw(
		"SELECT product_code, batch, expires, quantity, purchase_cents FROM purchase_lines WHERE purchase_id = ?", id,
	).Row().Scan(&lineCode, &lineBatch, &lineExpires, &lineQty, &lineCents); err != nil {
		t.Fatalf("reading purchase line: %v", err)
	}
	if lineCode != "A" || lineBatch != "L-1" || lineExpires != "2027-01-31" || lineQty != 10 || lineCents != 90 {
		t.Errorf("purchase line = %q %q %q %d %d, want A L-1 2027-01-31 10 90", lineCode, lineBatch, lineExpires, lineQty, lineCents)
	}

	lots, err := s.Lots()
	if err != nil {
		t.Fatalf("Lots() error = %v", err)
	}
	if len(lots) != 1 || lots[0].Quantity != 10 {
		t.Fatalf("Lots() = %+v, want one lot of 10 units", lots)
	}
	if !lots[0].Expires.Equal(testDate(2027, 1, 31)) {
		t.Errorf("lot expiry = %v, want %v", lots[0].Expires, testDate(2027, 1, 31))
	}

	if _, err := s.ReceivePurchase(p); err != nil {
		t.Fatalf("second ReceivePurchase() error = %v", err)
	}
	lots, err = s.Lots()
	if err != nil {
		t.Fatalf("Lots() after second receipt error = %v", err)
	}
	if len(lots) != 1 {
		t.Fatalf("len(Lots()) after second receipt = %d, want 1", len(lots))
	}
	if lots[0].Quantity != 20 {
		t.Errorf("lot quantity after second receipt = %d, want 20", lots[0].Quantity)
	}
}

func TestReceivePurchaseRollsBackOnMissingProduct(t *testing.T) {
	s := openTest(t)
	mustSaveProduct(t, s, "A", "Aspirin")

	p := farmacia.Purchase{
		Supplier: "ACME",
		Date:     time.Date(2026, 3, 15, 10, 30, 0, 0, time.UTC),
		Lines: []farmacia.PurchaseLine{
			{ProductCode: "A", Batch: "L-1", Expires: testDate(2027, 1, 31), Quantity: 10, PurchaseCents: 90},
			{ProductCode: "MISSING", Batch: "L-2", Expires: testDate(2027, 2, 28), Quantity: 5, PurchaseCents: 50},
		},
	}

	if _, err := s.ReceivePurchase(p); err == nil {
		t.Fatal("ReceivePurchase() error = nil, want an error for the missing product")
	}
	for _, table := range []string{"purchases", "purchase_lines", "lots"} {
		if n := countRows(t, s, table); n != 0 {
			t.Errorf("%s has %d rows after rollback, want 0", table, n)
		}
	}
}

func TestSellUsesFEFOAndUpdatesStock(t *testing.T) {
	s := openTest(t)
	mustSaveProduct(t, s, "A", "Aspirin")

	p := farmacia.Purchase{
		Supplier: "ACME",
		Date:     time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC),
		Lines: []farmacia.PurchaseLine{
			{ProductCode: "A", Batch: "LATE", Expires: testDate(2027, 6, 30), Quantity: 10, PurchaseCents: 90},
			{ProductCode: "A", Batch: "EARLY", Expires: testDate(2027, 1, 31), Quantity: 4, PurchaseCents: 90},
		},
	}
	if _, err := s.ReceivePurchase(p); err != nil {
		t.Fatalf("ReceivePurchase() error = %v", err)
	}

	saleDate := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	sale := farmacia.Sale{
		Date: saleDate,
		Lines: []farmacia.SaleLine{
			{ProductCode: "A", Quantity: 6, PriceCents: 150},
		},
	}
	id, err := s.Sell(sale)
	if err != nil {
		t.Fatalf("Sell() error = %v", err)
	}
	if id <= 0 {
		t.Errorf("Sell() id = %d, want > 0", id)
	}

	lots, err := s.Lots()
	if err != nil {
		t.Fatalf("Lots() error = %v", err)
	}
	quantities := map[string]int{}
	for _, l := range lots {
		quantities[l.Batch] = l.Quantity
	}
	if quantities["EARLY"] != 0 {
		t.Errorf("EARLY lot quantity = %d, want 0", quantities["EARLY"])
	}
	if quantities["LATE"] != 8 {
		t.Errorf("LATE lot quantity = %d, want 8", quantities["LATE"])
	}

	var dateText string
	if err := s.db.Raw("SELECT date FROM sales WHERE id = ?", id).Row().Scan(&dateText); err != nil {
		t.Fatalf("reading sale: %v", err)
	}
	storedDate, err := time.Parse(time.RFC3339, dateText)
	if err != nil {
		t.Fatalf("parsing sale date %q: %v", dateText, err)
	}
	if !storedDate.Equal(saleDate) {
		t.Errorf("sale date = %v, want %v", storedDate, saleDate)
	}

	var code string
	var qty int
	var cents int64
	if err := s.db.Raw(
		"SELECT product_code, quantity, price_cents FROM sale_lines WHERE sale_id = ?", id,
	).Row().Scan(&code, &qty, &cents); err != nil {
		t.Fatalf("reading sale line: %v", err)
	}
	if code != "A" || qty != 6 || cents != 150 {
		t.Errorf("sale line = %q %d %d, want A 6 150", code, qty, cents)
	}
}

func TestSellSkipsExpiredLots(t *testing.T) {
	s := openTest(t)
	mustSaveProduct(t, s, "A", "Aspirin")

	p := farmacia.Purchase{
		Supplier: "ACME",
		Date:     time.Date(2025, 1, 10, 9, 0, 0, 0, time.UTC),
		Lines: []farmacia.PurchaseLine{
			{ProductCode: "A", Batch: "OLD", Expires: testDate(2026, 1, 31), Quantity: 100, PurchaseCents: 80},
			{ProductCode: "A", Batch: "NEW", Expires: testDate(2027, 1, 31), Quantity: 5, PurchaseCents: 90},
		},
	}
	if _, err := s.ReceivePurchase(p); err != nil {
		t.Fatalf("ReceivePurchase() error = %v", err)
	}

	sale := farmacia.Sale{
		Date: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC),
		Lines: []farmacia.SaleLine{
			{ProductCode: "A", Quantity: 5, PriceCents: 150},
		},
	}
	if _, err := s.Sell(sale); err != nil {
		t.Fatalf("Sell() error = %v", err)
	}

	lots, err := s.Lots()
	if err != nil {
		t.Fatalf("Lots() error = %v", err)
	}
	quantities := map[string]int{}
	for _, l := range lots {
		quantities[l.Batch] = l.Quantity
	}
	if quantities["OLD"] != 100 {
		t.Errorf("OLD expired lot quantity = %d, want 100", quantities["OLD"])
	}
	if quantities["NEW"] != 0 {
		t.Errorf("NEW lot quantity = %d, want 0", quantities["NEW"])
	}
}

func TestSellInsufficientStockRollsBack(t *testing.T) {
	s := openTest(t)
	mustSaveProduct(t, s, "A", "Aspirin")
	mustSaveProduct(t, s, "B", "Ibuprofen")

	p := farmacia.Purchase{
		Supplier: "ACME",
		Date:     time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC),
		Lines: []farmacia.PurchaseLine{
			{ProductCode: "A", Batch: "A-1", Expires: testDate(2027, 1, 31), Quantity: 5, PurchaseCents: 90},
			{ProductCode: "B", Batch: "B-1", Expires: testDate(2027, 1, 31), Quantity: 2, PurchaseCents: 90},
		},
	}
	if _, err := s.ReceivePurchase(p); err != nil {
		t.Fatalf("ReceivePurchase() error = %v", err)
	}

	sale := farmacia.Sale{
		Date: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC),
		Lines: []farmacia.SaleLine{
			{ProductCode: "A", Quantity: 3, PriceCents: 150},
			{ProductCode: "B", Quantity: 4, PriceCents: 200},
		},
	}
	id, err := s.Sell(sale)
	if !errors.Is(err, farmacia.ErrInsufficientStock) {
		t.Fatalf("Sell() error = %v, want %v", err, farmacia.ErrInsufficientStock)
	}
	if id != 0 {
		t.Errorf("Sell() id = %d, want 0 on failure", id)
	}
	for _, table := range []string{"sales", "sale_lines"} {
		if n := countRows(t, s, table); n != 0 {
			t.Errorf("%s has %d rows after rollback, want 0", table, n)
		}
	}

	lots, err := s.Lots()
	if err != nil {
		t.Fatalf("Lots() error = %v", err)
	}
	quantities := map[string]int{}
	for _, l := range lots {
		quantities[l.Batch] = l.Quantity
	}
	if quantities["A-1"] != 5 {
		t.Errorf("A-1 lot quantity = %d, want 5", quantities["A-1"])
	}
	if quantities["B-1"] != 2 {
		t.Errorf("B-1 lot quantity = %d, want 2", quantities["B-1"])
	}
}
