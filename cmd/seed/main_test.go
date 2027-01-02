package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"farmacia-go/internal/farmacia"
	"farmacia-go/internal/storage"
)

func TestDatabasePathResolution(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, "nested", "custom.db")
	t.Setenv(dbEnvName, envPath)
	got, err := databasePath()
	if err != nil {
		t.Fatalf("databasePath() error = %v", err)
	}
	if got != envPath {
		t.Fatalf("databasePath() = %q, want %q", got, envPath)
	}
	if _, err := os.Stat(filepath.Dir(envPath)); err != nil {
		t.Fatalf("databasePath() did not create parent directory: %v", err)
	}

	t.Setenv(dbEnvName, "")
	t.Setenv("XDG_CONFIG_HOME", dir)
	got, err = databasePath()
	if err != nil {
		t.Fatalf("databasePath() default error = %v", err)
	}
	want := filepath.Join(dir, "farmacia-go", "farmacia.db")
	if got != want {
		t.Fatalf("databasePath() default = %q, want %q", got, want)
	}
}

func TestPrepareDatabaseRefusesNonEmptyAndResetArchives(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "farmacia.db")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("open setup store: %v", err)
	}
	if _, err := store.SaveProduct(farmacia.Product{
		Code: "P-1", Name: "Producto existente", PackSize: 1,
		DispenseCategory: farmacia.DispenseOTC, IsActive: true,
	}); err != nil {
		t.Fatalf("SaveProduct: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close setup store: %v", err)
	}

	gotStore, backup, err := prepareDatabase(path, false, now)
	if !errors.Is(err, errDatabaseHasProducts) {
		t.Fatalf("prepareDatabase(reset=false) error = %v, want errDatabaseHasProducts", err)
	}
	if gotStore != nil {
		_ = gotStore.Close()
		t.Fatal("prepareDatabase(reset=false) returned a store")
	}
	if backup != "" {
		t.Fatalf("prepareDatabase(reset=false) backup = %q, want empty", backup)
	}
	check, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen after refused reset: %v", err)
	}
	products, err := check.Products()
	if err != nil {
		t.Fatalf("Products after refusal: %v", err)
	}
	if len(products) != 1 || products[0].Code != "P-1" {
		t.Fatalf("refusal changed products: %+v", products)
	}
	_ = check.Close()

	resetStore, backup, err := prepareDatabase(path, true, now)
	if err != nil {
		t.Fatalf("prepareDatabase(reset=true) error = %v", err)
	}
	defer resetStore.Close()
	if backup == "" || !strings.Contains(filepath.Base(backup), ".pre-seed-") {
		t.Fatalf("reset backup = %q, want <name>.pre-seed-<timestamp>", backup)
	}
	if _, err := os.Stat(backup); err != nil {
		t.Fatalf("backup file missing: %v", err)
	}
	if products, err := resetStore.Products(); err != nil || len(products) != 0 {
		t.Fatalf("Products after reset = %+v, %v; want empty", products, err)
	}
}

func openSeedStore(t *testing.T) (*storage.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "farmacia.db")
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	return store, path
}

