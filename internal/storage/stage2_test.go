package storage

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"farmacia-go/internal/farmacia"
)

func mustPointOfSale(t *testing.T, s *Store, branchID int64, code, name string) farmacia.PointOfSale {
	t.Helper()
	p, err := s.SavePointOfSale(farmacia.PointOfSale{BranchID: branchID, Code: code, Name: name, IsActive: true})
	if err != nil {
		t.Fatalf("SavePointOfSale(%q) error = %v", code, err)
	}
	return p
}

func mustCustomer(t *testing.T, s *Store, name string, docType farmacia.CustomerDocType, docNumber string) farmacia.Customer {
	t.Helper()
	c, err := s.SaveCustomer(farmacia.Customer{
		Name: name, DocType: docType, DocNumber: docNumber,
		BirthDate: testDate(1990, 5, 10), Phone: "77712345", Address: "Calle 1", Notes: "nota",
	})
	if err != nil {
		t.Fatalf("SaveCustomer(%q) error = %v", name, err)
	}
	return c
}

func mustOpenSession(t *testing.T, s *Store, posID, userID int64, opening int64, at time.Time) farmacia.CashSession {
	t.Helper()
	cs, err := s.OpenCashSession(farmacia.CashSession{
		PointOfSaleID: posID, OpenedBy: userID, OpenedAt: at, OpeningCents: opening,
	})
	if err != nil {
		t.Fatalf("OpenCashSession() error = %v", err)
	}
	return cs
}

func receiveLots(t *testing.T, s *Store, branchID, supplierID, productID int64, number string, at time.Time, batches ...struct {
	batch    string
	expires  time.Time
	quantity int
}) []farmacia.PurchaseReceiptItem {
	t.Helper()
	items := make([]farmacia.PurchaseReceiptItem, 0, len(batches))
	for _, b := range batches {
		items = append(items, farmacia.PurchaseReceiptItem{
			ProductID: productID, BatchNumber: b.batch, ExpiresOn: b.expires,
			Quantity: b.quantity, UnitCostCents: 100,
		})
	}
	r, err := s.ReceivePurchase(farmacia.PurchaseReceipt{
		SupplierID: supplierID, BranchID: branchID, Number: number, ReceivedAt: at, Items: items,
	})
	if err != nil {
		t.Fatalf("ReceivePurchase(%q) error = %v", number, err)
	}
	return r.Items
}

func TestStageTwoSchemaTablesAndConstraints(t *testing.T) {
	s := openTestStore(t)
	for _, table := range []string{
		"points_of_sale", "cash_sessions", "cash_movements", "customers", "sales",
		"sale_lines", "payments", "sale_returns", "sale_return_lines",
	} {
		var found int
		if err := s.db.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table).Row().Scan(&found); err != nil {
			t.Fatalf("checking table %s: %v", table, err)
		}
		if found != 1 {
			t.Errorf("table %s missing from stage 2 schema", table)
		}
	}

	b := mustBranch(t, s, "B1", "Centro")
	pos := mustPointOfSale(t, s, b.ID, "C1", "Caja 1")
	if err := s.db.Exec(`INSERT INTO points_of_sale (branch_id, code, name) VALUES (?, 'C1', 'Dup')`, b.ID).Error; err == nil {
		t.Error("duplicate point of sale code in branch accepted, want UNIQUE violation")
	}
	if err := s.db.Exec(`INSERT INTO customers (name, doc_type, doc_number) VALUES ('X', 'dni', '1')`).Error; err == nil {
		t.Error("invalid customer doc_type accepted, want CHECK violation")
	}
	if err := s.db.Exec(`INSERT INTO cash_sessions (point_of_sale_id, opened_at, opening_cents, status) VALUES (?, '2026-06-01T08:00:00.000000000Z', 100, 'pending')`, pos.ID).Error; err == nil {
		t.Error("invalid cash session status accepted, want CHECK violation")
	}
	if err := s.db.Exec(`INSERT INTO cash_sessions (point_of_sale_id, opened_at, opening_cents) VALUES (?, '2026-06-01T08:00:00.000000000Z', 100)`, 999999).Error; err == nil {
		t.Error("cash session with missing point of sale accepted, want FK violation")
	}
	if err := s.db.Exec(`INSERT INTO sales (branch_id, point_of_sale_id, cash_session_id, number, sold_at, subtotal_cents, total_cents, doc_type, doc_number) VALUES (?, ?, 999999, 1, '2026-06-01T10:00:00.000000000Z', 100, 100, 'recibo', 'R-1')`, b.ID, pos.ID).Error; err == nil {
		t.Error("sale with missing cash session accepted, want FK violation")
	}
}

