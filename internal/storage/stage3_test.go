package storage

import (
	"errors"
	"testing"
	"time"

	"farmacia-go/internal/farmacia"
)

func mustPrescriber(t *testing.T, s *Store, name, license string) farmacia.Prescriber {
	t.Helper()
	p, err := s.SavePrescriber(farmacia.Prescriber{
		Name: name, LicenseNumber: license, Specialty: "General", IsActive: true,
	})
	if err != nil {
		t.Fatalf("SavePrescriber(%q) error = %v", license, err)
	}
	return p
}

func mustInsurer(t *testing.T, s *Store, name string, kind farmacia.InsurerKind) farmacia.Insurer {
	t.Helper()
	i, err := s.SaveInsurer(farmacia.Insurer{Name: name, Kind: kind, IsActive: true})
	if err != nil {
		t.Fatalf("SaveInsurer(%q) error = %v", name, err)
	}
	return i
}

func mustPolicy(t *testing.T, s *Store, customerID, insurerID int64, percent int, from, to time.Time) farmacia.PatientPolicy {
	t.Helper()
	p, err := s.SavePatientPolicy(farmacia.PatientPolicy{
		CustomerID: customerID, InsurerID: insurerID, AffiliateNumber: "AFF-1",
		CoveragePercent: percent, ValidFrom: from, ValidTo: to,
	})
	if err != nil {
		t.Fatalf("SavePatientPolicy() error = %v", err)
	}
	return p
}

func mustStage3Product(t *testing.T, s *Store, code, name string, category farmacia.DispenseCategory) farmacia.Product {
	t.Helper()
	p, err := s.SaveProduct(farmacia.Product{
		Code: code, Name: name, GenericName: name, PackSize: 10,
		DispenseCategory: category, IsActive: true,
	})
	if err != nil {
		t.Fatalf("SaveProduct(%q) error = %v", code, err)
	}
	return p
}

func mustPrescription(t *testing.T, s *Store, p farmacia.Prescription) farmacia.Prescription {
	t.Helper()
	created, err := s.CreatePrescription(p)
	if err != nil {
		t.Fatalf("CreatePrescription() error = %v", err)
	}
	return created
}