func TestSeedSimulationSixMonthsInvariants(t *testing.T) {
	today := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	store, path := openSeedStore(t)
	if err := seedSimulation(store, today, 6, seedBase); err != nil {
		t.Fatalf("seedSimulation: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("close seeded store: %v", err)
	}

	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen seeded store: %v", err)
	}
	defer store.Close()

	products, err := store.Products()
	if err != nil {
		t.Fatalf("Products: %v", err)
	}
	if len(products) != 22 {
		t.Fatalf("Products = %d, want 22", len(products))
	}
	categories := map[farmacia.DispenseCategory]bool{}
	for _, p := range products {
		categories[p.DispenseCategory] = true
		if !p.IsActive {
			t.Errorf("product %s is inactive", p.Code)
		}
		history, err := store.PriceHistory(p.ID)
		if err != nil {
			t.Fatalf("PriceHistory(%s): %v", p.Code, err)
		}
		if len(history) < 2 || len(history) > 4 {
			t.Errorf("product %s has %d price rows, want 2..4", p.Code, len(history))
		}
	}
	for _, category := range []farmacia.DispenseCategory{
		farmacia.DispenseOTC, farmacia.DispenseReceta, farmacia.DispenseArchivada,
		farmacia.DispenseValorada, farmacia.DispenseRestringido,
	} {
		if !categories[category] {
			t.Errorf("no product in category %s", category)
		}
	}

	lots, err := store.Lots()
	if err != nil {
		t.Fatalf("Lots: %v", err)
	}
	for _, lot := range lots {
		if lot.QuantityOnHand < 0 {
			t.Errorf("lot %d has negative quantity %d", lot.ID, lot.QuantityOnHand)
		}
		movements, err := store.StockMovementsByLot(lot.ID)
		if err != nil {
			t.Fatalf("StockMovementsByLot(%d): %v", lot.ID, err)
		}
		sum := 0
		for _, m := range movements {
			sum += m.Quantity
		}
		if sum != lot.QuantityOnHand {
			t.Errorf("lot %d quantity_on_hand = %d, sum of movements = %d", lot.ID, lot.QuantityOnHand, sum)
		}
	}

	movements, err := store.StockMovements()
	if err != nil {
		t.Fatalf("StockMovements: %v", err)
	}
	kinds := map[farmacia.MovementKind]bool{}
	for _, m := range movements {
		kinds[m.Kind] = true
	}
	for _, kind := range []farmacia.MovementKind{
		farmacia.MovementReceipt, farmacia.MovementSale, farmacia.MovementSaleReturn,
		farmacia.MovementTransferIn, farmacia.MovementTransferOut, farmacia.MovementAdjustmentOut,
		farmacia.MovementDamage, farmacia.MovementExpiryWriteoff,
	} {
		if !kinds[kind] {
			t.Errorf("kardex has no movement kind %s", kind)
		}
	}

	sales, err := store.Sales()
	if err != nil {
		t.Fatalf("Sales: %v", err)
	}
	if len(sales) == 0 {
		t.Fatal("no sales were seeded")
	}
	priceCache := make(map[int64][]farmacia.Price)
	coverageSales := 0
	mixedPaymentSales := 0
	for _, sale := range sales {
		if sale.Status != farmacia.SaleCompleted {
			t.Errorf("sale %d status = %s, want completed", sale.ID, sale.Status)
		}
		if sale.Coverage != nil && sale.Coverage.CoveredCents > 0 && sale.Coverage.CopayCents > 0 {
			coverageSales++
		}
		nonCoveragePayments := 0
		for _, p := range sale.Payments {
			if p.Method != farmacia.PaymentCoverage {
				nonCoveragePayments++
			}
		}
		if nonCoveragePayments > 1 {
			mixedPaymentSales++
		}
		for _, line := range sale.Lines {
			history, ok := priceCache[line.ProductID]
			if !ok {
				history, err = store.PriceHistory(line.ProductID)
				if err != nil {
					t.Fatalf("PriceHistory(%d): %v", line.ProductID, err)
				}
				priceCache[line.ProductID] = history
			}
			var best farmacia.Price
			found := false
			for _, pr := range history {
				if pr.ValidFrom.After(sale.SoldAt) {
					continue
				}
				if !found || pr.ValidFrom.After(best.ValidFrom) || (pr.ValidFrom.Equal(best.ValidFrom) && pr.ID > best.ID) {
					best = pr
					found = true
				}
			}
			if !found {
				t.Errorf("sale %d line product %d has no price at %s", sale.ID, line.ProductID, sale.SoldAt)
				continue
			}
			if line.UnitPriceCents != best.PriceCents {
				t.Errorf("sale %d line product %d price snapshot = %d, price at sale = %d",
					sale.ID, line.ProductID, line.UnitPriceCents, best.PriceCents)
			}
		}
	}
	if coverageSales == 0 {
		t.Error("no sales with coverage were seeded")
	}
	if mixedPaymentSales == 0 {
		t.Error("no sales with mixed payments were seeded")
	}

	returns, err := store.SaleReturns()
	if err != nil {
		t.Fatalf("SaleReturns: %v", err)
	}
	restock, noRestock := 0, 0
	for _, ret := range returns {
		if ret.Restock {
			restock++
		} else {
			noRestock++
		}
	}
	if restock == 0 || noRestock == 0 {
		t.Errorf("returns restock=%d noRestock=%d, want both > 0", restock, noRestock)
	}

	prescriptions, err := store.Prescriptions()
	if err != nil {
		t.Fatalf("Prescriptions: %v", err)
	}
	for _, p := range prescriptions {
		if p.Kind.RequiresRetention() && !p.Retained {
			t.Errorf("prescription %d kind %s is not retained", p.ID, p.Kind)
		}
		for _, item := range p.Items {
			if item.QuantityDispensed > item.QuantityPrescribed {
				t.Errorf("prescription %d item dispensed %d > prescribed %d", p.ID, item.QuantityDispensed, item.QuantityPrescribed)
			}
		}
	}
	for _, kind := range []farmacia.PrescriptionKind{
		farmacia.PrescriptionMedica, farmacia.PrescriptionArchivada, farmacia.PrescriptionValorada,
	} {
		ds, err := store.DispensingsByKind(kind)
		if err != nil {
			t.Fatalf("DispensingsByKind(%s): %v", kind, err)
		}
		if len(ds) == 0 {
			t.Errorf("no dispensings for kind %s", kind)
			continue
		}
		for i, d := range ds {
			if d.Folio != i+1 {
				t.Errorf("kind %s dispensing %d folio = %d, want %d", kind, i, d.Folio, i+1)
				break
			}
		}
	}

	orders, err := store.PurchaseOrders()
	if err != nil {
		t.Fatalf("PurchaseOrders: %v", err)
	}
	var draft, received int
	for _, o := range orders {
		switch o.Status {
		case farmacia.OrderDraft:
			draft++
			for _, item := range o.Items {
				if item.QuantityReceived != 0 {
					t.Errorf("draft order %d item received = %d, want 0", o.ID, item.QuantityReceived)
				}
			}
		case farmacia.OrderReceived:
			received++
			if len(o.Items) < 2 {
				t.Errorf("received order %d has %d items, want at least 2", o.ID, len(o.Items))
			}
			for _, item := range o.Items {
				if item.QuantityReceived != item.QuantityOrdered {
					t.Errorf("received order %d item ordered=%d received=%d", o.ID, item.QuantityOrdered, item.QuantityReceived)
				}
			}
		}
	}
	if draft != 1 || received != 1 {
		t.Errorf("purchase orders draft=%d received=%d, want 1 and 1", draft, received)
	}

	sessions, err := store.CashSessions()
	if err != nil {
		t.Fatalf("CashSessions: %v", err)
	}
	openCount := 0
	var openSession farmacia.CashSession
	for _, cs := range sessions {
		if cs.Status == farmacia.CashOpen {
			openCount++
			openSession = cs
		}
	}
	if openCount != 1 {
		t.Fatalf("open cash sessions = %d, want 1", openCount)
	}
	pos, err := store.PointOfSale(openSession.PointOfSaleID)
	if err != nil {
		t.Fatalf("PointOfSale(open): %v", err)
	}
	branch, err := store.Branch(pos.BranchID)
	if err != nil {
		t.Fatalf("Branch(open): %v", err)
	}
	if branch.Code != "CC" {
		t.Errorf("open session is in branch %s, want CC", branch.Code)
	}
}