func TestPointsOfSaleAndCustomersCRUD(t *testing.T) {
	s := openTestStore(t)
	b1 := mustBranch(t, s, "B1", "Centro")
	b2 := mustBranch(t, s, "B2", "Norte")

	pos, err := s.SavePointOfSale(farmacia.PointOfSale{BranchID: b1.ID, Code: "C1", Name: "Caja 1", IsActive: true})
	if err != nil || pos.ID == 0 {
		t.Fatalf("SavePointOfSale() = %+v, %v", pos, err)
	}
	updated, err := s.SavePointOfSale(farmacia.PointOfSale{ID: pos.ID, BranchID: b1.ID, Code: "C1", Name: "Caja Principal", IsActive: true})
	if err != nil || updated.ID != pos.ID || updated.Name != "Caja Principal" {
		t.Fatalf("SavePointOfSale(update) = %+v, %v", updated, err)
	}
	pos2 := mustPointOfSale(t, s, b2.ID, "C1", "Caja Norte")
	if got, err := s.PointOfSale(pos.ID); err != nil || got != updated {
		t.Fatalf("PointOfSale() = %+v, %v; want %+v", got, err, updated)
	}
	if _, err := s.PointOfSale(999999); !errors.Is(err, ErrNotFound) {
		t.Errorf("PointOfSale(missing) error = %v, want ErrNotFound", err)
	}
	if all, err := s.PointsOfSale(); err != nil || len(all) != 2 {
		t.Fatalf("PointsOfSale() = %+v, %v", all, err)
	}
	if byBranch, err := s.PointsOfSaleByBranch(b2.ID); err != nil || len(byBranch) != 1 || byBranch[0].ID != pos2.ID {
		t.Fatalf("PointsOfSaleByBranch() = %+v, %v", byBranch, err)
	}
	upsertedPOS, err := s.SavePointOfSale(farmacia.PointOfSale{BranchID: b1.ID, Code: "C1", Name: "Caja Principal", IsActive: true})
	if err != nil || upsertedPOS.ID != pos.ID {
		t.Fatalf("SavePointOfSale(upsert) = %+v, %v; want same id %d", upsertedPOS, err, pos.ID)
	}
	if all, _ := s.PointsOfSale(); len(all) != 2 {
		t.Errorf("PointsOfSale() after upsert has %d rows, want 2", len(all))
	}
	if _, err := s.SavePointOfSale(farmacia.PointOfSale{BranchID: 0, Code: "C9", Name: "Bad"}); !errors.Is(err, farmacia.ErrBranchRequired) {
		t.Errorf("SavePointOfSale(missing branch) error = %v, want ErrBranchRequired", err)
	}
	if err := s.DeletePointOfSale(pos2.ID); err != nil {
		t.Fatalf("DeletePointOfSale() error = %v", err)
	}
	if err := s.DeletePointOfSale(pos2.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second DeletePointOfSale() error = %v, want ErrNotFound", err)
	}

	c1 := mustCustomer(t, s, "Ana Perez", farmacia.CustomerCI, "1234567")
	if c1.ID == 0 || c1.DocType != farmacia.CustomerCI || c1.DocNumber != "1234567" ||
		!c1.BirthDate.Equal(testDate(1990, 5, 10)) || c1.Phone != "77712345" || c1.Notes != "nota" {
		t.Fatalf("SaveCustomer() = %+v", c1)
	}
	if got, err := s.Customer(c1.ID); err != nil || got != c1 {
		t.Fatalf("Customer() = %+v, %v; want %+v", got, err, c1)
	}
	if got, err := s.CustomerByDoc(farmacia.CustomerCI, "1234567"); err != nil || got.ID != c1.ID {
		t.Fatalf("CustomerByDoc() = %+v, %v", got, err)
	}
	c2 := mustCustomer(t, s, "Empresa SRL", farmacia.CustomerNIT, "102030")
	if all, err := s.Customers(); err != nil || len(all) != 2 {
		t.Fatalf("Customers() = %+v, %v", all, err)
	}
	updatedCustomer, err := s.SaveCustomer(farmacia.Customer{
		ID: c1.ID, Name: "Ana Maria Perez", DocType: farmacia.CustomerCI, DocNumber: "1234567",
		Phone: "70000000",
	})
	if err != nil || updatedCustomer.ID != c1.ID || updatedCustomer.Name != "Ana Maria Perez" {
		t.Fatalf("SaveCustomer(update) = %+v, %v", updatedCustomer, err)
	}
	if _, err := s.SaveCustomer(farmacia.Customer{Name: "X", DocType: "dni", DocNumber: "1"}); !errors.Is(err, farmacia.ErrInvalidDocType) {
		t.Errorf("SaveCustomer(bad doc type) error = %v, want ErrInvalidDocType", err)
	}
	upsertedCustomer, err := s.SaveCustomer(farmacia.Customer{
		Name: "Empresa SRL", DocType: farmacia.CustomerNIT, DocNumber: c2.DocNumber,
	})
	if err != nil || upsertedCustomer.ID != c2.ID {
		t.Fatalf("SaveCustomer(upsert) = %+v, %v; want same id %d", upsertedCustomer, err, c2.ID)
	}
	if all, _ := s.Customers(); len(all) != 2 {
		t.Errorf("Customers() after upsert has %d rows, want 2", len(all))
	}
	if err := s.DeleteCustomer(c2.ID); err != nil {
		t.Fatalf("DeleteCustomer() error = %v", err)
	}
	if err := s.DeleteCustomer(c2.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second DeleteCustomer() error = %v, want ErrNotFound", err)
	}
}

