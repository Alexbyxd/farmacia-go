package storage

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"farmacia-go/internal/farmacia"
)

func TestVerifierSchemaExactInventoryAndConstraints(t *testing.T) {
	s := openTestStore(t)
	want := map[string]bool{
		"branches": true, "users": true, "audit_log": true, "laboratories": true,
		"products": true, "product_prices": true, "suppliers": true, "lots": true,
		"stock_movements": true, "stock_transfers": true, "stock_transfer_lines": true,
		"purchase_orders": true, "purchase_order_items": true, "purchase_receipts": true,
		"purchase_receipt_items": true, "points_of_sale": true, "cash_sessions": true,
		"cash_movements": true, "customers": true, "sales": true, "sale_lines": true,
		"payments": true, "sale_returns": true, "sale_return_lines": true,
		"prescribers": true, "prescriptions": true, "prescription_items": true,
		"dispensings": true, "insurers": true, "patient_policies": true,
		"sale_coverages":    true,
		"schema_migrations": true, "sqlite_sequence": true,
	}
	var names []string
	if err := s.db.Raw("SELECT name FROM sqlite_master WHERE type='table'").Scan(&names).Error; err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		if !want[n] {
			t.Errorf("unexpected table %s (old/fiscal table present?)", n)
		}
	}
	for n := range want {
		found := false
		for _, x := range names {
			if x == n {
				found = true
			}
		}
		if !found {
			t.Errorf("missing table %s", n)
		}
	}
	var idxSQL string
	if err := s.db.Raw("SELECT sql FROM sqlite_master WHERE type='index' AND name='idx_lots_product_expires'").Row().Scan(&idxSQL); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(idxSQL, "product_id") || !strings.Contains(idxSQL, "expires_on") {
		t.Errorf("lots index sql=%q", idxSQL)
	}
	b := mustBranch(t, s, "VB1", "Centro")
	p := mustProduct(t, s, "VP1", "Aspirina")
	ins := "INSERT INTO lots (product_id, branch_id, batch_number, expires_on, quantity_on_hand) VALUES (?, ?, 'L1', '2027-01-01', ?)"
	if err := s.db.Exec(ins, p.ID, b.ID, -1).Error; err == nil {
		t.Error("negative quantity_on_hand accepted, want CHECK")
	}
	if err := s.db.Exec(ins, 999999, b.ID, 1).Error; err == nil {
		t.Error("lot with missing product accepted, want FK")
	}
	if err := s.db.Exec(ins, p.ID, b.ID, 1).Error; err != nil {
		t.Fatalf("valid lot insert: %v", err)
	}
	if err := s.db.Exec(ins, p.ID, b.ID, 1).Error; err == nil {
		t.Error("duplicate lot unique tuple accepted")
	}
	if n := countRows(t, s, "lots"); n != 1 {
		t.Errorf("lots=%d want 1 after rejected inserts", n)
	}
	path := filepath.Join(t.TempDir(), "reopen.db")
	s1, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s1.Close(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()
	if n := countRows(t, s2, "schema_migrations"); n != 3 {
		t.Errorf("schema_migrations=%d want 3 after reopen", n)
	}
}

func TestVerifierReceiptSecondItemFailureRollsBackAll(t *testing.T) {
	s := openTestStore(t)
	b := mustBranch(t, s, "VB1", "Centro")
	sup := mustSupplier(t, s, "Sup")
	p := mustProduct(t, s, "VP1", "Aspirina")
	at := testTime(2026, 1, 1, 10, 0)
	r := farmacia.PurchaseReceipt{SupplierID: sup.ID, BranchID: b.ID, Number: "R-BAD", ReceivedAt: at, Items: []farmacia.PurchaseReceiptItem{
		{ProductID: p.ID, BatchNumber: "OK1", ExpiresOn: testDate(2027, 1, 31), Quantity: 5, UnitCostCents: 100},
		{ProductID: 999999, BatchNumber: "BAD", ExpiresOn: testDate(2027, 1, 31), Quantity: 5, UnitCostCents: 100},
	}}
	if _, err := s.ReceivePurchase(r); err == nil {
		t.Fatal("receipt with missing 2nd product succeeded")
	}
	for _, tbl := range []string{"purchase_receipts", "purchase_receipt_items", "lots", "stock_movements"} {
		if n := countRows(t, s, tbl); n != 0 {
			t.Errorf("%s=%d want 0 after rollback", tbl, n)
		}
	}
}

