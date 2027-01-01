package storage

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"farmacia-go/internal/farmacia"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func testDate(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func testTime(y int, m time.Month, d, h, min int) time.Time {
	return time.Date(y, m, d, h, min, 0, 0, time.UTC)
}

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "farmacia.db"))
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

func movementSum(t *testing.T, s *Store, lotID int64) int {
	t.Helper()
	var sum int
	if err := s.db.Raw("SELECT COALESCE(SUM(quantity), 0) FROM stock_movements WHERE lot_id = ?", lotID).Row().Scan(&sum); err != nil {
		t.Fatalf("summing movements for lot %d: %v", lotID, err)
	}
	return sum
}

func mustBranch(t *testing.T, s *Store, code, name string) farmacia.Branch {
	t.Helper()
	b, err := s.SaveBranch(farmacia.Branch{Code: code, Name: name, IsActive: true})
	if err != nil {
		t.Fatalf("SaveBranch(%q) error = %v", code, err)
	}
	return b
}

func mustUser(t *testing.T, s *Store, name string, role farmacia.Role) farmacia.User {
	t.Helper()
	u, err := s.SaveUser(farmacia.User{Name: name, Role: role, IsActive: true})
	if err != nil {
		t.Fatalf("SaveUser(%q) error = %v", name, err)
	}
	return u
}

func mustSupplier(t *testing.T, s *Store, name string) farmacia.Supplier {
	t.Helper()
	sp, err := s.SaveSupplier(farmacia.Supplier{Name: name, IsActive: true})
	if err != nil {
		t.Fatalf("SaveSupplier(%q) error = %v", name, err)
	}
	return sp
}

func mustProduct(t *testing.T, s *Store, code, name string) farmacia.Product {
	t.Helper()
	p, err := s.SaveProduct(farmacia.Product{
		Code: code, Name: name, GenericName: "generico " + name,
		PackSize: 10, DispenseCategory: farmacia.DispenseOTC, IsActive: true,
	})
	if err != nil {
		t.Fatalf("SaveProduct(%q) error = %v", code, err)
	}
	return p
}

func receiptFor(branchID, supplierID, productID int64, number, batch string, quantity int, at time.Time) farmacia.PurchaseReceipt {
	return farmacia.PurchaseReceipt{
		SupplierID: supplierID,
		BranchID:   branchID,
		Number:     number,
		ReceivedAt: at,
		Items: []farmacia.PurchaseReceiptItem{{
			ProductID: productID, BatchNumber: batch,
			ExpiresOn: testDate(2027, 1, 31), Quantity: quantity, UnitCostCents: 100,
		}},
	}
}

func TestOpenAppliesStageOneSchemaAndConstraints(t *testing.T) {
	s := openTestStore(t)

	var names []string
	if err := s.db.Raw("SELECT name FROM schema_migrations ORDER BY version").Scan(&names).Error; err != nil {
		t.Fatalf("reading schema_migrations: %v", err)
	}
	if len(names) != 3 || names[0] != "0001_stage1_schema.sql" || names[1] != "0002_stage2_sales.sql" || names[2] != "0003_stage3_prescriptions.sql" {
		t.Errorf("migrations = %v, want [0001_stage1_schema.sql 0002_stage2_sales.sql 0003_stage3_prescriptions.sql]", names)
	}

	for _, table := range []string{
		"branches", "users", "audit_log", "laboratories", "products", "product_prices",
		"suppliers", "lots", "stock_movements", "stock_transfers", "stock_transfer_lines",
		"purchase_orders", "purchase_order_items", "purchase_receipts", "purchase_receipt_items",
	} {
		var found int
		if err := s.db.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table).Row().Scan(&found); err != nil {
			t.Fatalf("checking table %s: %v", table, err)
		}
		if found != 1 {
			t.Errorf("table %s missing from stage 1 schema", table)
		}
	}

	var fk int
	if err := s.db.Raw("PRAGMA foreign_keys").Row().Scan(&fk); err != nil {
		t.Fatalf("PRAGMA foreign_keys: %v", err)
	}
	if fk != 1 {
		t.Errorf("PRAGMA foreign_keys = %d, want 1", fk)
	}

	branch := mustBranch(t, s, "B1", "Centro")
	if _, err := s.SaveBranch(farmacia.Branch{Code: "B1", Name: "Duplicada", IsActive: true}); err == nil {
		t.Error("duplicate branch code succeeded, want UNIQUE violation")
	}

	if err := s.db.Exec(`INSERT INTO products (code, name, pack_size, dispense_category) VALUES ('BAD-CAT', 'X', 1, 'libre')`).Error; err == nil {
		t.Error("invalid dispense_category insert succeeded, want CHECK violation")
	}
	product := mustProduct(t, s, "P1", "Producto")
	if err := s.db.Exec(`INSERT INTO lots (product_id, branch_id, batch_number, expires_on, quantity_on_hand) VALUES (?, ?, 'NEG', '2027-01-01', -1)`, product.ID, branch.ID).Error; err == nil {
		t.Error("negative quantity_on_hand insert succeeded, want CHECK violation")
	}
	if err := s.db.Exec(`INSERT INTO lots (product_id, branch_id, batch_number, expires_on) VALUES (999999, ?, 'FK', '2027-01-01')`, branch.ID).Error; err == nil {
		t.Error("lot referencing missing product succeeded, want FOREIGN KEY violation")
	}
	if err := s.db.Exec(`INSERT INTO lots (product_id, branch_id, batch_number, expires_on) VALUES (?, ?, 'U', '2027-01-01')`, product.ID, branch.ID).Error; err != nil {
		t.Fatalf("inserting first unique lot: %v", err)
	}
	if err := s.db.Exec(`INSERT INTO lots (product_id, branch_id, batch_number, expires_on) VALUES (?, ?, 'U', '2027-01-01')`, product.ID, branch.ID).Error; err == nil {
		t.Error("duplicate lot (product, branch, batch, expires) succeeded, want UNIQUE violation")
	}
}