func TestSellAllocatesFEFOAndPersistsSale(t *testing.T) {
	s := openTestStore(t)
	branch := mustBranch(t, s, "B1", "Centro")
	user := mustUser(t, s, "Cajera", farmacia.RoleCashier)
	supplier := mustSupplier(t, s, "Drogueria")
	product := mustProduct(t, s, "P1", "Ibuprofeno")
	pos := mustPointOfSale(t, s, branch.ID, "C1", "Caja 1")
	session := mustOpenSession(t, s, pos.ID, user.ID, 10000, testTime(2026, 6, 1, 8, 0))
	customer := mustCustomer(t, s, "Ana Perez", farmacia.CustomerCI, "1234567")

	items := receiveLots(t, s, branch.ID, supplier.ID, product.ID, "R-1", testTime(2026, 6, 1, 9, 0),
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"LATE", testDate(2026, 12, 31), 5},
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"EARLY", testDate(2026, 8, 31), 2},
	)
	earlyLot, lateLot := items[1].LotID, items[0].LotID
	// EARLY has the nearer expiry although it was received second.
	earlyBefore, _ := s.Lot(earlyLot)
	lateBefore, _ := s.Lot(lateLot)
	if earlyBefore.ExpiresOn.After(lateBefore.ExpiresOn) {
		t.Fatalf("setup expiries wrong: early=%v late=%v", earlyBefore.ExpiresOn, lateBefore.ExpiresOn)
	}
	movementsBefore := countRows(t, s, "stock_movements")
	soldAt := testTime(2026, 6, 1, 10, 30)
	sale, err := s.Sell(farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		CustomerID: customer.ID, UserID: user.ID, SoldAt: soldAt, DocType: farmacia.DocRecibo,
		Lines: []farmacia.SaleLine{
			{ProductID: product.ID, Quantity: 4, UnitPriceCents: 1500},
		},
		Payments: []farmacia.Payment{
			{Method: farmacia.PaymentCash, AmountCents: 3000},
			{Method: farmacia.PaymentCard, AmountCents: 3000, Reference: "POS-1"},
		},
	})
	if err != nil {
		t.Fatalf("Sell() error = %v", err)
	}
	if sale.ID == 0 || sale.Number != 1 || sale.DocNumber != "R-000001" ||
		sale.Status != farmacia.SaleCompleted || sale.TotalCents != 6000 ||
		sale.SubtotalCents != 6000 || sale.DiscountCents != 0 {
		t.Fatalf("Sell() = %+v", sale)
	}
	if sale.CustomerID != customer.ID || sale.CustomerDocType != farmacia.CustomerCI ||
		sale.CustomerDocNumber != "1234567" || sale.CustomerName != "Ana Perez" {
		t.Errorf("customer snapshot = %d %q %q %q", sale.CustomerID, sale.CustomerDocType, sale.CustomerDocNumber, sale.CustomerName)
	}
	if len(sale.Lines) != 2 {
		t.Fatalf("sale lines = %+v, want two FEFO lines", sale.Lines)
	}
	if sale.Lines[0].LotID != earlyLot || sale.Lines[0].Quantity != 2 ||
		sale.Lines[1].LotID != lateLot || sale.Lines[1].Quantity != 2 {
		t.Errorf("FEFO lines = %+v, want early lot x2 then late lot x2", sale.Lines)
	}
	for _, line := range sale.Lines {
		if line.ID == 0 || line.SaleID != sale.ID || line.ProductID != product.ID ||
			line.UnitPriceCents != 1500 || line.SubtotalCents != 3000 {
			t.Errorf("line = %+v", line)
		}
	}
	if len(sale.Payments) != 2 {
		t.Fatalf("payments = %+v", sale.Payments)
	}
	var paid int64
	for _, p := range sale.Payments {
		if p.ID == 0 || p.SaleID != sale.ID {
			t.Errorf("payment ids = %+v", p)
		}
		paid += p.AmountCents
	}
	if paid != sale.TotalCents {
		t.Errorf("payments sum = %d, want %d", paid, sale.TotalCents)
	}
	earlyAfter, _ := s.Lot(earlyLot)
	lateAfter, _ := s.Lot(lateLot)
	if earlyAfter.QuantityOnHand != 0 || lateAfter.QuantityOnHand != 3 {
		t.Errorf("lots after sale = %d and %d, want 0 and 3", earlyAfter.QuantityOnHand, lateAfter.QuantityOnHand)
	}
	if earlyAfter.QuantityOnHand != movementSum(t, s, earlyLot) || lateAfter.QuantityOnHand != movementSum(t, s, lateLot) {
		t.Error("cached lot quantity differs from kardex sum after sale")
	}
	if got := countRows(t, s, "stock_movements") - movementsBefore; got != 2 {
		t.Errorf("new sale movements = %d, want 2", got)
	}
	for _, lotID := range []int64{earlyLot, lateLot} {
		movements, err := s.StockMovementsByLot(lotID)
		if err != nil {
			t.Fatal(err)
		}
		last := movements[len(movements)-1]
		if last.Kind != farmacia.MovementSale || last.Quantity != -2 ||
			last.RefType != "sale" || last.RefID != fmt.Sprint(sale.ID) || last.UserID != user.ID {
			t.Errorf("sale movement = %+v", last)
		}
	}

	loaded, err := s.Sale(sale.ID)
	if err != nil {
		t.Fatalf("Sale() error = %v", err)
	}
	if loaded.Number != sale.Number || loaded.DocNumber != sale.DocNumber ||
		loaded.TotalCents != sale.TotalCents || len(loaded.Lines) != 2 || len(loaded.Payments) != 2 ||
		!loaded.SoldAt.Equal(soldAt) || loaded.CustomerName != "Ana Perez" {
		t.Errorf("loaded Sale() = %+v", loaded)
	}
	if sales, err := s.Sales(); err != nil || len(sales) != 1 {
		t.Fatalf("Sales() = %+v, %v", sales, err)
	}
	if sales, err := s.SalesByBranch(branch.ID); err != nil || len(sales) != 1 {
		t.Fatalf("SalesByBranch() = %+v, %v", sales, err)
	}
	if sales, err := s.SalesByCashSession(session.ID); err != nil || len(sales) != 1 || sales[0].ID != sale.ID {
		t.Fatalf("SalesByCashSession() = %+v, %v", sales, err)
	}
	if _, err := s.Sale(999999); !errors.Is(err, ErrNotFound) {
		t.Errorf("Sale(missing) error = %v, want ErrNotFound", err)
	}
}