func TestStageThreeSchemaTablesAndConstraints(t *testing.T) {
	s := openTestStore(t)
	for _, table := range []string{
		"prescribers", "prescriptions", "prescription_items", "dispensings",
		"insurers", "patient_policies", "sale_coverages",
	} {
		var found int
		if err := s.db.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table).Row().Scan(&found); err != nil {
			t.Fatalf("checking table %s: %v", table, err)
		}
		if found != 1 {
			t.Errorf("table %s missing from stage 3 schema", table)
		}
	}

	branch := mustBranch(t, s, "B1", "Centro")
	user := mustUser(t, s, "Regente", farmacia.RolePharmacist)
	customer := mustCustomer(t, s, "Ana Perez", farmacia.CustomerCI, "1234567")
	prescriber := mustPrescriber(t, s, "Dra. Perez", "MP-1")
	product := mustStage3Product(t, s, "P1", "Diazepam", farmacia.DispenseArchivada)
	pos := mustPointOfSale(t, s, branch.ID, "C1", "Caja 1")
	insurer := mustInsurer(t, s, "Caja Nacional", farmacia.InsurerCaja)

	if err := s.db.Exec(`INSERT INTO prescribers (name, license_number) VALUES ('Otra', ?)`, prescriber.LicenseNumber).Error; err == nil {
		t.Error("duplicate prescriber license accepted, want UNIQUE violation")
	}
	if err := s.db.Exec(`INSERT INTO prescriptions (prescriber_id, kind, issued_on, valid_until) VALUES (?, 'libre', '2026-06-01', '2026-06-30')`, prescriber.ID).Error; err == nil {
		t.Error("invalid prescription kind accepted, want CHECK violation")
	}
	if err := s.db.Exec(`INSERT INTO prescriptions (prescriber_id, kind, issued_on, valid_until, patient_doc) VALUES (?, 'archivada', '2026-06-01', '2026-06-30', '')`, prescriber.ID).Error; err == nil {
		t.Error("archivada without patient doc accepted, want CHECK violation")
	}
	if err := s.db.Exec(`INSERT INTO prescriptions (prescriber_id, kind, issued_on, valid_until) VALUES (999999, 'medica', '2026-06-01', '2026-06-30')`).Error; err == nil {
		t.Error("prescription with missing prescriber accepted, want FK violation")
	}
	if err := s.db.Exec(`INSERT INTO prescription_items (prescription_id, prescribed_name, quantity_prescribed, quantity_dispensed) VALUES (999999, 'X', 1, 0)`).Error; err == nil {
		t.Error("prescription item with missing prescription accepted, want FK violation")
	}
	if err := s.db.Exec(`INSERT INTO insurers (name, kind) VALUES ('X', 'obra')`).Error; err == nil {
		t.Error("invalid insurer kind accepted, want CHECK violation")
	}
	if err := s.db.Exec(`INSERT INTO patient_policies (customer_id, insurer_id, coverage_percent, valid_from) VALUES (?, ?, 101, '2026-01-01')`, customer.ID, insurer.ID).Error; err == nil {
		t.Error("coverage percent over 100 accepted, want CHECK violation")
	}
	if err := s.db.Exec(`INSERT INTO patient_policies (customer_id, insurer_id, coverage_percent, valid_from) VALUES (?, 999999, 50, '2026-01-01')`, customer.ID).Error; err == nil {
		t.Error("policy with missing insurer accepted, want FK violation")
	}
	policy := mustPolicy(t, s, customer.ID, insurer.ID, 80, testDate(2026, 1, 1), testDate(2026, 12, 31))

	var prescriptionID int64
	if err := s.db.Exec(`INSERT INTO prescriptions (customer_id, prescriber_id, kind, issued_on, valid_until, patient_doc) VALUES (?, ?, 'medica', '2026-06-01', '2026-06-30', '')`, customer.ID, prescriber.ID).Error; err != nil {
		t.Fatalf("valid prescription insert: %v", err)
	}
	if err := s.db.Raw(`SELECT id FROM prescriptions WHERE prescriber_id = ? ORDER BY id DESC LIMIT 1`, prescriber.ID).Row().Scan(&prescriptionID); err != nil {
		t.Fatal(err)
	}
	var itemID int64
	if err := s.db.Exec(`INSERT INTO prescription_items (prescription_id, product_id, prescribed_name, quantity_prescribed) VALUES (?, ?, 'Diazepam', 2)`, prescriptionID, product.ID).Error; err != nil {
		t.Fatalf("valid item insert: %v", err)
	}
	if err := s.db.Raw(`SELECT id FROM prescription_items ORDER BY id DESC LIMIT 1`).Row().Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	if err := s.db.Exec(`INSERT INTO prescription_items (prescription_id, prescribed_name, quantity_prescribed, quantity_dispensed) VALUES (?, 'X', 1, 2)`, prescriptionID).Error; err == nil {
		t.Error("item dispensed over prescribed accepted, want CHECK violation")
	}
	if err := s.db.Exec(`INSERT INTO prescription_items (prescription_id, prescribed_name, quantity_prescribed) VALUES (?, 'X', 0)`, prescriptionID).Error; err == nil {
		t.Error("item with zero quantity accepted, want CHECK violation")
	}
	var saleID, lotID int64
	// A sale needs a session; use repository helpers for the minimum valid rows.
	session := mustOpenSession(t, s, pos.ID, user.ID, 0, testTime(2026, 6, 1, 8, 0))
	supplier := mustSupplier(t, s, "Drogueria")
	items := receiveLots(t, s, branch.ID, supplier.ID, product.ID, "R-1", testTime(2026, 6, 1, 9, 0),
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"L1", testDate(2027, 1, 31), 5},
	)
	lotID = items[0].LotID
	sale, err := s.Sell(farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		UserID: user.ID, SoldAt: testTime(2026, 6, 1, 10, 0), DocType: farmacia.DocRecibo,
		Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 1, UnitPriceCents: 1000}},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 1000}},
	})
	if err != nil {
		// The archived product requires a prescription; the schema probe only
		// needs a sale, so insert one directly for constraint checks below.
		if err := s.db.Exec(`INSERT INTO sales (branch_id, point_of_sale_id, cash_session_id, number, sold_at, subtotal_cents, total_cents, doc_type, doc_number) VALUES (?, ?, ?, 99, '2026-06-01T10:00:00.000000000Z', 1000, 1000, 'recibo', 'R-000099')`, branch.ID, pos.ID, session.ID).Error; err != nil {
			t.Fatalf("insert probe sale: %v", err)
		}
		if err := s.db.Raw(`SELECT id FROM sales ORDER BY id DESC LIMIT 1`).Row().Scan(&saleID); err != nil {
			t.Fatal(err)
		}
	} else {
		saleID = sale.ID
	}

	if err := s.db.Exec(`INSERT INTO dispensings (prescription_id, sale_id, product_id, lot_id, quantity, folio, at) VALUES (?, ?, ?, ?, 1, 1, '2026-06-01T10:00:00.000000000Z')`, prescriptionID, saleID, product.ID, lotID).Error; err != nil {
		t.Fatalf("valid dispensing insert: %v", err)
	}
	if err := s.db.Exec(`INSERT INTO dispensings (prescription_id, sale_id, product_id, lot_id, quantity, folio, at) VALUES (?, ?, ?, ?, 0, 2, '2026-06-01T10:00:00.000000000Z')`, prescriptionID, saleID, product.ID, lotID).Error; err == nil {
		t.Error("dispensing with zero quantity accepted, want CHECK violation")
	}
	if err := s.db.Exec(`INSERT INTO dispensings (prescription_id, sale_id, product_id, lot_id, quantity, folio, at) VALUES (999999, ?, ?, ?, 1, 3, '2026-06-01T10:00:00.000000000Z')`, saleID, product.ID, lotID).Error; err == nil {
		t.Error("dispensing with missing prescription accepted, want FK violation")
	}
	if err := s.db.Exec(`UPDATE dispensings SET quantity = 99 WHERE prescription_id = ?`, prescriptionID).Error; err == nil {
		t.Error("dispensing update accepted, want immutable trigger violation")
	}
	if err := s.db.Exec(`INSERT INTO sale_coverages (sale_id, policy_id, covered_cents, copay_cents) VALUES (?, ?, -1, 100)`, saleID, policy.ID).Error; err == nil {
		t.Error("negative covered_cents accepted, want CHECK violation")
	}
	if err := s.db.Exec(`INSERT INTO sale_coverages (sale_id, policy_id, covered_cents, copay_cents) VALUES (?, 999999, 100, 100)`, saleID).Error; err == nil {
		t.Error("coverage with missing policy accepted, want FK violation")
	}
}