func TestOrganizationRepositoriesAndAudit(t *testing.T) {
	s := openTestStore(t)

	b2, err := s.SaveBranch(farmacia.Branch{Code: "B2", Name: "Sucursal", Address: "Av. 1", Phone: "123", IsActive: true})
	if err != nil {
		t.Fatalf("SaveBranch() error = %v", err)
	}
	b1, err := s.SaveBranch(farmacia.Branch{Code: "B1", Name: "Centro", IsActive: true})
	if err != nil {
		t.Fatalf("SaveBranch() error = %v", err)
	}
	gotBranch, err := s.Branch(b1.ID)
	if err != nil || gotBranch != b1 {
		t.Fatalf("Branch(%d) = %+v, %v; want %+v", b1.ID, gotBranch, err, b1)
	}
	branches, err := s.Branches()
	if err != nil || len(branches) != 2 || branches[0].ID != b1.ID || branches[1].ID != b2.ID {
		t.Fatalf("Branches() = %+v, %v; want B1 then B2", branches, err)
	}
	if _, err := s.Branch(999); !errors.Is(err, ErrNotFound) {
		t.Errorf("Branch(missing) error = %v, want ErrNotFound", err)
	}

	user, err := s.SaveUser(farmacia.User{Name: "Regente", Role: farmacia.RolePharmacist, LicenseNumber: "MAT-55", IsActive: true})
	if err != nil {
		t.Fatalf("SaveUser() error = %v", err)
	}
	gotUser, err := s.User(user.ID)
	if err != nil || gotUser != user {
		t.Fatalf("User(%d) = %+v, %v; want %+v", user.ID, gotUser, err, user)
	}
	users, err := s.Users()
	if err != nil || len(users) != 1 || users[0].LicenseNumber != "MAT-55" {
		t.Fatalf("Users() = %+v, %v", users, err)
	}

	lab, err := s.SaveLaboratory(farmacia.Laboratory{Name: "Lab Norte"})
	if err != nil {
		t.Fatalf("SaveLaboratory() error = %v", err)
	}
	gotLab, err := s.Laboratory(lab.ID)
	if err != nil || gotLab != lab {
		t.Fatalf("Laboratory(%d) = %+v, %v", lab.ID, gotLab, err)
	}
	labs, err := s.Laboratories()
	if err != nil || len(labs) != 1 || labs[0].Name != "Lab Norte" {
		t.Fatalf("Laboratories() = %+v, %v", labs, err)
	}

	supplier, err := s.SaveSupplier(farmacia.Supplier{
		Name: "Drogueria", TaxID: "NIT-1", Phone: "777", Email: "a@b.c", Address: "Calle 1", IsActive: true,
	})
	if err != nil {
		t.Fatalf("SaveSupplier() error = %v", err)
	}
	gotSupplier, err := s.Supplier(supplier.ID)
	if err != nil || gotSupplier != supplier {
		t.Fatalf("Supplier(%d) = %+v, %v; want %+v", supplier.ID, gotSupplier, err, supplier)
	}
	suppliers, err := s.Suppliers()
	if err != nil || len(suppliers) != 1 || suppliers[0].TaxID != "NIT-1" {
		t.Fatalf("Suppliers() = %+v, %v", suppliers, err)
	}

	at := testTime(2026, 4, 10, 9, 30)
	entry, err := s.RecordAudit(farmacia.AuditEntry{
		At: at, UserID: user.ID, Entity: "product", EntityID: "P1", Action: "update", Reason: "precio",
	})
	if err != nil {
		t.Fatalf("RecordAudit() error = %v", err)
	}
	if entry.ID == 0 || !entry.At.Equal(at) || entry.UserID != user.ID {
		t.Errorf("RecordAudit() = %+v", entry)
	}
	log, err := s.AuditLog()
	if err != nil || len(log) != 1 || log[0] != entry {
		t.Fatalf("AuditLog() = %+v, %v; want %+v", log, err, entry)
	}
	if _, err := s.RecordAudit(farmacia.AuditEntry{At: at, Action: "x"}); !errors.Is(err, farmacia.ErrEntityRequired) {
		t.Errorf("RecordAudit(missing entity) error = %v, want ErrEntityRequired", err)
	}
}

