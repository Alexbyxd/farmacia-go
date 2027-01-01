-- Stage 1: organisation, catalogue, stock ledger and purchasing.

CREATE TABLE branches (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    address TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1))
);

CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin', 'pharmacist', 'cashier')),
    license_number TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1))
);

CREATE TABLE audit_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    at TEXT NOT NULL,
    user_id INTEGER REFERENCES users(id),
    entity TEXT NOT NULL,
    entity_id TEXT NOT NULL,
    action TEXT NOT NULL,
    reason TEXT NOT NULL DEFAULT ''
);

CREATE TABLE laboratories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,
    barcode TEXT NOT NULL DEFAULT '',
    name TEXT NOT NULL,
    generic_name TEXT NOT NULL DEFAULT '',
    laboratory_id INTEGER REFERENCES laboratories(id),
    form TEXT NOT NULL DEFAULT '',
    strength TEXT NOT NULL DEFAULT '',
    pack_size INTEGER NOT NULL CHECK (pack_size >= 1),
    unit TEXT NOT NULL DEFAULT 'unit',
    dispense_category TEXT NOT NULL CHECK (dispense_category IN ('otc', 'receta', 'archivada', 'valorada', 'restringido')),
    registro_sanitario TEXT NOT NULL DEFAULT '',
    min_stock INTEGER NOT NULL DEFAULT 0 CHECK (min_stock >= 0),
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1))
);
CREATE INDEX idx_products_barcode ON products(barcode);
CREATE INDEX idx_products_laboratory_id ON products(laboratory_id);

CREATE TABLE product_prices (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    product_id INTEGER NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    price_cents INTEGER NOT NULL CHECK (price_cents >= 0),
    valid_from TEXT NOT NULL,
    UNIQUE (product_id, valid_from)
);
CREATE INDEX idx_product_prices_product_valid ON product_prices(product_id, valid_from);

CREATE TABLE suppliers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    tax_id TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1))
);

CREATE TABLE lots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    product_id INTEGER NOT NULL REFERENCES products(id),
    branch_id INTEGER NOT NULL REFERENCES branches(id),
    batch_number TEXT NOT NULL,
    expires_on TEXT NOT NULL,
    manufactured_on TEXT NOT NULL DEFAULT '',
    supplier_id INTEGER REFERENCES suppliers(id),
    received_cost_cents INTEGER NOT NULL DEFAULT 0 CHECK (received_cost_cents >= 0),
    initial_quantity INTEGER NOT NULL DEFAULT 0 CHECK (initial_quantity >= 0),
    quantity_on_hand INTEGER NOT NULL DEFAULT 0 CHECK (quantity_on_hand >= 0),
    location TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'quarantine', 'expired', 'written_off')),
    note TEXT NOT NULL DEFAULT '',
    UNIQUE (product_id, branch_id, batch_number, expires_on)
);
CREATE INDEX idx_lots_product_expires ON lots(product_id, expires_on);
CREATE INDEX idx_lots_branch ON lots(branch_id);

CREATE TABLE stock_movements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    lot_id INTEGER NOT NULL REFERENCES lots(id),
    branch_id INTEGER NOT NULL REFERENCES branches(id),
    kind TEXT NOT NULL CHECK (kind IN ('receipt', 'sale', 'sale_return', 'supplier_return', 'adjustment_in', 'adjustment_out', 'transfer_in', 'transfer_out', 'expiry_writeoff', 'damage')),
    quantity INTEGER NOT NULL CHECK (quantity <> 0),
    reason TEXT NOT NULL DEFAULT '',
    ref_type TEXT NOT NULL DEFAULT '',
    ref_id TEXT NOT NULL DEFAULT '',
    user_id INTEGER REFERENCES users(id),
    at TEXT NOT NULL
);
CREATE INDEX idx_stock_movements_lot_at ON stock_movements(lot_id, at);
CREATE INDEX idx_stock_movements_branch_at ON stock_movements(branch_id, at);

CREATE TABLE stock_transfers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    from_branch_id INTEGER NOT NULL REFERENCES branches(id),
    to_branch_id INTEGER NOT NULL REFERENCES branches(id),
    at TEXT NOT NULL,
    user_id INTEGER REFERENCES users(id),
    note TEXT NOT NULL DEFAULT '',
    CHECK (from_branch_id <> to_branch_id)
);

CREATE TABLE stock_transfer_lines (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    transfer_id INTEGER NOT NULL REFERENCES stock_transfers(id) ON DELETE CASCADE,
    lot_id INTEGER NOT NULL REFERENCES lots(id),
    quantity INTEGER NOT NULL CHECK (quantity > 0)
);
CREATE INDEX idx_stock_transfer_lines_transfer ON stock_transfer_lines(transfer_id);

CREATE TABLE purchase_orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    supplier_id INTEGER NOT NULL REFERENCES suppliers(id),
    branch_id INTEGER NOT NULL REFERENCES branches(id),
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'sent', 'partial', 'received', 'cancelled')),
    ordered_at TEXT NOT NULL,
    expected_at TEXT NOT NULL DEFAULT '',
    user_id INTEGER REFERENCES users(id),
    notes TEXT NOT NULL DEFAULT ''
);

CREATE TABLE purchase_order_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    purchase_order_id INTEGER NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id),
    quantity_ordered INTEGER NOT NULL CHECK (quantity_ordered > 0),
    quantity_received INTEGER NOT NULL DEFAULT 0 CHECK (quantity_received >= 0 AND quantity_received <= quantity_ordered),
    unit_cost_cents INTEGER NOT NULL CHECK (unit_cost_cents >= 0)
);
CREATE INDEX idx_purchase_order_items_order ON purchase_order_items(purchase_order_id);

CREATE TABLE purchase_receipts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    purchase_order_id INTEGER REFERENCES purchase_orders(id),
    supplier_id INTEGER NOT NULL REFERENCES suppliers(id),
    branch_id INTEGER NOT NULL REFERENCES branches(id),
    number TEXT NOT NULL,
    received_at TEXT NOT NULL,
    total_cents INTEGER NOT NULL DEFAULT 0 CHECK (total_cents >= 0),
    user_id INTEGER REFERENCES users(id),
    note TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_purchase_receipts_supplier ON purchase_receipts(supplier_id, received_at);

CREATE TABLE purchase_receipt_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    receipt_id INTEGER NOT NULL REFERENCES purchase_receipts(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id),
    lot_id INTEGER NOT NULL REFERENCES lots(id),
    batch_number TEXT NOT NULL,
    expires_on TEXT NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_cost_cents INTEGER NOT NULL CHECK (unit_cost_cents >= 0),
    subtotal_cents INTEGER NOT NULL CHECK (subtotal_cents >= 0)
);
CREATE INDEX idx_purchase_receipt_items_receipt ON purchase_receipt_items(receipt_id);