func TestSellInsufficientStockAndPaymentMismatchRollBack(t *testing.T) {
	s := openTestStore(t)
	branch := mustBranch(t, s, "B1", "Centro")
	user := mustUser(t, s, "Cajera", farmacia.RoleCashier)
	supplier := mustSupplier(t, s, "Drogueria")
	product := mustProduct(t, s, "P1", "Ibuprofeno")
	other := mustProduct(t, s, "P2", "Paracetamol")
	pos := mustPointOfSale(t, s, branch.ID, "C1", "Caja 1")
	session := mustOpenSession(t, s, pos.ID, user.ID, 0, testTime(2026, 6, 1, 8, 0))
	items := receiveLots(t, s, branch.ID, supplier.ID, product.ID, "R-1", testTime(2026, 6, 1, 9, 0),
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"L1", testDate(2027, 1, 31), 3},
	)
	lotID := items[0].LotID

	beforeSales := countRows(t, s, "sales")
	beforeLines := countRows(t, s, "sale_lines")
	beforePayments := countRows(t, s, "payments")
	beforeMovements := countRows(t, s, "stock_movements")

	failed := farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		UserID: user.ID, SoldAt: testTime(2026, 6, 1, 10, 0), DocType: farmacia.DocRecibo,
		Lines: []farmacia.SaleLine{
			{ProductID: product.ID, Quantity: 1, UnitPriceCents: 1000},
			{ProductID: other.ID, Quantity: 1, UnitPriceCents: 1000},
		},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 2000}},
	}
	if _, err := s.Sell(failed); !errors.Is(err, farmacia.ErrInsufficientStock) {
		t.Fatalf("Sell(out of stock) error = %v, want ErrInsufficientStock", err)
	}
	mismatch := farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		UserID: user.ID, SoldAt: testTime(2026, 6, 1, 10, 0), DocType: farmacia.DocRecibo,
		Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 1, UnitPriceCents: 1000}},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 900}},
	}
	if _, err := s.Sell(mismatch); !errors.Is(err, farmacia.ErrPaymentsMismatch) {
		t.Fatalf("Sell(payment mismatch) error = %v, want ErrPaymentsMismatch", err)
	}
	if got := countRows(t, s, "sales"); got != beforeSales {
		t.Errorf("sales = %d after rollback, want %d", got, beforeSales)
	}
	if got := countRows(t, s, "sale_lines"); got != beforeLines {
		t.Errorf("sale_lines = %d after rollback, want %d", got, beforeLines)
	}
	if got := countRows(t, s, "payments"); got != beforePayments {
		t.Errorf("payments = %d after rollback, want %d", got, beforePayments)
	}
	if got := countRows(t, s, "stock_movements"); got != beforeMovements {
		t.Errorf("stock_movements = %d after rollback, want %d", got, beforeMovements)
	}
	lot, _ := s.Lot(lotID)
	if lot.QuantityOnHand != 3 {
		t.Errorf("lot quantity = %d after rollback, want 3", lot.QuantityOnHand)
	}
	if next, err := s.Sell(farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		UserID: user.ID, SoldAt: testTime(2026, 6, 1, 10, 0), DocType: farmacia.DocRecibo,
		Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 1, UnitPriceCents: 1000}},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 1000}},
	}); err != nil || next.Number != 1 {
		t.Fatalf("next Sell() = %+v, %v; want number 1", next, err)
	}
}

func TestSellNumbersDocumentsPerBranch(t *testing.T) {
	s := openTestStore(t)
	b1 := mustBranch(t, s, "B1", "Centro")
	b2 := mustBranch(t, s, "B2", "Norte")
	user := mustUser(t, s, "Cajera", farmacia.RoleCashier)
	supplier := mustSupplier(t, s, "Drogueria")
	product := mustProduct(t, s, "P1", "Ibuprofeno")
	pos1 := mustPointOfSale(t, s, b1.ID, "C1", "Caja 1")
	pos2 := mustPointOfSale(t, s, b2.ID, "C1", "Caja 1")
	session1 := mustOpenSession(t, s, pos1.ID, user.ID, 0, testTime(2026, 6, 1, 8, 0))
	session2 := mustOpenSession(t, s, pos2.ID, user.ID, 0, testTime(2026, 6, 1, 8, 0))
	receiveLots(t, s, b1.ID, supplier.ID, product.ID, "R-1", testTime(2026, 6, 1, 9, 0),
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"L1", testDate(2027, 1, 31), 10},
	)
	receiveLots(t, s, b2.ID, supplier.ID, product.ID, "R-2", testTime(2026, 6, 1, 9, 0),
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"L2", testDate(2027, 1, 31), 10},
	)
	sellOne := func(branchID, posID, sessionID int64, docType farmacia.DocType, at time.Time) farmacia.Sale {
		t.Helper()
		sale, err := s.Sell(farmacia.Sale{
			BranchID: branchID, PointOfSaleID: posID, CashSessionID: sessionID,
			UserID: user.ID, SoldAt: at, DocType: docType,
			Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 1, UnitPriceCents: 500}},
			Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 500}},
		})
		if err != nil {
			t.Fatalf("Sell() error = %v", err)
		}
		return sale
	}
	at := testTime(2026, 6, 1, 10, 0)
	first := sellOne(b1.ID, pos1.ID, session1.ID, farmacia.DocRecibo, at)
	second := sellOne(b1.ID, pos1.ID, session1.ID, farmacia.DocNota, at.Add(time.Minute))
	otherBranch := sellOne(b2.ID, pos2.ID, session2.ID, farmacia.DocRecibo, at.Add(2*time.Minute))
	if first.Number != 1 || first.DocNumber != "R-000001" {
		t.Errorf("first = number %d doc %q, want 1 R-000001", first.Number, first.DocNumber)
	}
	if second.Number != 2 || second.DocNumber != "N-000002" {
		t.Errorf("second = number %d doc %q, want 2 N-000002", second.Number, second.DocNumber)
	}
	if otherBranch.Number != 1 || otherBranch.DocNumber != "R-000001" {
		t.Errorf("other branch = number %d doc %q, want 1 R-000001", otherBranch.Number, otherBranch.DocNumber)
	}
	branch1Sales, err := s.SalesByBranch(b1.ID)
	if err != nil || len(branch1Sales) != 2 {
		t.Fatalf("SalesByBranch(b1) = %+v, %v", branch1Sales, err)
	}
	if err := s.db.Exec(`UPDATE sales SET number = 1 WHERE id = ?`, second.ID).Error; err == nil {
		t.Error("duplicate sale number in branch accepted, want UNIQUE violation")
	}
}