func summaryFingerprint(t *testing.T, today time.Time, months int) string {
	t.Helper()
	store, path := openSeedStore(t)
	if err := seedSimulation(store, today, months, seedBase); err != nil {
		t.Fatalf("seedSimulation: %v", err)
	}
	_ = store.Close()
	store, err := storage.Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer store.Close()
	sales, err := store.Sales()
	if err != nil {
		t.Fatalf("Sales: %v", err)
	}
	movements, err := store.StockMovements()
	if err != nil {
		t.Fatalf("StockMovements: %v", err)
	}
	dispensings, err := store.Dispensings()
	if err != nil {
		t.Fatalf("Dispensings: %v", err)
	}
	var total int64
	for _, s := range sales {
		total += s.TotalCents
	}
	lastDoc := ""
	if len(sales) > 0 {
		lastDoc = sales[len(sales)-1].DocNumber
	}
	return strings.Join([]string{
		itoa(len(sales)), itoa64(total), itoa(len(movements)), itoa(len(dispensings)), lastDoc,
	}, "|")
}

func itoa(v int) string     { return strconv.Itoa(v) }
func itoa64(v int64) string { return strconv.FormatInt(v, 10) }

func TestSeedSimulationDeterministic(t *testing.T) {
	today := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	a := summaryFingerprint(t, today, 2)
	b := summaryFingerprint(t, today, 2)
	if a != b {
		t.Fatalf("seeding is not deterministic:\n  run1 = %s\n  run2 = %s", a, b)
	}
}