func TestStage3DirectoryCRUD(t *testing.T) {
	s := openTestStore(t)
	customer := mustCustomer(t, s, "Ana Perez", farmacia.CustomerCI, "1234567")

	p, err := s.SavePrescriber(farmacia.Prescriber{Name: "Dra. Perez", LicenseNumber: "MP-1", Specialty: "General", IsActive: true})
	if err != nil || p.ID == 0 {
		t.Fatalf("SavePrescriber() = %+v, %v", p, err)
	}
	updated, err := s.SavePrescriber(farmacia.Prescriber{ID: p.ID, Name: "Dra. Maria Perez", LicenseNumber: "MP-1", Specialty: "Cardiologia", IsActive: true})
	if err != nil || updated.ID != p.ID || updated.Name != "Dra. Maria Perez" || updated.Specialty != "Cardiologia" {
		t.Fatalf("SavePrescriber(update) = %+v, %v", updated, err)
	}
	if got, err := s.Prescriber(p.ID); err != nil || got != updated {
		t.Fatalf("Prescriber() = %+v, %v; want %+v", got, err, updated)
	}
	if _, err := s.Prescriber(999999); !errors.Is(err, ErrNotFound) {
		t.Errorf("Prescriber(missing) error = %v, want ErrNotFound", err)
	}
	p2 := mustPrescriber(t, s, "Dr. Lopez", "MP-2")
	if all, err := s.Prescribers(); err != nil || len(all) != 2 || all[0].ID != p.ID || all[1].ID != p2.ID {
		t.Fatalf("Prescribers() = %+v, %v", all, err)
	}
	if _, err := s.SavePrescriber(farmacia.Prescriber{Name: "Sin matricula"}); !errors.Is(err, farmacia.ErrLicenseRequired) {
		t.Errorf("SavePrescriber(missing license) error = %v, want ErrLicenseRequired", err)
	}
	if err := s.DeletePrescriber(p2.ID); err != nil {
		t.Fatalf("DeletePrescriber() error = %v", err)
	}
	if err := s.DeletePrescriber(p2.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second DeletePrescriber() error = %v, want ErrNotFound", err)
	}

	insurer, err := s.SaveInsurer(farmacia.Insurer{Name: "Caja Nacional", Kind: farmacia.InsurerCaja, IsActive: true})
	if err != nil || insurer.ID == 0 {
		t.Fatalf("SaveInsurer() = %+v, %v", insurer, err)
	}
	updatedInsurer, err := s.SaveInsurer(farmacia.Insurer{ID: insurer.ID, Name: "Caja Nacional de Salud", Kind: farmacia.InsurerCaja, IsActive: true})
	if err != nil || updatedInsurer.ID != insurer.ID || updatedInsurer.Name != "Caja Nacional de Salud" {
		t.Fatalf("SaveInsurer(update) = %+v, %v", updatedInsurer, err)
	}
	if got, err := s.Insurer(insurer.ID); err != nil || got != updatedInsurer {
		t.Fatalf("Insurer() = %+v, %v; want %+v", got, err, updatedInsurer)
	}
	insurer2 := mustInsurer(t, s, "SUS", farmacia.InsurerSUS)
	if all, err := s.Insurers(); err != nil || len(all) != 2 {
		t.Fatalf("Insurers() = %+v, %v", all, err)
	}
	if err := s.DeleteInsurer(insurer2.ID); err != nil {
		t.Fatalf("DeleteInsurer() error = %v", err)
	}
	if err := s.DeleteInsurer(insurer2.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second DeleteInsurer() error = %v, want ErrNotFound", err)
	}

	policy, err := s.SavePatientPolicy(farmacia.PatientPolicy{
		CustomerID: customer.ID, InsurerID: insurer.ID, AffiliateNumber: "AFF-1",
		CoveragePercent: 80, ValidFrom: testDate(2026, 1, 1), ValidTo: testDate(2026, 12, 31),
	})
	if err != nil || policy.ID == 0 {
		t.Fatalf("SavePatientPolicy() = %+v, %v", policy, err)
	}
	if got, err := s.PatientPolicy(policy.ID); err != nil || got != policy {
		t.Fatalf("PatientPolicy() = %+v, %v; want %+v", got, err, policy)
	}
	if all, err := s.PatientPolicies(); err != nil || len(all) != 1 || all[0].ID != policy.ID {
		t.Fatalf("PatientPolicies() = %+v, %v", all, err)
	}
	updatedPolicy, err := s.SavePatientPolicy(farmacia.PatientPolicy{
		ID: policy.ID, CustomerID: customer.ID, InsurerID: insurer.ID, AffiliateNumber: "AFF-1",
		CoveragePercent: 70, ValidFrom: testDate(2026, 1, 1), ValidTo: testDate(2026, 12, 31),
	})
	if err != nil || updatedPolicy.ID != policy.ID || updatedPolicy.CoveragePercent != 70 {
		t.Fatalf("SavePatientPolicy(update) = %+v, %v", updatedPolicy, err)
	}
	if _, err := s.SavePatientPolicy(farmacia.PatientPolicy{
		CustomerID: customer.ID, InsurerID: insurer.ID, CoveragePercent: 120,
		ValidFrom: testDate(2026, 1, 1),
	}); !errors.Is(err, farmacia.ErrInvalidCoveragePercent) {
		t.Errorf("SavePatientPolicy(bad percent) error = %v, want ErrInvalidCoveragePercent", err)
	}
	if policy, err := s.SavePatientPolicy(farmacia.PatientPolicy{
		CustomerID: customer.ID, InsurerID: 999999, CoveragePercent: 50,
		ValidFrom: testDate(2026, 1, 1),
	}); err == nil {
		t.Errorf("SavePatientPolicy(missing insurer) = %+v, want error", policy)
	}
}