func TestSaleReturnWithAndWithoutRestock(t *testing.T) {
	s := openTestStore(t)
	branch := mustBranch(t, s, "B1", "Centro")
	user := mustUser(t, s, "Cajera", farmacia.RoleCashier)
	supplier := mustSupplier(t, s, "Drogueria")
	product := mustProduct(t, s, "P1", "Ibuprofeno")
	pos := mustPointOfSale(t, s, branch.ID, "C1", "Caja 1")
	session := mustOpenSession(t, s, pos.ID, user.ID, 0, testTime(2026, 6, 1, 8, 0))
	items := receiveLots(t, s, branch.ID, supplier.ID, product.ID, "R-1", testTime(2026, 6, 1, 9, 0),
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"L1", testDate(2027, 1, 31), 10},
	)
	lotID := items[0].LotID
	sale, err := s.Sell(farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		UserID: user.ID, SoldAt: testTime(2026, 6, 1, 10, 0), DocType: farmacia.DocRecibo,
		Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 4, UnitPriceCents: 1200}},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 4800}},
	})
	if err != nil {
		t.Fatalf("Sell() error = %v", err)
	}
	saleLineID := sale.Lines[0].ID

	restocked, err := s.SaleReturn(farmacia.SaleReturn{
		SaleID: sale.ID, UserID: user.ID, ReturnedAt: testTime(2026, 6, 1, 11, 0),
		Reason: "cliente", Restock: true,
		Lines: []farmacia.SaleReturnLine{{SaleLineID: saleLineID, Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("SaleReturn(restock) error = %v", err)
	}
	if restocked.ID == 0 || !restocked.Restock || restocked.TotalCents != 2400 ||
		len(restocked.Lines) != 1 || restocked.Lines[0].ID == 0 ||
		restocked.Lines[0].ReturnID != restocked.ID || restocked.Lines[0].ProductID != product.ID ||
		restocked.Lines[0].LotID != lotID || restocked.Lines[0].UnitPriceCents != 1200 ||
		restocked.Lines[0].SubtotalCents != 2400 {
		t.Fatalf("SaleReturn(restock) = %+v", restocked)
	}
	lot, _ := s.Lot(lotID)
	if lot.QuantityOnHand != 8 || lot.QuantityOnHand != movementSum(t, s, lotID) {
		t.Fatalf("lot after restock = %d (sum %d), want 8", lot.QuantityOnHand, movementSum(t, s, lotID))
	}
	movements, _ := s.StockMovementsByLot(lotID)
	last := movements[len(movements)-1]
	if last.Kind != farmacia.MovementSaleReturn || last.Quantity != 2 ||
		last.RefType != "sale_return" || last.RefID != fmt.Sprint(restocked.ID) {
		t.Errorf("restock movement = %+v", last)
	}

	writeoff, err := s.SaleReturn(farmacia.SaleReturn{
		SaleID: sale.ID, UserID: user.ID, ReturnedAt: testTime(2026, 6, 1, 12, 0),
		Reason: "vencido", Restock: false, WriteoffKind: farmacia.MovementExpiryWriteoff,
		Lines: []farmacia.SaleReturnLine{{SaleLineID: saleLineID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("SaleReturn(no restock) error = %v", err)
	}
	if writeoff.Restock || writeoff.TotalCents != 1200 || writeoff.WriteoffKind != farmacia.MovementExpiryWriteoff {
		t.Fatalf("SaleReturn(no restock) = %+v", writeoff)
	}
	lot, _ = s.Lot(lotID)
	if lot.QuantityOnHand != 8 || lot.QuantityOnHand != movementSum(t, s, lotID) {
		t.Fatalf("lot after writeoff = %d (sum %d), want 8 (returned units were never on the shelf)", lot.QuantityOnHand, movementSum(t, s, lotID))
	}
	movements, _ = s.StockMovementsByLot(lotID)
	last = movements[len(movements)-1]
	if last.Kind != farmacia.MovementExpiryWriteoff || last.Quantity != -1 ||
		last.RefType != "sale_return" || last.RefID != fmt.Sprint(writeoff.ID) {
		t.Errorf("writeoff movement = %+v", last)
	}
	before := movements[len(movements)-2]
	if before.Kind != farmacia.MovementSaleReturn || before.Quantity != 1 ||
		before.RefType != "sale_return" || before.RefID != fmt.Sprint(writeoff.ID) {
		t.Errorf("inbound return movement = %+v", before)
	}

	beforeReturns := countRows(t, s, "sale_returns")
	beforeLines := countRows(t, s, "sale_return_lines")
	beforeMovements := countRows(t, s, "stock_movements")
	_, err = s.SaleReturn(farmacia.SaleReturn{
		SaleID: sale.ID, UserID: user.ID, ReturnedAt: testTime(2026, 6, 1, 13, 0),
		Restock: true,
		Lines:   []farmacia.SaleReturnLine{{SaleLineID: saleLineID, Quantity: 2}},
	})
	if !errors.Is(err, farmacia.ErrReturnExceedsSaleLine) {
		t.Fatalf("over-return error = %v, want ErrReturnExceedsSaleLine", err)
	}
	if got := countRows(t, s, "sale_returns"); got != beforeReturns {
		t.Errorf("sale_returns = %d after rollback, want %d", got, beforeReturns)
	}
	if got := countRows(t, s, "sale_return_lines"); got != beforeLines {
		t.Errorf("sale_return_lines = %d after rollback, want %d", got, beforeLines)
	}
	if got := countRows(t, s, "stock_movements"); got != beforeMovements {
		t.Errorf("stock_movements = %d after rollback, want %d", got, beforeMovements)
	}
	lot, _ = s.Lot(lotID)
	if lot.QuantityOnHand != 8 {
		t.Errorf("lot after rejected return = %d, want 8", lot.QuantityOnHand)
	}
	loaded, err := s.SaleReturnRecord(restocked.ID)
	if err != nil || loaded.TotalCents != 2400 || !loaded.Restock || len(loaded.Lines) != 1 {
		t.Fatalf("SaleReturnRecord() = %+v, %v", loaded, err)
	}
}

func TestSaleReturnNoRestockWhenLotEmptyStillBalancesLedger(t *testing.T) {
	s := openTestStore(t)
	branch := mustBranch(t, s, "B1", "Centro")
	user := mustUser(t, s, "Cajera", farmacia.RoleCashier)
	supplier := mustSupplier(t, s, "Drogueria")
	product := mustProduct(t, s, "P1", "Ibuprofeno")
	pos := mustPointOfSale(t, s, branch.ID, "C1", "Caja 1")
	session := mustOpenSession(t, s, pos.ID, user.ID, 0, testTime(2026, 6, 1, 8, 0))
	items := receiveLots(t, s, branch.ID, supplier.ID, product.ID, "R-1", testTime(2026, 6, 1, 9, 0),
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"L1", testDate(2027, 1, 31), 2},
	)
	lotID := items[0].LotID
	sale, err := s.Sell(farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		UserID: user.ID, SoldAt: testTime(2026, 6, 1, 10, 0), DocType: farmacia.DocRecibo,
		Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 2, UnitPriceCents: 1000}},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 2000}},
	})
	if err != nil {
		t.Fatalf("Sell() error = %v", err)
	}
	if lot, _ := s.Lot(lotID); lot.QuantityOnHand != 0 {
		t.Fatalf("lot after selling all = %d, want 0", lot.QuantityOnHand)
	}
	if _, err := s.SaleReturn(farmacia.SaleReturn{
		SaleID: sale.ID, UserID: user.ID, ReturnedAt: testTime(2026, 6, 1, 11, 0),
		Reason: "vencido", Restock: false,
		Lines: []farmacia.SaleReturnLine{{SaleLineID: sale.Lines[0].ID, Quantity: 1}},
	}); err != nil {
		t.Fatalf("SaleReturn(no restock, empty lot) error = %v", err)
	}
	lot, _ := s.Lot(lotID)
	if lot.QuantityOnHand != 0 || lot.QuantityOnHand != movementSum(t, s, lotID) {
		t.Fatalf("lot after no-restock return = %d (sum %d), want 0", lot.QuantityOnHand, movementSum(t, s, lotID))
	}
	movements, _ := s.StockMovementsByLot(lotID)
	if len(movements) != 4 { // receipt, sale, sale_return, expiry_writeoff
		t.Fatalf("movements = %+v, want 4 balanced rows", movements)
	}
	last := movements[len(movements)-1]
	if last.Kind != farmacia.MovementExpiryWriteoff || last.Quantity != -1 {
		t.Errorf("writeoff movement = %+v", last)
	}
}

