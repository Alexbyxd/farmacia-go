-- Stage 3: prescribers, prescriptions, controlled-drug dispensings and coverage.

CREATE TABLE prescribers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    license_number TEXT NOT NULL UNIQUE,
    specialty TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1))
);

CREATE TABLE prescriptions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_id INTEGER REFERENCES customers(id),
    prescriber_id INTEGER NOT NULL REFERENCES prescribers(id),
    kind TEXT NOT NULL CHECK (kind IN ('medica', 'archivada', 'valorada')),
    issued_on TEXT NOT NULL,
    valid_until TEXT NOT NULL,
    retenida INTEGER NOT NULL DEFAULT 0 CHECK (retenida IN (0, 1)),
    recetario_number TEXT NOT NULL DEFAULT '',
    folio TEXT NOT NULL DEFAULT '',
    patient_doc TEXT NOT NULL DEFAULT '',
    patient_address TEXT NOT NULL DEFAULT '',
    patient_phone TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    CHECK (valid_until >= issued_on),
    CHECK (kind NOT IN ('archivada', 'valorada') OR patient_doc <> '')
);
CREATE INDEX idx_prescriptions_customer ON prescriptions(customer_id);
CREATE INDEX idx_prescriptions_prescriber ON prescriptions(prescriber_id);
CREATE INDEX idx_prescriptions_kind_issued ON prescriptions(kind, issued_on);

CREATE TABLE prescription_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    prescription_id INTEGER NOT NULL REFERENCES prescriptions(id) ON DELETE CASCADE,
    product_id INTEGER REFERENCES products(id),
    prescribed_name TEXT NOT NULL DEFAULT '',
    quantity_prescribed INTEGER NOT NULL CHECK (quantity_prescribed > 0),
    quantity_dispensed INTEGER NOT NULL DEFAULT 0 CHECK (quantity_dispensed >= 0),
    instructions TEXT NOT NULL DEFAULT '',
    CHECK (quantity_dispensed <= quantity_prescribed),
    CHECK (product_id IS NOT NULL OR prescribed_name <> '')
);
CREATE INDEX idx_prescription_items_prescription ON prescription_items(prescription_id);
CREATE INDEX idx_prescription_items_product ON prescription_items(product_id);

-- Immutable controlled-drugs book (D.S. 25235 arts. 85-86).
CREATE TABLE dispensings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    prescription_id INTEGER NOT NULL REFERENCES prescriptions(id),
    sale_id INTEGER NOT NULL REFERENCES sales(id),
    product_id INTEGER NOT NULL REFERENCES products(id),
    lot_id INTEGER NOT NULL REFERENCES lots(id),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    folio INTEGER NOT NULL CHECK (folio > 0),
    dispensed_by INTEGER REFERENCES users(id),
    at TEXT NOT NULL
);
CREATE INDEX idx_dispensings_prescription ON dispensings(prescription_id);
CREATE INDEX idx_dispensings_sale ON dispensings(sale_id);
CREATE INDEX idx_dispensings_product ON dispensings(product_id);
CREATE INDEX idx_dispensings_lot ON dispensings(lot_id);
CREATE INDEX idx_dispensings_at ON dispensings(at);

CREATE TRIGGER trg_dispensings_no_update
BEFORE UPDATE ON dispensings
BEGIN
    SELECT RAISE(ABORT, 'dispensings are immutable');
END;

CREATE TRIGGER trg_dispensings_no_delete
BEFORE DELETE ON dispensings
BEGIN
    SELECT RAISE(ABORT, 'dispensings are immutable');
END;

CREATE TABLE insurers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('seguro', 'caja', 'sus')),
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1))
);
CREATE INDEX idx_insurers_name ON insurers(name);

CREATE TABLE patient_policies (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_id INTEGER NOT NULL REFERENCES customers(id),
    insurer_id INTEGER NOT NULL REFERENCES insurers(id),
    affiliate_number TEXT NOT NULL DEFAULT '',
    coverage_percent INTEGER NOT NULL CHECK (coverage_percent BETWEEN 0 AND 100),
    valid_from TEXT NOT NULL,
    valid_to TEXT NOT NULL DEFAULT '',
    CHECK (valid_to = '' OR valid_to >= valid_from)
);
CREATE INDEX idx_patient_policies_customer ON patient_policies(customer_id);
CREATE INDEX idx_patient_policies_insurer ON patient_policies(insurer_id);

CREATE TABLE sale_coverages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sale_id INTEGER NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
    policy_id INTEGER NOT NULL REFERENCES patient_policies(id),
    covered_cents INTEGER NOT NULL CHECK (covered_cents >= 0),
    copay_cents INTEGER NOT NULL CHECK (copay_cents >= 0),
    authorization_number TEXT NOT NULL DEFAULT '',
    UNIQUE (sale_id, policy_id)
);
CREATE INDEX idx_sale_coverages_sale ON sale_coverages(sale_id);
CREATE INDEX idx_sale_coverages_policy ON sale_coverages(policy_id);