func TestVerifierTransferSecondLineFailureRollsBackFirst(t *testing.T) {
	s := openTestStore(t)
	b1 := mustBranch(t, s, "VB1", "Centro")
	b2 := mustBranch(t, s, "VB2", "Deposito")
	sup := mustSupplier(t, s, "Sup")
	p := mustProduct(t, s, "VP1", "Aspirina")
	at := testTime(2026, 1, 1, 10, 0)
	rec, err := s.ReceivePurchase(receiptFor(b1.ID, sup.ID, p.ID, "R-1", "B1", 10, at))
	if err != nil {
		t.Fatal(err)
	}
	tr := farmacia.Transfer{FromBranchID: b1.ID, ToBranchID: b2.ID, At: at.Add(time.Hour), Lines: []farmacia.TransferLine{
		{LotID: rec.Items[0].LotID, Quantity: 6}, {LotID: rec.Items[0].LotID, Quantity: 6},
	}}
	if _, err := s.TransferStock(tr); err == nil {
		t.Fatal("transfer exceeding source on 2nd line succeeded")
	}
	lot, err := s.Lot(rec.Items[0].LotID)
	if err != nil {
		t.Fatal(err)
	}
	if lot.QuantityOnHand != 10 {
		t.Errorf("source qty=%d want 10 after rollback", lot.QuantityOnHand)
	}
	if n := countRows(t, s, "stock_transfers"); n != 0 {
		t.Errorf("transfers=%d want 0", n)
	}
	if n := countRows(t, s, "stock_transfer_lines"); n != 0 {
		t.Errorf("transfer_lines=%d want 0", n)
	}
	if n := countRows(t, s, "stock_movements"); n != 1 {
		t.Errorf("movements=%d want 1 (receipt only)", n)
	}
	if lots, _ := s.LotsByBranch(b2.ID); len(lots) != 0 {
		t.Errorf("dest lots=%d want 0 after rollback", len(lots))
	}
}

func TestVerifierFEFOExpiryDayAndCache(t *testing.T) {
	mk := func(id, qty int64, exp time.Time, st farmacia.LotStatus) farmacia.Lot {
		return farmacia.Lot{ID: id, ProductID: 1, BranchID: 1, BatchNumber: "B", ExpiresOn: exp, QuantityOnHand: int(qty), Status: st}
	}
	lots := []farmacia.Lot{
		mk(2, 5, testDate(2027, 1, 31), farmacia.LotActive),
		mk(1, 5, testDate(2027, 1, 31), farmacia.LotActive),
		mk(3, 100, testDate(2027, 1, 30), farmacia.LotActive),
		mk(4, 100, testDate(2027, 2, 28), farmacia.LotQuarantine),
	}
	alloc, err := farmacia.AllocateFEFO(lots, 1, 1, 7, testTime(2027, 1, 31, 23, 0))
	if err != nil {
		t.Fatalf("FEFO on expiry day: %v", err)
	}
	if len(alloc) != 2 || alloc[0].LotID != 1 || alloc[0].Quantity != 5 || alloc[1].LotID != 2 || alloc[1].Quantity != 2 {
		t.Errorf("alloc=%+v want [{1 5} {2 2}]", alloc)
	}
	if _, err := farmacia.AllocateFEFO(lots, 1, 1, 1, testTime(2027, 2, 1, 0, 0)); err == nil {
		t.Error("FEFO day after expiry succeeded, want insufficient")
	}
	mv := farmacia.StockMovement{LotID: 1, BranchID: 1, Kind: farmacia.MovementAdjustmentOut, Quantity: -20}
	if next, err := mv.NextQuantityOnHand(10); err == nil || next != 10 {
		t.Errorf("NextQuantityOnHand(-20 from 10)=%d,%v want 10,error", next, err)
	}
	for _, c := range []farmacia.DispenseCategory{"otc", "receta", "archivada", "valorada", "restringido"} {
		if _, err := farmacia.NewProduct(farmacia.Product{Code: "X", Name: "Y", PackSize: 1, DispenseCategory: c}); err != nil {
			t.Errorf("category %s rejected: %v", c, err)
		}
	}
	if _, err := farmacia.NewProduct(farmacia.Product{Code: "X", Name: "Y", PackSize: 1, DispenseCategory: "libre"}); err == nil {
		t.Error("unknown category accepted")
	}
}