func TestVoidSaleRestoresStockAndRejectsReturns(t *testing.T) {
	s := openTestStore(t)
	branch := mustBranch(t, s, "B1", "Centro")
	user := mustUser(t, s, "Cajera", farmacia.RoleCashier)
	supplier := mustSupplier(t, s, "Drogueria")
	product := mustProduct(t, s, "P1", "Ibuprofeno")
	pos := mustPointOfSale(t, s, branch.ID, "C1", "Caja 1")
	session := mustOpenSession(t, s, pos.ID, user.ID, 0, testTime(2026, 6, 1, 8, 0))
	items := receiveLots(t, s, branch.ID, supplier.ID, product.ID, "R-1", testTime(2026, 6, 1, 9, 0),
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"L1", testDate(2027, 1, 31), 10},
	)
	lotID := items[0].LotID
	newSale := func(at time.Time) farmacia.Sale {
		t.Helper()
		sale, err := s.Sell(farmacia.Sale{
			BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
			UserID: user.ID, SoldAt: at, DocType: farmacia.DocRecibo,
			Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 4, UnitPriceCents: 1000}},
			Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 4000}},
		})
		if err != nil {
			t.Fatalf("Sell() error = %v", err)
		}
		return sale
	}
	sale := newSale(testTime(2026, 6, 1, 10, 0))
	if lot, _ := s.Lot(lotID); lot.QuantityOnHand != 6 {
		t.Fatalf("lot after sale = %d, want 6", lot.QuantityOnHand)
	}
	if err := s.VoidSale(sale.ID, user.ID, testTime(2026, 6, 1, 11, 0)); err != nil {
		t.Fatalf("VoidSale() error = %v", err)
	}
	loaded, err := s.Sale(sale.ID)
	if err != nil || loaded.Status != farmacia.SaleVoided {
		t.Fatalf("Sale after void = %+v, %v", loaded, err)
	}
	lot, _ := s.Lot(lotID)
	if lot.QuantityOnHand != 10 || lot.QuantityOnHand != movementSum(t, s, lotID) {
		t.Fatalf("lot after void = %d (sum %d), want 10", lot.QuantityOnHand, movementSum(t, s, lotID))
	}
	movements, _ := s.StockMovementsByLot(lotID)
	last := movements[len(movements)-1]
	if last.Kind != farmacia.MovementSaleReturn || last.Quantity != 4 {
		t.Errorf("void movement = %+v", last)
	}
	beforeMovements := countRows(t, s, "stock_movements")
	if err := s.VoidSale(sale.ID, user.ID, testTime(2026, 6, 1, 12, 0)); !errors.Is(err, farmacia.ErrSaleAlreadyVoided) {
		t.Errorf("second VoidSale() error = %v, want ErrSaleAlreadyVoided", err)
	}
	if got := countRows(t, s, "stock_movements"); got != beforeMovements {
		t.Errorf("movements changed after rejected void: %d, want %d", got, beforeMovements)
	}

	withReturn := newSale(testTime(2026, 6, 1, 13, 0))
	if _, err := s.SaleReturn(farmacia.SaleReturn{
		SaleID: withReturn.ID, UserID: user.ID, ReturnedAt: testTime(2026, 6, 1, 14, 0),
		Restock: true,
		Lines:   []farmacia.SaleReturnLine{{SaleLineID: withReturn.Lines[0].ID, Quantity: 1}},
	}); err != nil {
		t.Fatalf("SaleReturn() error = %v", err)
	}
	beforeMovements = countRows(t, s, "stock_movements")
	if err := s.VoidSale(withReturn.ID, user.ID, testTime(2026, 6, 1, 15, 0)); !errors.Is(err, farmacia.ErrSaleHasReturns) {
		t.Errorf("VoidSale(with return) error = %v, want ErrSaleHasReturns", err)
	}
	if got := countRows(t, s, "stock_movements"); got != beforeMovements {
		t.Errorf("movements changed after rejected void: %d, want %d", got, beforeMovements)
	}
}