func stage3SaleSetup(t *testing.T, s *Store) (farmacia.Branch, farmacia.User, farmacia.PointOfSale, farmacia.CashSession, farmacia.Supplier) {
	t.Helper()
	branch := mustBranch(t, s, "B1", "Centro")
	user := mustUser(t, s, "Regente", farmacia.RolePharmacist)
	pos := mustPointOfSale(t, s, branch.ID, "C1", "Caja 1")
	session := mustOpenSession(t, s, pos.ID, user.ID, 0, testTime(2026, 6, 1, 8, 0))
	supplier := mustSupplier(t, s, "Drogueria")
	return branch, user, pos, session, supplier
}

func receiveStage3Product(t *testing.T, s *Store, branchID, supplierID, productID int64, quantity int) []farmacia.PurchaseReceiptItem {
	t.Helper()
	return receiveLots(t, s, branchID, supplierID, productID, "R-1", testTime(2026, 6, 1, 9, 0),
		struct {
			batch    string
			expires  time.Time
			quantity int
		}{"L1", testDate(2027, 1, 31), quantity},
	)
}

func TestSellRecetaWithoutPrescriptionRefusedAndQuantityCap(t *testing.T) {
	s := openTestStore(t)
	branch, user, pos, session, supplier := stage3SaleSetup(t, s)
	customer := mustCustomer(t, s, "Ana Perez", farmacia.CustomerCI, "1234567")
	prescriber := mustPrescriber(t, s, "Dra. Perez", "MP-1")
	product := mustStage3Product(t, s, "P-REC", "Amoxicilina", farmacia.DispenseReceta)
	items := receiveStage3Product(t, s, branch.ID, supplier.ID, product.ID, 10)
	lotID := items[0].LotID
	at := testTime(2026, 6, 1, 10, 0)

	plainSale := farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		CustomerID: customer.ID, UserID: user.ID, SoldAt: at, DocType: farmacia.DocRecibo,
		Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 1, UnitPriceCents: 2000}},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 2000}},
	}
	if _, err := s.Sell(plainSale); !errors.Is(err, farmacia.ErrPrescriptionRequired) {
		t.Fatalf("Sell(receta without prescription) error = %v, want %v", err, farmacia.ErrPrescriptionRequired)
	}
	if got := countRows(t, s, "sales"); got != 0 {
		t.Errorf("sales = %d, want 0", got)
	}
	if got := countRows(t, s, "dispensings"); got != 0 {
		t.Errorf("dispensings = %d, want 0", got)
	}
	if lot, _ := s.Lot(lotID); lot.QuantityOnHand != 10 {
		t.Errorf("lot quantity = %d, want 10", lot.QuantityOnHand)
	}
	if got := countRows(t, s, "stock_movements"); got != 1 {
		t.Errorf("stock_movements = %d, want only the receipt", got)
	}

	prescription := mustPrescription(t, s, farmacia.Prescription{
		CustomerID: customer.ID, PrescriberID: prescriber.ID, Kind: farmacia.PrescriptionMedica,
		IssuedOn: testDate(2026, 5, 20), ValidUntil: testDate(2026, 6, 20),
		RecetarioNumber: "REC-1", Folio: "F-1",
		Items: []farmacia.PrescriptionItem{{
			ProductID: product.ID, PrescribedName: product.Name, QuantityPrescribed: 3,
			Instructions: "cada 8 horas",
		}},
	})
	if len(prescription.Items) != 1 || prescription.Items[0].ID == 0 || prescription.Retained {
		t.Fatalf("CreatePrescription() = %+v", prescription)
	}
	if got, err := s.Prescription(prescription.ID); err != nil || len(got.Items) != 1 || got.Items[0].ID != prescription.Items[0].ID {
		t.Fatalf("Prescription() = %+v, %v", got, err)
	}
	if all, err := s.Prescriptions(); err != nil || len(all) != 1 || len(all[0].Items) != 1 {
		t.Fatalf("Prescriptions() = %+v, %v", all, err)
	}

	first := plainSale
	first.PrescriptionID = prescription.ID
	first.Lines = []farmacia.SaleLine{{ProductID: product.ID, Quantity: 2, UnitPriceCents: 2000}}
	first.Payments = []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 4000}}
	sold, err := s.SellWithPrescription(first)
	if err != nil {
		t.Fatalf("SellWithPrescription() error = %v", err)
	}
	if sold.ID == 0 || sold.PrescriptionID != prescription.ID {
		t.Errorf("sold sale = %+v", sold)
	}
	dispensings, err := s.DispensingsByPrescription(prescription.ID)
	if err != nil || len(dispensings) != 1 {
		t.Fatalf("DispensingsByPrescription() = %+v, %v", dispensings, err)
	}
	d := dispensings[0]
	if d.SaleID != sold.ID || d.ProductID != product.ID || d.LotID != lotID || d.Quantity != 2 ||
		d.Folio != 1 || d.DispensedBy != user.ID || !d.At.Equal(at) {
		t.Errorf("dispensing = %+v", d)
	}
	loaded, err := s.Prescription(prescription.ID)
	if err != nil || loaded.Items[0].QuantityDispensed != 2 || loaded.Retained {
		t.Errorf("prescription after receta sale = %+v, %v", loaded, err)
	}
	if lot, _ := s.Lot(lotID); lot.QuantityOnHand != 8 {
		t.Errorf("lot after sale = %d, want 8", lot.QuantityOnHand)
	}

	over := first
	over.Lines = []farmacia.SaleLine{{ProductID: product.ID, Quantity: 2, UnitPriceCents: 2000}}
	over.Payments = []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 4000}}
	if _, err := s.SellWithPrescription(over); !errors.Is(err, farmacia.ErrDispenseExceedsPrescribed) {
		t.Fatalf("SellWithPrescription(over cap) error = %v, want %v", err, farmacia.ErrDispenseExceedsPrescribed)
	}
	if got := countRows(t, s, "sales"); got != 1 {
		t.Errorf("sales after rollback = %d, want 1", got)
	}
	if got := countRows(t, s, "dispensings"); got != 1 {
		t.Errorf("dispensings after rollback = %d, want 1", got)
	}
	if lot, _ := s.Lot(lotID); lot.QuantityOnHand != 8 {
		t.Errorf("lot after rollback = %d, want 8", lot.QuantityOnHand)
	}
	if loaded, _ := s.Prescription(prescription.ID); loaded.Items[0].QuantityDispensed != 2 {
		t.Errorf("quantity_dispensed after rollback = %d, want 2", loaded.Items[0].QuantityDispensed)
	}
}