func TestProductsAndPriceHistory(t *testing.T) {
	s := openTestStore(t)
	lab, err := s.SaveLaboratory(farmacia.Laboratory{Name: "Lab"})
	if err != nil {
		t.Fatalf("SaveLaboratory() error = %v", err)
	}

	created, err := s.SaveProduct(farmacia.Product{
		Code: "P1", Barcode: "7790001", Name: "Ibuprofeno 400", GenericName: "Ibuprofeno",
		LaboratoryID: lab.ID, Form: "comprimido", Strength: "400mg", PackSize: 20, Unit: "caja",
		DispenseCategory: farmacia.DispenseReceta, RegistroSanitario: "RS-1", MinStock: 5, IsActive: true,
	})
	if err != nil {
		t.Fatalf("SaveProduct() error = %v", err)
	}
	if created.ID == 0 || created.GenericName != "Ibuprofeno" || created.LaboratoryID != lab.ID || created.DispenseCategory != farmacia.DispenseReceta {
		t.Fatalf("SaveProduct() = %+v", created)
	}

	updated, err := s.SaveProduct(farmacia.Product{
		Code: "P1", Name: "Ibuprofeno 400mg", GenericName: "Ibuprofeno",
		PackSize: 24, DispenseCategory: farmacia.DispenseReceta, IsActive: true,
	})
	if err != nil {
		t.Fatalf("SaveProduct(update) error = %v", err)
	}
	if updated.ID != created.ID {
		t.Errorf("update changed ID from %d to %d, want same row", created.ID, updated.ID)
	}
	all, err := s.Products()
	if err != nil || len(all) != 1 || all[0].Name != "Ibuprofeno 400mg" || all[0].PackSize != 24 {
		t.Fatalf("Products() after update = %+v, %v", all, err)
	}
	if got, err := s.Product(created.ID); err != nil || got.Code != "P1" {
		t.Errorf("Product(id) = %+v, %v", got, err)
	}
	if got, err := s.ProductByCode("P1"); err != nil || got.ID != created.ID {
		t.Errorf("ProductByCode() = %+v, %v", got, err)
	}

	jan := testTime(2026, 1, 1, 0, 0)
	mar := testTime(2026, 3, 1, 0, 0)
	apr := testTime(2026, 4, 1, 0, 0)
	for _, p := range []farmacia.Price{
		{ProductID: created.ID, PriceCents: 25000, ValidFrom: apr},
		{ProductID: created.ID, PriceCents: 10000, ValidFrom: jan},
		{ProductID: created.ID, PriceCents: 20000, ValidFrom: mar},
	} {
		if _, err := s.AddPrice(p); err != nil {
			t.Fatalf("AddPrice(%v) error = %v", p.ValidFrom, err)
		}
	}
	history, err := s.PriceHistory(created.ID)
	if err != nil || len(history) != 3 {
		t.Fatalf("PriceHistory() = %+v, %v", history, err)
	}
	wantCents := []int64{10000, 20000, 25000}
	for i, want := range wantCents {
		if history[i].PriceCents != want {
			t.Errorf("history[%d] = %d, want %d", i, history[i].PriceCents, want)
		}
	}
	current, err := s.CurrentPrice(created.ID)
	if err != nil || current.PriceCents != 25000 || !current.ValidFrom.Equal(apr) {
		t.Fatalf("CurrentPrice() = %+v, %v; want latest valid_from 25000", current, err)
	}
	if all, err := s.Prices(); err != nil || len(all) != 3 {
		t.Fatalf("Prices() = %+v, %v", all, err)
	}

	if _, err := s.SaveProduct(farmacia.Product{
		Code: "UNUSED", Name: "Sin uso", PackSize: 1, DispenseCategory: farmacia.DispenseOTC, IsActive: true,
	}); err != nil {
		t.Fatalf("SaveProduct(UNUSED) error = %v", err)
	}
	if err := s.DeleteProduct("UNUSED"); err != nil {
		t.Fatalf("DeleteProduct(UNUSED) error = %v", err)
	}
	if err := s.DeleteProduct("UNUSED"); !errors.Is(err, ErrNotFound) {
		t.Errorf("second DeleteProduct() error = %v, want ErrNotFound", err)
	}
}