func TestCashSessionMovementsAndCloseTotals(t *testing.T) {
	s := openTestStore(t)
	branch := mustBranch(t, s, "B1", "Centro")
	user := mustUser(t, s, "Cajera", farmacia.RoleCashier)
	supplier := mustSupplier(t, s, "Drogueria")
	product := mustProduct(t, s, "P1", "Ibuprofeno")
	pos := mustPointOfSale(t, s, branch.ID, "C1", "Caja 1")
	openedAt := testTime(2026, 6, 1, 8, 0)
	session, err := s.OpenCashSession(farmacia.CashSession{
		PointOfSaleID: pos.ID, OpenedBy: user.ID, OpenedAt: openedAt, OpeningCents: 10000,
	})
	if err != nil {
		t.Fatalf("OpenCashSession() error = %v", err)
	}
	if session.ID == 0 || session.Status != farmacia.CashOpen || session.OpeningCents != 10000 ||
		!session.OpenedAt.Equal(openedAt) {
		t.Fatalf("OpenCashSession() = %+v", session)
	}
	in, err := s.CashMovement(farmacia.CashMovement{
		SessionID: session.ID, Kind: farmacia.CashIn, AmountCents: 2000,
		Reason: "aporte", UserID: user.ID, At: testTime(2026, 6, 1, 8, 30),
	})
	if err != nil || in.ID == 0 {
		t.Fatalf("CashMovement(in) = %+v, %v", in, err)
	}
	if _, err := s.CashMovement(farmacia.CashMovement{
		SessionID: session.ID, Kind: farmacia.CashOut, AmountCents: 500,
		Reason: "cambio", UserID: user.ID, At: testTime(2026, 6, 1, 9, 0),
	}); err != nil {
		t.Fatalf("CashMovement(out) error = %v", err)
	}

	items := receiveLots(t, s, branch.ID, supplier.ID, product.ID, "R-1", testTime(2026, 6, 1, 9, 30),
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"L1", testDate(2027, 1, 31), 10},
	)
	_ = items
	sale1, err := s.Sell(farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		UserID: user.ID, SoldAt: testTime(2026, 6, 1, 10, 0), DocType: farmacia.DocRecibo,
		Lines: []farmacia.SaleLine{{ProductID: product.ID, Quantity: 2, UnitPriceCents: 1500}},
		Payments: []farmacia.Payment{
			{Method: farmacia.PaymentCash, AmountCents: 2000},
			{Method: farmacia.PaymentCard, AmountCents: 1000},
		},
	})
	if err != nil {
		t.Fatalf("Sell() error = %v", err)
	}
	sale2, err := s.Sell(farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		UserID: user.ID, SoldAt: testTime(2026, 6, 1, 10, 30), DocType: farmacia.DocRecibo,
		Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 1, UnitPriceCents: 1000}},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 1000}},
	})
	if err != nil {
		t.Fatalf("second Sell() error = %v", err)
	}
	if err := s.VoidSale(sale2.ID, user.ID, testTime(2026, 6, 1, 11, 0)); err != nil {
		t.Fatalf("VoidSale() error = %v", err)
	}
	_ = sale1

	closedAt := testTime(2026, 6, 1, 20, 0)
	closed, err := s.CloseCashSession(session.ID, user.ID, closedAt)
	if err != nil {
		t.Fatalf("CloseCashSession() error = %v", err)
	}
	// 10000 opening + 2000 in - 500 out + 2000 cash sale (card ignored, voided excluded).
	if closed.Status != farmacia.CashClosed || closed.ClosingCents != 13500 ||
		closed.ClosedBy != user.ID || !closed.ClosedAt.Equal(closedAt) {
		t.Fatalf("CloseCashSession() = %+v, want closing 13500", closed)
	}
	loaded, err := s.CashSession(session.ID)
	if err != nil || loaded.Status != farmacia.CashClosed || loaded.ClosingCents != 13500 {
		t.Fatalf("CashSession() = %+v, %v", loaded, err)
	}
	movements, err := s.CashMovementsBySession(session.ID)
	if err != nil || len(movements) != 2 || movements[0].ID != in.ID {
		t.Fatalf("CashMovementsBySession() = %+v, %v", movements, err)
	}
	if _, err := s.CashMovement(farmacia.CashMovement{
		SessionID: session.ID, Kind: farmacia.CashIn, AmountCents: 100,
		At: testTime(2026, 6, 1, 21, 0),
	}); !errors.Is(err, farmacia.ErrCashSessionClosed) {
		t.Errorf("CashMovement(closed session) error = %v, want ErrCashSessionClosed", err)
	}
	if _, err := s.CloseCashSession(session.ID, user.ID, closedAt.Add(time.Hour)); !errors.Is(err, farmacia.ErrCashSessionClosed) {
		t.Errorf("second CloseCashSession() error = %v, want ErrCashSessionClosed", err)
	}
	if sessions, err := s.CashSessionsByPointOfSale(pos.ID); err != nil || len(sessions) != 1 {
		t.Fatalf("CashSessionsByPointOfSale() = %+v, %v", sessions, err)
	}
}