func TestSellArchivadaRefusesMedicaAndRetainsOnSuccess(t *testing.T) {
	s := openTestStore(t)
	branch, user, pos, session, supplier := stage3SaleSetup(t, s)
	customer := mustCustomer(t, s, "Ana Perez", farmacia.CustomerCI, "1234567")
	prescriber := mustPrescriber(t, s, "Dr. Lopez", "MP-2")
	product := mustStage3Product(t, s, "P-ARCH", "Diazepam", farmacia.DispenseArchivada)
	items := receiveStage3Product(t, s, branch.ID, supplier.ID, product.ID, 10)
	lotID := items[0].LotID
	at := testTime(2026, 6, 1, 10, 0)

	medica := mustPrescription(t, s, farmacia.Prescription{
		CustomerID: customer.ID, PrescriberID: prescriber.ID, Kind: farmacia.PrescriptionMedica,
		IssuedOn: testDate(2026, 5, 20), ValidUntil: testDate(2026, 6, 20),
		Items: []farmacia.PrescriptionItem{{ProductID: product.ID, PrescribedName: product.Name, QuantityPrescribed: 5}},
	})
	sale := farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		CustomerID: customer.ID, UserID: user.ID, SoldAt: at, DocType: farmacia.DocRecibo,
		PrescriptionID: medica.ID,
		Lines:          []farmacia.SaleLine{{ProductID: product.ID, Quantity: 1, UnitPriceCents: 3000}},
		Payments:       []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 3000}},
	}
	if _, err := s.SellWithPrescription(sale); !errors.Is(err, farmacia.ErrPrescriptionKindMismatch) {
		t.Fatalf("archivada with medica error = %v, want %v", err, farmacia.ErrPrescriptionKindMismatch)
	}
	if got := countRows(t, s, "sales"); got != 0 {
		t.Errorf("sales = %d, want 0", got)
	}
	if got := countRows(t, s, "dispensings"); got != 0 {
		t.Errorf("dispensings = %d, want 0", got)
	}
	if lot, _ := s.Lot(lotID); lot.QuantityOnHand != 10 {
		t.Errorf("lot = %d, want 10", lot.QuantityOnHand)
	}

	archivada := mustPrescription(t, s, farmacia.Prescription{
		CustomerID: customer.ID, PrescriberID: prescriber.ID, Kind: farmacia.PrescriptionArchivada,
		IssuedOn: testDate(2026, 5, 20), ValidUntil: testDate(2026, 6, 20),
		RecetarioNumber: "REC-ARCH", Folio: "F-ARCH",
		PatientDoc: customer.DocNumber, PatientAddress: customer.Address, PatientPhone: customer.Phone,
		Items: []farmacia.PrescriptionItem{{ProductID: product.ID, PrescribedName: product.Name, QuantityPrescribed: 3}},
	})
	sale.PrescriptionID = archivada.ID
	sale.Lines = []farmacia.SaleLine{{ProductID: product.ID, Quantity: 2, UnitPriceCents: 3000}}
	sale.Payments = []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 6000}}
	first, err := s.SellWithPrescription(sale)
	if err != nil {
		t.Fatalf("SellWithPrescription(archivada) error = %v", err)
	}
	loaded, err := s.Prescription(archivada.ID)
	if err != nil {
		t.Fatalf("Prescription() error = %v", err)
	}
	if !loaded.Retained {
		t.Errorf("archivada prescription Retained = false after sale, want true")
	}
	if loaded.Items[0].QuantityDispensed != 2 {
		t.Errorf("quantity_dispensed = %d, want 2", loaded.Items[0].QuantityDispensed)
	}
	dispensings, err := s.DispensingsByKind(farmacia.PrescriptionArchivada)
	if err != nil || len(dispensings) != 1 || dispensings[0].SaleID != first.ID || dispensings[0].Folio != 1 {
		t.Fatalf("DispensingsByKind(archivada) = %+v, %v", dispensings, err)
	}
	second := sale
	second.Lines = []farmacia.SaleLine{{ProductID: product.ID, Quantity: 1, UnitPriceCents: 3000}}
	second.Payments = []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 3000}}
	if _, err := s.SellWithPrescription(second); err != nil {
		t.Fatalf("second SellWithPrescription(archivada) error = %v", err)
	}
	dispensings, err = s.DispensingsByDateAndKind(testDate(2026, 6, 1), testDate(2026, 6, 1), farmacia.PrescriptionArchivada)
	if err != nil || len(dispensings) != 2 || dispensings[0].Folio != 1 || dispensings[1].Folio != 2 {
		t.Fatalf("DispensingsByDateAndKind() = %+v, %v", dispensings, err)
	}
	if byDate, err := s.DispensingsByDate(testDate(2026, 6, 1), testDate(2026, 6, 1)); err != nil || len(byDate) != 2 {
		t.Fatalf("DispensingsByDate() = %+v, %v", byDate, err)
	}
	if bySale, err := s.DispensingsBySale(first.ID); err != nil || len(bySale) != 1 || bySale[0].Folio != 1 {
		t.Fatalf("DispensingsBySale() = %+v, %v", bySale, err)
	}
	if all, err := s.Dispensings(); err != nil || len(all) != 2 {
		t.Fatalf("Dispensings() = %+v, %v", all, err)
	}

	// Valorada follows the same rule: needs valorada and is retained.
	productV := mustStage3Product(t, s, "P-VAL", "Morfina", farmacia.DispenseValorada)
	receiveStage3Product(t, s, branch.ID, supplier.ID, productV.ID, 5)
	valorada := mustPrescription(t, s, farmacia.Prescription{
		CustomerID: customer.ID, PrescriberID: prescriber.ID, Kind: farmacia.PrescriptionValorada,
		IssuedOn: testDate(2026, 5, 20), ValidUntil: testDate(2026, 6, 20),
		PatientDoc: customer.DocNumber, PatientAddress: "Calle 1", PatientPhone: "777",
		Items: []farmacia.PrescriptionItem{{ProductID: productV.ID, PrescribedName: productV.Name, QuantityPrescribed: 1}},
	})
	valSale := farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		CustomerID: customer.ID, UserID: user.ID, SoldAt: at, DocType: farmacia.DocRecibo,
		PrescriptionID: valorada.ID,
		Lines:          []farmacia.SaleLine{{ProductID: productV.ID, Quantity: 1, UnitPriceCents: 5000}},
		Payments:       []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 5000}},
	}
	if _, err := s.SellWithPrescription(valSale); err != nil {
		t.Fatalf("SellWithPrescription(valorada) error = %v", err)
	}
	if loaded, _ := s.Prescription(valorada.ID); !loaded.Retained {
		t.Errorf("valorada prescription Retained = false after sale, want true")
	}
}

