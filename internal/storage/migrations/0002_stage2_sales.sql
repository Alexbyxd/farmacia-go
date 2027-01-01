-- Stage 2: sales, cash sessions, internal receipt and customers.

CREATE TABLE points_of_sale (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    branch_id INTEGER NOT NULL REFERENCES branches(id),
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
    UNIQUE (branch_id, code)
);
CREATE INDEX idx_points_of_sale_branch ON points_of_sale(branch_id);

CREATE TABLE cash_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    point_of_sale_id INTEGER NOT NULL REFERENCES points_of_sale(id),
    opened_by INTEGER REFERENCES users(id),
    opened_at TEXT NOT NULL,
    opening_cents INTEGER NOT NULL CHECK (opening_cents >= 0),
    closed_by INTEGER REFERENCES users(id),
    closed_at TEXT NOT NULL DEFAULT '',
    closing_cents INTEGER NOT NULL DEFAULT 0 CHECK (closing_cents >= 0),
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed'))
);
CREATE INDEX idx_cash_sessions_point_of_sale_status ON cash_sessions(point_of_sale_id, status);

CREATE TABLE cash_movements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id INTEGER NOT NULL REFERENCES cash_sessions(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('in', 'out')),
    amount_cents INTEGER NOT NULL CHECK (amount_cents > 0),
    reason TEXT NOT NULL DEFAULT '',
    user_id INTEGER REFERENCES users(id),
    at TEXT NOT NULL
);
CREATE INDEX idx_cash_movements_session_at ON cash_movements(session_id, at);

CREATE TABLE customers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    doc_type TEXT NOT NULL CHECK (doc_type IN ('ci', 'ce', 'nit', 'passport')),
    doc_number TEXT NOT NULL,
    birth_date TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    UNIQUE (doc_type, doc_number)
);
CREATE INDEX idx_customers_doc_type_number ON customers(doc_type, doc_number);

CREATE TABLE sales (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    branch_id INTEGER NOT NULL REFERENCES branches(id),
    point_of_sale_id INTEGER NOT NULL REFERENCES points_of_sale(id),
    cash_session_id INTEGER NOT NULL REFERENCES cash_sessions(id),
    number INTEGER NOT NULL CHECK (number > 0),
    customer_id INTEGER REFERENCES customers(id),
    user_id INTEGER REFERENCES users(id),
    sold_at TEXT NOT NULL,
    subtotal_cents INTEGER NOT NULL CHECK (subtotal_cents >= 0),
    discount_cents INTEGER NOT NULL DEFAULT 0 CHECK (discount_cents >= 0),
    total_cents INTEGER NOT NULL CHECK (total_cents >= 0),
    status TEXT NOT NULL DEFAULT 'completed' CHECK (status IN ('completed', 'voided')),
    doc_type TEXT NOT NULL CHECK (doc_type IN ('recibo', 'nota')),
    doc_number TEXT NOT NULL,
    customer_doc_type TEXT NOT NULL DEFAULT '',
    customer_doc_number TEXT NOT NULL DEFAULT '',
    customer_name TEXT NOT NULL DEFAULT '',
    UNIQUE (branch_id, number)
);
CREATE INDEX idx_sales_branch_sold_at ON sales(branch_id, sold_at);
CREATE INDEX idx_sales_cash_session ON sales(cash_session_id);
CREATE INDEX idx_sales_customer ON sales(customer_id);

CREATE TABLE sale_lines (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sale_id INTEGER NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
    product_id INTEGER NOT NULL REFERENCES products(id),
    lot_id INTEGER NOT NULL REFERENCES lots(id),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price_cents INTEGER NOT NULL CHECK (unit_price_cents >= 0),
    discount_cents INTEGER NOT NULL DEFAULT 0 CHECK (discount_cents >= 0),
    subtotal_cents INTEGER NOT NULL CHECK (subtotal_cents >= 0)
);
CREATE INDEX idx_sale_lines_sale ON sale_lines(sale_id);
CREATE INDEX idx_sale_lines_product ON sale_lines(product_id);
CREATE INDEX idx_sale_lines_lot ON sale_lines(lot_id);

CREATE TABLE payments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sale_id INTEGER NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
    method TEXT NOT NULL CHECK (method IN ('cash', 'card', 'qr', 'transfer', 'coverage')),
    amount_cents INTEGER NOT NULL CHECK (amount_cents > 0),
    reference TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_payments_sale ON payments(sale_id);

CREATE TABLE sale_returns (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sale_id INTEGER NOT NULL REFERENCES sales(id),
    branch_id INTEGER NOT NULL REFERENCES branches(id),
    user_id INTEGER REFERENCES users(id),
    returned_at TEXT NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    restock INTEGER NOT NULL DEFAULT 1 CHECK (restock IN (0, 1)),
    writeoff_kind TEXT NOT NULL DEFAULT 'damage' CHECK (writeoff_kind IN ('expiry_writeoff', 'damage')),
    total_cents INTEGER NOT NULL DEFAULT 0 CHECK (total_cents >= 0)
);
CREATE INDEX idx_sale_returns_sale ON sale_returns(sale_id);

CREATE TABLE sale_return_lines (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    return_id INTEGER NOT NULL REFERENCES sale_returns(id) ON DELETE CASCADE,
    sale_line_id INTEGER NOT NULL REFERENCES sale_lines(id),
    product_id INTEGER NOT NULL REFERENCES products(id),
    lot_id INTEGER NOT NULL REFERENCES lots(id),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price_cents INTEGER NOT NULL CHECK (unit_price_cents >= 0),
    subtotal_cents INTEGER NOT NULL CHECK (subtotal_cents >= 0)
);
CREATE INDEX idx_sale_return_lines_return ON sale_return_lines(return_id);
CREATE INDEX idx_sale_return_lines_sale_line ON sale_return_lines(sale_line_id);