func TestCloseCashSessionCountedRecordsCountAndDifference(t *testing.T) {
	s := openTestStore(t)
	branch := mustBranch(t, s, "B1", "Centro")
	user := mustUser(t, s, "Cajera", farmacia.RoleCashier)
	supplier := mustSupplier(t, s, "Drogueria")
	product := mustProduct(t, s, "P1", "Ibuprofeno")
	pos := mustPointOfSale(t, s, branch.ID, "C1", "Caja 1")

	session := mustOpenSession(t, s, pos.ID, user.ID, 10000, testTime(2026, 6, 1, 8, 0))
	if _, err := s.CashMovement(farmacia.CashMovement{
		SessionID: session.ID, Kind: farmacia.CashIn, AmountCents: 2000,
		Reason: "aporte", UserID: user.ID, At: testTime(2026, 6, 1, 8, 30),
	}); err != nil {
		t.Fatal(err)
	}
	receiveLots(t, s, branch.ID, supplier.ID, product.ID, "R-1", testTime(2026, 6, 1, 9, 0),
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"L1", testDate(2027, 1, 31), 5},
	)
	if _, err := s.Sell(farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		UserID: user.ID, SoldAt: testTime(2026, 6, 1, 10, 0), DocType: farmacia.DocRecibo,
		Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 1, UnitPriceCents: 2000}},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 2000}},
	}); err != nil {
		t.Fatal(err)
	}

	closedAt := testTime(2026, 6, 1, 20, 0)
	closed, err := s.CloseCashSessionCounted(session.ID, user.ID, closedAt, 13500)
	if err != nil {
		t.Fatalf("CloseCashSessionCounted() error = %v", err)
	}
	// Expected 10000 + 2000 + 2000 = 14000; counted 13500 records a 500 shortage.
	if closed.Status != farmacia.CashClosed || closed.ClosingCents != 13500 ||
		closed.ClosedBy != user.ID || !closed.ClosedAt.Equal(closedAt) {
		t.Fatalf("CloseCashSessionCounted() = %+v, want closing 13500", closed)
	}
	loaded, err := s.CashSession(session.ID)
	if err != nil || loaded.ClosingCents != 13500 || loaded.Status != farmacia.CashClosed {
		t.Fatalf("CashSession() = %+v, %v", loaded, err)
	}
	movements, err := s.CashMovementsBySession(session.ID)
	if err != nil || len(movements) != 2 {
		t.Fatalf("CashMovementsBySession() = %+v, err = %v", movements, err)
	}
	adjustment := movements[1]
	if adjustment.Kind != farmacia.CashOut || adjustment.AmountCents != 500 ||
		adjustment.Reason != "Ajuste de cierre (faltante)" || adjustment.UserID != user.ID ||
		!adjustment.At.Equal(closedAt) {
		t.Errorf("shortage adjustment = %+v", adjustment)
	}
	if _, err := s.CloseCashSessionCounted(session.ID, user.ID, closedAt.Add(time.Hour), 13500); !errors.Is(err, farmacia.ErrCashSessionClosed) {
		t.Errorf("second CloseCashSessionCounted() error = %v, want ErrCashSessionClosed", err)
	}

	// A surplus adds a cash-in adjustment and stores the counted total.
	surplus := mustOpenSession(t, s, pos.ID, user.ID, 1000, testTime(2026, 6, 2, 8, 0))
	closedSurplus, err := s.CloseCashSessionCounted(surplus.ID, user.ID, testTime(2026, 6, 2, 20, 0), 1500)
	if err != nil || closedSurplus.ClosingCents != 1500 {
		t.Fatalf("surplus close = %+v, err = %v", closedSurplus, err)
	}
	surplusMovements, err := s.CashMovementsBySession(surplus.ID)
	if err != nil || len(surplusMovements) != 1 || surplusMovements[0].Kind != farmacia.CashIn ||
		surplusMovements[0].AmountCents != 500 || surplusMovements[0].Reason != "Ajuste de cierre (sobrante)" {
		t.Errorf("surplus movements = %+v, err = %v", surplusMovements, err)
	}

	// Exact count adds no adjustment.
	exact := mustOpenSession(t, s, pos.ID, user.ID, 1000, testTime(2026, 6, 3, 8, 0))
	if closedExact, err := s.CloseCashSessionCounted(exact.ID, user.ID, testTime(2026, 6, 3, 20, 0), 1000); err != nil || closedExact.ClosingCents != 1000 {
		t.Fatalf("exact close = %+v, err = %v", closedExact, err)
	}
	if exactMovements, err := s.CashMovementsBySession(exact.ID); err != nil || len(exactMovements) != 0 {
		t.Errorf("exact movements = %+v, err = %v", exactMovements, err)
	}

	// Negative counted amounts are rejected and leave the session open.
	rejected := mustOpenSession(t, s, pos.ID, user.ID, 1000, testTime(2026, 6, 4, 8, 0))
	if _, err := s.CloseCashSessionCounted(rejected.ID, user.ID, testTime(2026, 6, 4, 20, 0), -1); !errors.Is(err, farmacia.ErrNegativeAmount) {
		t.Errorf("negative counted error = %v, want ErrNegativeAmount", err)
	}
	stillOpen, err := s.CashSession(rejected.ID)
	if err != nil || stillOpen.Status != farmacia.CashOpen {
		t.Errorf("session after rejected close = %+v, err = %v", stillOpen, err)
	}
}