func TestSellCoverageSplitsTotalIntoCoveragePaymentAndCopay(t *testing.T) {
	s := openTestStore(t)
	branch, user, pos, session, supplier := stage3SaleSetup(t, s)
	customer := mustCustomer(t, s, "Ana Perez", farmacia.CustomerCI, "1234567")
	product := mustStage3Product(t, s, "P-OTC", "Paracetamol", farmacia.DispenseOTC)
	items := receiveStage3Product(t, s, branch.ID, supplier.ID, product.ID, 10)
	lotID := items[0].LotID
	insurer := mustInsurer(t, s, "Caja Nacional", farmacia.InsurerCaja)
	policy := mustPolicy(t, s, customer.ID, insurer.ID, 80, testDate(2026, 1, 1), testDate(2026, 12, 31))
	at := testTime(2026, 6, 1, 10, 0)

	sale := farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		CustomerID: customer.ID, UserID: user.ID, SoldAt: at, DocType: farmacia.DocRecibo,
		Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 2, UnitPriceCents: 5000}},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 2000}},
		Coverage: &farmacia.SaleCoverage{PolicyID: policy.ID, AuthorizationNumber: "AUT-1"},
	}
	sold, err := s.Sell(sale)
	if err != nil {
		t.Fatalf("Sell(with coverage) error = %v", err)
	}
	if sold.TotalCents != 10000 || sold.Coverage == nil {
		t.Fatalf("sold sale = %+v", sold)
	}
	if sold.Coverage.PolicyID != policy.ID || sold.Coverage.CoveredCents != 8000 ||
		sold.Coverage.CopayCents != 2000 || sold.Coverage.AuthorizationNumber != "AUT-1" ||
		sold.Coverage.SaleID != sold.ID || sold.Coverage.ID == 0 {
		t.Errorf("sold coverage = %+v", sold.Coverage)
	}
	if len(sold.Payments) != 2 {
		t.Fatalf("payments = %+v, want cash copay and coverage payment", sold.Payments)
	}
	var coveragePaid, cashPaid int64
	for _, p := range sold.Payments {
		switch p.Method {
		case farmacia.PaymentCoverage:
			coveragePaid += p.AmountCents
			if p.Reference != "AUT-1" {
				t.Errorf("coverage payment reference = %q, want AUT-1", p.Reference)
			}
		case farmacia.PaymentCash:
			cashPaid += p.AmountCents
		default:
			t.Errorf("unexpected payment method %q", p.Method)
		}
	}
	if coveragePaid != 8000 || cashPaid != 2000 {
		t.Errorf("payments coverage=%d cash=%d, want 8000 and 2000", coveragePaid, cashPaid)
	}
	coverages, err := s.SaleCoveragesBySale(sold.ID)
	if err != nil || len(coverages) != 1 || coverages[0].CoveredCents != 8000 || coverages[0].CopayCents != 2000 {
		t.Fatalf("SaleCoveragesBySale() = %+v, %v", coverages, err)
	}
	if all, err := s.SaleCoverages(); err != nil || len(all) != 1 {
		t.Fatalf("SaleCoverages() = %+v, %v", all, err)
	}
	if single, err := s.SaleCoverage(sold.ID); err != nil || single.PolicyID != policy.ID {
		t.Fatalf("SaleCoverage() = %+v, %v", single, err)
	}
	loaded, err := s.Sale(sold.ID)
	if err != nil || loaded.Coverage == nil || loaded.Coverage.CoveredCents != 8000 {
		t.Fatalf("loaded Sale() = %+v, %v", loaded, err)
	}
	if lot, _ := s.Lot(lotID); lot.QuantityOnHand != 8 {
		t.Errorf("lot = %d, want 8", lot.QuantityOnHand)
	}

	// Payments over the total with coverage are refused and rolled back.
	over := sale
	over.Payments = []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 2500}}
	beforeSales := countRows(t, s, "sales")
	beforeCoverages := countRows(t, s, "sale_coverages")
	beforePayments := countRows(t, s, "payments")
	if _, err := s.Sell(over); !errors.Is(err, farmacia.ErrPaymentsMismatch) {
		t.Fatalf("Sell(coverage over total) error = %v, want %v", err, farmacia.ErrPaymentsMismatch)
	}
	if got := countRows(t, s, "sales"); got != beforeSales {
		t.Errorf("sales after rollback = %d, want %d", got, beforeSales)
	}
	if got := countRows(t, s, "sale_coverages"); got != beforeCoverages {
		t.Errorf("sale_coverages after rollback = %d, want %d", got, beforeCoverages)
	}
	if got := countRows(t, s, "payments"); got != beforePayments {
		t.Errorf("payments after rollback = %d, want %d", got, beforePayments)
	}
	if lot, _ := s.Lot(lotID); lot.QuantityOnHand != 8 {
		t.Errorf("lot after rejected coverage sale = %d, want 8", lot.QuantityOnHand)
	}

	// An expired policy refuses the sale before anything is written.
	expired := mustPolicy(t, s, customer.ID, insurer.ID, 50, testDate(2026, 1, 1), testDate(2026, 5, 31))
	badPolicySale := sale
	badPolicySale.Coverage = &farmacia.SaleCoverage{PolicyID: expired.ID, AuthorizationNumber: "AUT-2"}
	if _, err := s.Sell(badPolicySale); !errors.Is(err, farmacia.ErrPolicyNotValid) {
		t.Fatalf("Sell(expired policy) error = %v, want %v", err, farmacia.ErrPolicyNotValid)
	}
	if got := countRows(t, s, "sales"); got != beforeSales {
		t.Errorf("sales after expired policy = %d, want %d", got, beforeSales)
	}
}