func TestReceivePurchaseIsTransactionalAndWritesKardex(t *testing.T) {
	s := openTestStore(t)
	branch := mustBranch(t, s, "B1", "Centro")
	supplier := mustSupplier(t, s, "Drogueria")
	p1 := mustProduct(t, s, "P1", "Producto 1")
	p2 := mustProduct(t, s, "P2", "Producto 2")
	at := testTime(2026, 4, 10, 10, 0)

	receipt, err := s.ReceivePurchase(farmacia.PurchaseReceipt{
		SupplierID: supplier.ID, BranchID: branch.ID, Number: "R-1", ReceivedAt: at,
		Items: []farmacia.PurchaseReceiptItem{
			{ProductID: p1.ID, BatchNumber: "B1", ExpiresOn: testDate(2027, 1, 31), Quantity: 10, UnitCostCents: 100},
			{ProductID: p2.ID, BatchNumber: "B2", ExpiresOn: testDate(2027, 2, 28), Quantity: 5, UnitCostCents: 200},
		},
	})
	if err != nil {
		t.Fatalf("ReceivePurchase() error = %v", err)
	}
	if receipt.ID == 0 || receipt.TotalCents != 2000 || len(receipt.Items) != 2 {
		t.Fatalf("ReceivePurchase() = %+v", receipt)
	}
	for _, item := range receipt.Items {
		if item.ID == 0 || item.LotID == 0 {
			t.Errorf("receipt item missing ids: %+v", item)
		}
	}

	lots, err := s.LotsByBranch(branch.ID)
	if err != nil || len(lots) != 2 {
		t.Fatalf("LotsByBranch() = %+v, %v; want 2 lots", lots, err)
	}
	for _, l := range lots {
		if l.QuantityOnHand != movementSum(t, s, l.ID) {
			t.Errorf("lot %d cached = %d, kardex sum = %d", l.ID, l.QuantityOnHand, movementSum(t, s, l.ID))
		}
		if l.Status != farmacia.LotActive || l.SupplierID != supplier.ID || l.BranchID != branch.ID {
			t.Errorf("lot %+v missing branch/supplier/status", l)
		}
	}
	movements, err := s.StockMovementsByBranch(branch.ID)
	if err != nil || len(movements) != 2 {
		t.Fatalf("StockMovementsByBranch() = %+v, %v; want 2 movements", movements, err)
	}
	for _, m := range movements {
		if m.Kind != farmacia.MovementReceipt || m.Quantity <= 0 {
			t.Errorf("receipt movement = %+v, want positive receipt", m)
		}
		if m.RefType != "purchase_receipt" || m.RefID != fmt.Sprint(receipt.ID) {
			t.Errorf("receipt movement ref = %s/%s, want purchase_receipt/%d", m.RefType, m.RefID, receipt.ID)
		}
	}
	loaded, err := s.PurchaseReceipt(receipt.ID)
	if err != nil || loaded.TotalCents != 2000 || len(loaded.Items) != 2 || loaded.Number != "R-1" || !loaded.ReceivedAt.Equal(at) {
		t.Fatalf("PurchaseReceipt() = %+v, %v", loaded, err)
	}
	if receipts, err := s.PurchaseReceipts(); err != nil || len(receipts) != 1 {
		t.Fatalf("PurchaseReceipts() = %+v, %v", receipts, err)
	}

	// The same product/branch/batch/expiry merges into the existing lot, with
	// a second receipt movement and the cached sum kept in step.
	second, err := s.ReceivePurchase(receiptFor(branch.ID, supplier.ID, p1.ID, "R-2", "B1", 4, at.Add(time.Hour)))
	if err != nil {
		t.Fatalf("second ReceivePurchase() error = %v", err)
	}
	lots, err = s.LotsByBranch(branch.ID)
	if err != nil || len(lots) != 2 {
		t.Fatalf("LotsByBranch() after merge = %+v, %v; want still 2 lots", lots, err)
	}
	var p1Lot farmacia.Lot
	for _, l := range lots {
		if l.ProductID == p1.ID {
			p1Lot = l
		}
	}
	if p1Lot.ID != receipt.Items[0].LotID || p1Lot.QuantityOnHand != 14 || p1Lot.InitialQuantity != 14 {
		t.Errorf("merged p1 lot = %+v, want same id %d qty 14 initial 14", p1Lot, receipt.Items[0].LotID)
	}
	if p1Lot.QuantityOnHand != movementSum(t, s, p1Lot.ID) {
		t.Errorf("merged lot cached = %d, kardex sum = %d", p1Lot.QuantityOnHand, movementSum(t, s, p1Lot.ID))
	}
	if second.TotalCents != 400 {
		t.Errorf("second receipt total = %d, want 400", second.TotalCents)
	}

	beforeReceipts := countRows(t, s, "purchase_receipts")
	beforeItems := countRows(t, s, "purchase_receipt_items")
	beforeLots := countRows(t, s, "lots")
	beforeMovements := countRows(t, s, "stock_movements")
	failed := farmacia.PurchaseReceipt{
		SupplierID: supplier.ID, BranchID: branch.ID, Number: "R-FAIL", ReceivedAt: at.Add(2 * time.Hour),
		Items: []farmacia.PurchaseReceiptItem{
			{ProductID: p1.ID, BatchNumber: "NEW", ExpiresOn: testDate(2027, 5, 31), Quantity: 2, UnitCostCents: 100},
			{ProductID: 999999, BatchNumber: "BAD", ExpiresOn: testDate(2027, 5, 31), Quantity: 1, UnitCostCents: 100},
		},
	}
	if _, err := s.ReceivePurchase(failed); err == nil {
		t.Fatal("ReceivePurchase(missing product) error = nil, want rollback error")
	}
	if got := countRows(t, s, "purchase_receipts"); got != beforeReceipts {
		t.Errorf("purchase_receipts = %d after rollback, want %d", got, beforeReceipts)
	}
	if got := countRows(t, s, "purchase_receipt_items"); got != beforeItems {
		t.Errorf("purchase_receipt_items = %d after rollback, want %d", got, beforeItems)
	}
	if got := countRows(t, s, "lots"); got != beforeLots {
		t.Errorf("lots = %d after rollback, want %d", got, beforeLots)
	}
	if got := countRows(t, s, "stock_movements"); got != beforeMovements {
		t.Errorf("stock_movements = %d after rollback, want %d", got, beforeMovements)
	}
	if lots, _ := s.Lots(); len(lots) != 2 {
		t.Errorf("lots after rollback = %+v, want original 2", lots)
	}

	if err := s.DeleteProduct(p1.Code); err == nil {
		t.Error("DeleteProduct(in use) error = nil, want foreign key error")
	} else if errors.Is(err, ErrNotFound) {
		t.Errorf("DeleteProduct(in use) error = %v, want reference error not ErrNotFound", err)
	}
}