func TestSellWithPrescriptionRollsBackAllOnLaterFailure(t *testing.T) {
	s := openTestStore(t)
	branch, user, pos, session, supplier := stage3SaleSetup(t, s)
	customer := mustCustomer(t, s, "Ana Perez", farmacia.CustomerCI, "1234567")
	prescriber := mustPrescriber(t, s, "Dra. Perez", "MP-3")
	archived := mustStage3Product(t, s, "P-ARCH", "Diazepam", farmacia.DispenseArchivada)
	other := mustStage3Product(t, s, "P-OTC", "Paracetamol", farmacia.DispenseOTC)
	items := receiveStage3Product(t, s, branch.ID, supplier.ID, archived.ID, 5)
	lotID := items[0].LotID
	at := testTime(2026, 6, 1, 10, 0)
	prescription := mustPrescription(t, s, farmacia.Prescription{
		CustomerID: customer.ID, PrescriberID: prescriber.ID, Kind: farmacia.PrescriptionArchivada,
		IssuedOn: testDate(2026, 5, 20), ValidUntil: testDate(2026, 6, 20),
		PatientDoc: customer.DocNumber, PatientAddress: "Calle 1", PatientPhone: "777",
		Items: []farmacia.PrescriptionItem{{ProductID: archived.ID, PrescribedName: archived.Name, QuantityPrescribed: 4}},
	})
	// The second line is an OTC product with no lot, so allocation fails.
	sale := farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		CustomerID: customer.ID, UserID: user.ID, SoldAt: at, DocType: farmacia.DocRecibo,
		PrescriptionID: prescription.ID,
		Lines: []farmacia.SaleLine{
			{ProductID: archived.ID, Quantity: 2, UnitPriceCents: 1000},
			{ProductID: other.ID, Quantity: 1, UnitPriceCents: 500},
		},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 2500}},
	}
	beforeMovements := countRows(t, s, "stock_movements")
	if _, err := s.SellWithPrescription(sale); !errors.Is(err, farmacia.ErrInsufficientStock) {
		t.Fatalf("SellWithPrescription(missing stock) error = %v, want %v", err, farmacia.ErrInsufficientStock)
	}
	for _, table := range []string{"sales", "sale_lines", "payments", "dispensings", "sale_coverages"} {
		if got := countRows(t, s, table); got != 0 {
			t.Errorf("%s = %d after rollback, want 0", table, got)
		}
	}
	if got := countRows(t, s, "stock_movements"); got != beforeMovements {
		t.Errorf("stock_movements = %d after rollback, want %d", got, beforeMovements)
	}
	if lot, _ := s.Lot(lotID); lot.QuantityOnHand != 5 {
		t.Errorf("lot = %d after rollback, want 5", lot.QuantityOnHand)
	}
	loaded, err := s.Prescription(prescription.ID)
	if err != nil || loaded.Retained || loaded.Items[0].QuantityDispensed != 0 {
		t.Errorf("prescription after rollback = %+v, %v", loaded, err)
	}
}

func TestCoverageRequiresSaleCustomerOwningPolicy(t *testing.T) {
	s := openTestStore(t)
	branch, user, pos, session, supplier := stage3SaleSetup(t, s)
	customer := mustCustomer(t, s, "Ana Perez", farmacia.CustomerCI, "1234567")
	other := mustCustomer(t, s, "Luis Gomez", farmacia.CustomerCI, "7654321")
	product := mustStage3Product(t, s, "P-COV", "Paracetamol", farmacia.DispenseOTC)
	receiveStage3Product(t, s, branch.ID, supplier.ID, product.ID, 10)
	insurer := mustInsurer(t, s, "Caja", farmacia.InsurerCaja)
	policy := mustPolicy(t, s, customer.ID, insurer.ID, 50, testDate(2026, 1, 1), testDate(2026, 12, 31))

	before := countRows(t, s, "sales")
	anonymous := farmacia.Sale{
		BranchID: branch.ID, PointOfSaleID: pos.ID, CashSessionID: session.ID,
		UserID: user.ID, SoldAt: testTime(2026, 6, 1, 10, 0), DocType: farmacia.DocRecibo,
		Lines:    []farmacia.SaleLine{{ProductID: product.ID, Quantity: 1, UnitPriceCents: 1000}},
		Payments: []farmacia.Payment{{Method: farmacia.PaymentCash, AmountCents: 500}},
		Coverage: &farmacia.SaleCoverage{PolicyID: policy.ID},
	}
	if _, err := s.Sell(anonymous); !errors.Is(err, ErrPolicyCustomerMismatch) {
		t.Fatalf("anonymous coverage sale error = %v, want %v", err, ErrPolicyCustomerMismatch)
	}
	wrongCustomer := anonymous
	wrongCustomer.CustomerID = other.ID
	if _, err := s.Sell(wrongCustomer); !errors.Is(err, ErrPolicyCustomerMismatch) {
		t.Fatalf("other-customer coverage sale error = %v, want %v", err, ErrPolicyCustomerMismatch)
	}
	if got := countRows(t, s, "sales"); got != before {
		t.Errorf("sales = %d after rejected coverage sales, want %d", got, before)
	}
}