func TestAdjustStockWritesKardexAndProtectsCachedQuantity(t *testing.T) {
	s := openTestStore(t)
	branch := mustBranch(t, s, "B1", "Centro")
	supplier := mustSupplier(t, s, "Drogueria")
	product := mustProduct(t, s, "P1", "Producto")
	at := testTime(2026, 4, 10, 10, 0)
	receipt, err := s.ReceivePurchase(receiptFor(branch.ID, supplier.ID, product.ID, "R-1", "B1", 10, at))
	if err != nil {
		t.Fatalf("ReceivePurchase() error = %v", err)
	}
	lotID := receipt.Items[0].LotID

	in, err := s.AdjustStock(Adjustment{
		LotID: lotID, Quantity: 5, Reason: "conteo", RefType: "adjustment", RefID: "A-1",
		At: at.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("AdjustStock(+5) error = %v", err)
	}
	if in.Kind != farmacia.MovementAdjustmentIn || in.Quantity != 5 || in.Reason != "conteo" || in.BranchID != branch.ID {
		t.Errorf("AdjustStock(+5) movement = %+v", in)
	}
	lot, err := s.Lot(lotID)
	if err != nil || lot.QuantityOnHand != 15 || lot.QuantityOnHand != movementSum(t, s, lotID) {
		t.Fatalf("lot after +5 = %+v, %v (sum %d)", lot, err, movementSum(t, s, lotID))
	}

	out, err := s.AdjustStock(Adjustment{LotID: lotID, Quantity: -3, Reason: "rotura", At: at.Add(2 * time.Hour)})
	if err != nil {
		t.Fatalf("AdjustStock(-3) error = %v", err)
	}
	if out.Kind != farmacia.MovementAdjustmentOut || out.Quantity != -3 {
		t.Errorf("AdjustStock(-3) movement = %+v", out)
	}
	lot, err = s.Lot(lotID)
	if err != nil || lot.QuantityOnHand != 12 || lot.QuantityOnHand != movementSum(t, s, lotID) {
		t.Fatalf("lot after -3 = %+v, %v", lot, err)
	}

	beforeMovements := countRows(t, s, "stock_movements")
	if _, err := s.AdjustStock(Adjustment{LotID: lotID, Quantity: -13, At: at.Add(3 * time.Hour)}); !errors.Is(err, farmacia.ErrInsufficientStock) {
		t.Fatalf("AdjustStock(-13) error = %v, want ErrInsufficientStock", err)
	}
	if _, err := s.AdjustStock(Adjustment{LotID: lotID, Quantity: 0, At: at.Add(3 * time.Hour)}); !errors.Is(err, farmacia.ErrQuantityZero) {
		t.Fatalf("AdjustStock(0) error = %v, want ErrQuantityZero", err)
	}
	if _, err := s.AdjustStock(Adjustment{LotID: 999999, Quantity: 1, At: at}); !errors.Is(err, ErrNotFound) {
		t.Errorf("AdjustStock(missing lot) error = %v, want ErrNotFound", err)
	}
	if got := countRows(t, s, "stock_movements"); got != beforeMovements {
		t.Errorf("failed adjustments added movements: %d, want %d", got, beforeMovements)
	}
	lot, _ = s.Lot(lotID)
	if lot.QuantityOnHand != 12 {
		t.Errorf("cached quantity after failed adjustments = %d, want 12", lot.QuantityOnHand)
	}
	movements, err := s.StockMovementsByLot(lotID)
	if err != nil || len(movements) != 3 {
		t.Fatalf("StockMovementsByLot() = %+v, %v; want receipt + 2 adjustments", movements, err)
	}
}

func TestTransferStockDoesBothMovementsInOneTransaction(t *testing.T) {
	s := openTestStore(t)
	b1 := mustBranch(t, s, "B1", "Centro")
	b2 := mustBranch(t, s, "B2", "Sucursal")
	supplier := mustSupplier(t, s, "Drogueria")
	product := mustProduct(t, s, "P1", "Producto")
	user := mustUser(t, s, "Cajero", farmacia.RoleCashier)
	at := testTime(2026, 4, 10, 10, 0)

	receipt, err := s.ReceivePurchase(farmacia.PurchaseReceipt{
		SupplierID: supplier.ID, BranchID: b1.ID, Number: "R-1", ReceivedAt: at,
		Items: []farmacia.PurchaseReceiptItem{
			{ProductID: product.ID, BatchNumber: "B1", ExpiresOn: testDate(2027, 3, 31), Quantity: 20, UnitCostCents: 100},
			{ProductID: product.ID, BatchNumber: "B2", ExpiresOn: testDate(2027, 6, 30), Quantity: 5, UnitCostCents: 100},
		},
	})
	if err != nil {
		t.Fatalf("ReceivePurchase() error = %v", err)
	}
	lot1 := receipt.Items[0].LotID
	lot2 := receipt.Items[1].LotID

	transfer, err := s.TransferStock(farmacia.Transfer{
		FromBranchID: b1.ID, ToBranchID: b2.ID, At: at.Add(time.Hour), UserID: user.ID, Note: "reposicion",
		Lines: []farmacia.TransferLine{{LotID: lot1, Quantity: 8}},
	})
	if err != nil {
		t.Fatalf("TransferStock() error = %v", err)
	}
	if transfer.ID == 0 || len(transfer.Lines) != 1 || transfer.Lines[0].ID == 0 {
		t.Fatalf("TransferStock() returned %+v", transfer)
	}
	source, err := s.Lot(lot1)
	if err != nil || source.QuantityOnHand != 12 || source.QuantityOnHand != movementSum(t, s, lot1) {
		t.Fatalf("source lot after transfer = %+v, %v", source, err)
	}
	branch2Lots, err := s.LotsByBranch(b2.ID)
	if err != nil || len(branch2Lots) != 1 {
		t.Fatalf("LotsByBranch(b2) = %+v, %v; want 1 destination lot", branch2Lots, err)
	}
	dest := branch2Lots[0]
	if dest.ProductID != product.ID || dest.BatchNumber != "B1" || dest.QuantityOnHand != 8 || dest.InitialQuantity != 0 {
		t.Errorf("destination lot = %+v, want qty 8 same product/batch", dest)
	}
	if dest.QuantityOnHand != movementSum(t, s, dest.ID) {
		t.Errorf("destination cached = %d, kardex sum = %d", dest.QuantityOnHand, movementSum(t, s, dest.ID))
	}
	outMovements, err := s.StockMovementsByBranch(b1.ID)
	if err != nil {
		t.Fatalf("StockMovementsByBranch(b1) error = %v", err)
	}
	var foundOut bool
	for _, m := range outMovements {
		if m.Kind == farmacia.MovementTransferOut {
			foundOut = true
			if m.LotID != lot1 || m.Quantity != -8 || m.RefType != "stock_transfer" || m.RefID != fmt.Sprint(transfer.ID) || m.UserID != user.ID {
				t.Errorf("transfer_out movement = %+v", m)
			}
		}
	}
	if !foundOut {
		t.Error("no transfer_out movement written")
	}
	inMovements, err := s.StockMovementsByBranch(b2.ID)
	if err != nil || len(inMovements) != 1 {
		t.Fatalf("StockMovementsByBranch(b2) = %+v, %v; want one transfer_in", inMovements, err)
	}
	if in := inMovements[0]; in.Kind != farmacia.MovementTransferIn || in.LotID != dest.ID || in.Quantity != 8 || in.RefID != fmt.Sprint(transfer.ID) {
		t.Errorf("transfer_in movement = %+v", in)
	}
	if got := countRows(t, s, "stock_transfer_lines"); got != 1 {
		t.Errorf("stock_transfer_lines = %d, want 1", got)
	}

	// A second transfer of the same batch merges into the destination lot.
	if _, err := s.TransferStock(farmacia.Transfer{
		FromBranchID: b1.ID, ToBranchID: b2.ID, At: at.Add(2 * time.Hour),
		Lines: []farmacia.TransferLine{{LotID: lot1, Quantity: 2}},
	}); err != nil {
		t.Fatalf("second TransferStock() error = %v", err)
	}
	branch2Lots, _ = s.LotsByBranch(b2.ID)
	if len(branch2Lots) != 1 || branch2Lots[0].QuantityOnHand != 10 || branch2Lots[0].ID != dest.ID {
		t.Errorf("destination lot after merge = %+v, want same id %d qty 10", branch2Lots, dest.ID)
	}

	// Same branch is refused with nothing written.
	transfersBefore := countRows(t, s, "stock_transfers")
	if _, err := s.TransferStock(farmacia.Transfer{
		FromBranchID: b1.ID, ToBranchID: b1.ID, At: at.Add(3 * time.Hour),
		Lines: []farmacia.TransferLine{{LotID: lot1, Quantity: 1}},
	}); !errors.Is(err, farmacia.ErrSameBranch) {
		t.Errorf("same-branch transfer error = %v, want ErrSameBranch", err)
	}
	if got := countRows(t, s, "stock_transfers"); got != transfersBefore {
		t.Errorf("stock_transfers = %d after rejected transfer, want %d", got, transfersBefore)
	}

	// A wrong-branch source lot fails the whole transfer.
	if _, err := s.TransferStock(farmacia.Transfer{
		FromBranchID: b1.ID, ToBranchID: b2.ID, At: at.Add(3 * time.Hour),
		Lines: []farmacia.TransferLine{{LotID: dest.ID, Quantity: 1}},
	}); !errors.Is(err, ErrLotBranchMismatch) {
		t.Errorf("wrong-branch transfer error = %v, want ErrLotBranchMismatch", err)
	}

	// Insufficient stock on the second line rolls back the first line too.
	beforeTransfers := countRows(t, s, "stock_transfers")
	beforeLines := countRows(t, s, "stock_transfer_lines")
	beforeMovements := countRows(t, s, "stock_movements")
	beforeLots := countRows(t, s, "lots")
	if _, err := s.TransferStock(farmacia.Transfer{
		FromBranchID: b1.ID, ToBranchID: b2.ID, At: at.Add(4 * time.Hour),
		Lines: []farmacia.TransferLine{{LotID: lot1, Quantity: 5}, {LotID: lot2, Quantity: 100}},
	}); !errors.Is(err, farmacia.ErrInsufficientStock) {
		t.Fatalf("overdraw transfer error = %v, want ErrInsufficientStock", err)
	}
	if got := countRows(t, s, "stock_transfers"); got != beforeTransfers {
		t.Errorf("stock_transfers = %d after rollback, want %d", got, beforeTransfers)
	}
	if got := countRows(t, s, "stock_transfer_lines"); got != beforeLines {
		t.Errorf("stock_transfer_lines = %d after rollback, want %d", got, beforeLines)
	}
	if got := countRows(t, s, "stock_movements"); got != beforeMovements {
		t.Errorf("stock_movements = %d after rollback, want %d", got, beforeMovements)
	}
	if got := countRows(t, s, "lots"); got != beforeLots {
		t.Errorf("lots = %d after rollback, want %d", got, beforeLots)
	}
	source, _ = s.Lot(lot1)
	lot2Now, _ := s.Lot(lot2)
	if source.QuantityOnHand != 10 || lot2Now.QuantityOnHand != 5 {
		t.Errorf("source lots after rollback = %d and %d, want 10 and 5", source.QuantityOnHand, lot2Now.QuantityOnHand)
	}
}

func TestPurchaseOrdersPersistence(t *testing.T) {
	s := openTestStore(t)
	branch := mustBranch(t, s, "B1", "Centro")
	supplier := mustSupplier(t, s, "Drogueria")
	product := mustProduct(t, s, "P1", "Producto")
	orderedAt := testTime(2026, 4, 10, 9, 0)
	expectedAt := testDate(2026, 4, 15)

	order, err := s.CreatePurchaseOrder(farmacia.PurchaseOrder{
		SupplierID: supplier.ID, BranchID: branch.ID, Status: farmacia.OrderSent,
		OrderedAt: orderedAt, ExpectedAt: expectedAt, Notes: "reponer",
		Items: []farmacia.PurchaseOrderItem{
			{ProductID: product.ID, QuantityOrdered: 10, UnitCostCents: 1500},
			{ProductID: product.ID, QuantityOrdered: 3, UnitCostCents: 2599},
		},
	})
	if err != nil {
		t.Fatalf("CreatePurchaseOrder() error = %v", err)
	}
	if order.ID == 0 || len(order.Items) != 2 || order.Items[0].ID == 0 || order.Items[0].PurchaseOrderID != order.ID {
		t.Fatalf("CreatePurchaseOrder() = %+v", order)
	}
	if want := int64(10*1500 + 3*2599); order.TotalCents() != want {
		t.Errorf("TotalCents() = %d, want %d", order.TotalCents(), want)
	}
	loaded, err := s.PurchaseOrder(order.ID)
	if err != nil {
		t.Fatalf("PurchaseOrder() error = %v", err)
	}
	if loaded.Status != farmacia.OrderSent || loaded.Notes != "reponer" || !loaded.OrderedAt.Equal(orderedAt) || !loaded.ExpectedAt.Equal(expectedAt) || len(loaded.Items) != 2 {
		t.Errorf("PurchaseOrder() = %+v", loaded)
	}
	if orders, err := s.PurchaseOrders(); err != nil || len(orders) != 1 {
		t.Fatalf("PurchaseOrders() = %+v, %v", orders, err)
	}
	if err := s.UpdatePurchaseOrderStatus(order.ID, farmacia.OrderPartial); err != nil {
		t.Fatalf("UpdatePurchaseOrderStatus() error = %v", err)
	}
	loaded, _ = s.PurchaseOrder(order.ID)
	if loaded.Status != farmacia.OrderPartial {
		t.Errorf("status after update = %q, want partial", loaded.Status)
	}
	if err := s.UpdatePurchaseOrderStatus(order.ID, farmacia.PurchaseOrderStatus("closed")); !errors.Is(err, farmacia.ErrInvalidOrderStatus) {
		t.Errorf("invalid status update error = %v, want ErrInvalidOrderStatus", err)
	}
	if err := s.UpdatePurchaseOrderStatus(999999, farmacia.OrderSent); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing order update error = %v, want ErrNotFound", err)
	}

	beforeOrders := countRows(t, s, "purchase_orders")
	beforeItems := countRows(t, s, "purchase_order_items")
	if _, err := s.CreatePurchaseOrder(farmacia.PurchaseOrder{
		SupplierID: supplier.ID, BranchID: branch.ID, OrderedAt: orderedAt,
		Items: []farmacia.PurchaseOrderItem{{ProductID: 999999, QuantityOrdered: 1, UnitCostCents: 100}},
	}); err == nil {
		t.Fatal("CreatePurchaseOrder(missing product) error = nil, want rollback error")
	}
	if got := countRows(t, s, "purchase_orders"); got != beforeOrders {
		t.Errorf("purchase_orders = %d after rollback, want %d", got, beforeOrders)
	}
	if got := countRows(t, s, "purchase_order_items"); got != beforeItems {
		t.Errorf("purchase_order_items = %d after rollback, want %d", got, beforeItems)
	}
}

func TestOpenArchivesLegacyDatabaseAndStartsFresh(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.db")
	legacy, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := legacy.Exec("CREATE TABLE products (code TEXT PRIMARY KEY, name TEXT NOT NULL, price_cents INTEGER NOT NULL, pack_size INTEGER NOT NULL)").Error; err != nil {
		t.Fatal(err)
	}
	if err := legacy.Exec("INSERT INTO products VALUES ('FAR-001', 'Viejo', 100, 10)").Error; err != nil {
		t.Fatal(err)
	}
	legacyDB, _ := legacy.DB()
	legacyDB.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open(legacy) error = %v", err)
	}
	defer s.Close()
	products, err := s.Products()
	if err != nil || len(products) != 0 {
		t.Fatalf("Products() = %v, %v; want the fresh empty catalogue", products, err)
	}
	matches, _ := filepath.Glob(path + ".pre-redesign-*")
	if len(matches) != 1 {
		t.Fatalf("backup files = %v, want exactly one archived database", matches)
	}
	backup, err := gorm.Open(sqlite.Open(matches[0]), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	var kept int64
	if err := backup.Table("products").Count(&kept).Error; err != nil || kept != 1 {
		t.Errorf("archived database products = %d, %v; want the old row kept", kept, err)
	}
	if backupDB, err := backup.DB(); err == nil {
		backupDB.Close()
	}
}
