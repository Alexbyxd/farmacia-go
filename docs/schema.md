# Pharmacy schema

`farmacia-go` persists the pharmacy in SQLite through GORM. The schema is built by three
embedded SQL migrations; there is no `AutoMigrate`. Money is stored as `int64` cents,
never floating point. Days are stored as `YYYY-MM-DD` text and timestamps as UTC RFC 3339
text. Booleans are `INTEGER` with `CHECK (column IN (0, 1))`.

## Migrations and development database

The runner in `internal/storage/migrations.go` embeds `internal/storage/migrations/*.sql`
and applies pending files in ascending numeric version order:

1. `0001_stage1_schema.sql` — organisation, catalogue, stock ledger and purchasing.
2. `0002_stage2_sales.sql` — customers, points of sale, cash sessions, sales, payments
   and returns.
3. `0003_stage3_prescriptions.sql` — prescribers, prescriptions, controlled-drug
   dispensings, insurers, policies and sale coverage.

Each migration runs in its own transaction together with the row it inserts into
`schema_migrations (version, name, applied_at)`. A failed migration rolls back both its
schema changes and its accounting row; re-opening the database applies only versions that
are not yet recorded. `storage.Open` enables SQLite foreign keys and uses one connection.

By default the database is `<user config dir>/farmacia-go/farmacia.db` (on Linux, usually
`~/.config/farmacia-go/farmacia.db`). Set `FARMACIA_DB` to override it, for example
`FARMACIA_DB=/tmp/farmacia-dev.db wails3 dev`.

The redesign is a clean replacement (S4), not an upgrade from the old flat tables. The
old pre-redesign database is not converted, migrated or read as a data source. To reset a
development database, delete its SQLite file (or point `FARMACIA_DB` at a fresh path) and
let the app create the schema from the three migrations.

## Tables by module

### Organisation

| Table | Purpose and key columns | Constraints and indexes |
| --- | --- | --- |
| `branches` | Pharmacy location or warehouse. Every lot, sale, cash session and purchase hangs off a branch. `id`, `code`, `name`, `address`, `phone`, `is_active`. | `code NOT NULL UNIQUE`; `is_active IN (0,1)`. |
| `users` | Staff member. `id`, `name`, `role`, `license_number`, `is_active`. `license_number` is the regente farmacéutico's matrícula for pharmacists. | `role IN ('admin','pharmacist','cashier')`; `is_active IN (0,1)`. |
| `audit_log` | Append-only audit trail. `id`, `at`, `user_id`, `entity`, `entity_id`, `action`, `reason`. | `user_id REFERENCES users(id)` nullable; no explicit index. |

### Catalogue

| Table | Purpose and key columns | Constraints and indexes |
| --- | --- | --- |
| `laboratories` | Manufacturer. `id`, `name`. | `name NOT NULL UNIQUE`. |
| `products` | Product catalogue with Bolivian dispense category. `id`, `code`, `barcode`, `name`, `generic_name` (DCI), `laboratory_id`, `form`, `strength`, `pack_size`, `unit`, `dispense_category`, `registro_sanitario`, `min_stock`, `is_active`. | `code NOT NULL UNIQUE`; `laboratory_id REFERENCES laboratories(id)`; `pack_size >= 1`; `min_stock >= 0`; `dispense_category IN ('otc','receta','archivada','valorada','restringido')`; `is_active IN (0,1)`. Indexes: `idx_products_barcode(barcode)`, `idx_products_laboratory_id(laboratory_id)`. |
| `product_prices` | Price history in cents. `id`, `product_id`, `price_cents`, `valid_from`. The current price is the row with the latest `valid_from` (ties broken by higher `id` in the domain). | `product_id REFERENCES products(id) ON DELETE CASCADE`; `price_cents >= 0`; `UNIQUE (product_id, valid_from)`. Index: `idx_product_prices_product_valid(product_id, valid_from)`. |
| `suppliers` | Supplier company. `id`, `name`, `tax_id`, `phone`, `email`, `address`, `is_active`. | `is_active IN (0,1)`; no explicit index. |

### Customers, sales and cash

`customers` is in the sales stage because a sale may name a customer; policies and
prescriptions in stage 3 also reference it.

| Table | Purpose and key columns | Constraints and indexes |
| --- | --- | --- |
| `customers` | Customer or patient. `id`, `name`, `doc_type`, `doc_number`, `birth_date`, `phone`, `address`, `notes`. | `doc_type IN ('ci','ce','nit','passport')`; `UNIQUE (doc_type, doc_number)`. Index: `idx_customers_doc_type_number(doc_type, doc_number)`. |
| `points_of_sale` | Till or counter inside a branch. `id`, `branch_id`, `code`, `name`, `is_active`. | `branch_id REFERENCES branches(id)`; `UNIQUE (branch_id, code)`; `is_active IN (0,1)`. Index: `idx_points_of_sale_branch(branch_id)`. |
| `cash_sessions` | One cashier shift at a till. `id`, `point_of_sale_id`, `opened_by`, `opened_at`, `opening_cents`, `closed_by`, `closed_at`, `closing_cents`, `status`. | `point_of_sale_id REFERENCES points_of_sale(id)`; `opened_by`/`closed_by REFERENCES users(id)`; `opening_cents >= 0`; `closing_cents >= 0`; `status IN ('open','closed')`. Index: `idx_cash_sessions_point_of_sale_status(point_of_sale_id, status)`. |
| `cash_movements` | Manual cash entry or withdrawal during a shift. `id`, `session_id`, `kind`, `amount_cents`, `reason`, `user_id`, `at`. | `session_id REFERENCES cash_sessions(id) ON DELETE CASCADE`; `kind IN ('in','out')`; `amount_cents > 0`. Index: `idx_cash_movements_session_at(session_id, at)`. |
| `sales` | Internal receipt or note. `id`, `branch_id`, `point_of_sale_id`, `cash_session_id`, `number`, `customer_id`, `user_id`, `sold_at`, `subtotal_cents`, `discount_cents`, `total_cents`, `status`, `doc_type`, `doc_number`, and customer snapshots `customer_doc_type`, `customer_doc_number`, `customer_name`. | `UNIQUE (branch_id, number)` makes numbering per branch; `number > 0`; all money totals `>= 0`; `status IN ('completed','voided')`; `doc_type IN ('recibo','nota')`. Indexes: `idx_sales_branch_sold_at(branch_id, sold_at)`, `idx_sales_cash_session(cash_session_id)`, `idx_sales_customer(customer_id)`. |
| `sale_lines` | One product from one assigned lot on a sale. `id`, `sale_id`, `product_id`, `lot_id`, `quantity`, `unit_price_cents`, `discount_cents`, `subtotal_cents`. Prices and totals are snapshots. | `sale_id REFERENCES sales(id) ON DELETE CASCADE`; `product_id REFERENCES products(id)`; `lot_id REFERENCES lots(id)`; `quantity > 0`; money columns `>= 0`. Indexes: `idx_sale_lines_sale(sale_id)`, `idx_sale_lines_product(product_id)`, `idx_sale_lines_lot(lot_id)`. |
| `payments` | Tender applied to a sale. `id`, `sale_id`, `method`, `amount_cents`, `reference`. | `sale_id REFERENCES sales(id) ON DELETE CASCADE`; `method IN ('cash','card','qr','transfer','coverage')`; `amount_cents > 0`. Index: `idx_payments_sale(sale_id)`. |
| `sale_returns` | Header of a full or partial return. `id`, `sale_id`, `branch_id`, `user_id`, `returned_at`, `reason`, `restock`, `writeoff_kind`, `total_cents`. | `restock IN (0,1)`; `writeoff_kind IN ('expiry_writeoff','damage')`; `total_cents >= 0`. Index: `idx_sale_returns_sale(sale_id)`. |
| `sale_return_lines` | Returned quantity of one sale line. `id`, `return_id`, `sale_line_id`, `product_id`, `lot_id`, `quantity`, `unit_price_cents`, `subtotal_cents`. | `return_id REFERENCES sale_returns(id) ON DELETE CASCADE`; `sale_line_id REFERENCES sale_lines(id)`; `quantity > 0`; money columns `>= 0`. Indexes: `idx_sale_return_lines_return(return_id)`, `idx_sale_return_lines_sale_line(sale_line_id)`. |

### Stock ledger

| Table | Purpose and key columns | Constraints and indexes |
| --- | --- | --- |
| `lots` | A batch of one product in one branch. `id`, `product_id`, `branch_id`, `batch_number`, `expires_on`, `manufactured_on`, `supplier_id`, `received_cost_cents`, `initial_quantity`, `quantity_on_hand`, `location`, `status`, `note`. `quantity_on_hand` is a cache of the lot's kardex sum. | `product_id REFERENCES products(id)`; `branch_id REFERENCES branches(id)`; `supplier_id REFERENCES suppliers(id)`; `received_cost_cents >= 0`; `initial_quantity >= 0`; `quantity_on_hand >= 0`; `status IN ('active','quarantine','expired','written_off')`; `UNIQUE (product_id, branch_id, batch_number, expires_on)`. Indexes: `idx_lots_product_expires(product_id, expires_on)`, `idx_lots_branch(branch_id)`. |
| `stock_movements` | Append-only kardex. `id`, `lot_id`, `branch_id`, `kind`, `quantity`, `reason`, `ref_type`, `ref_id`, `user_id`, `at`. `quantity` is signed: inbound kinds are positive and outbound kinds are negative. | `lot_id REFERENCES lots(id)`; `branch_id REFERENCES branches(id)`; `kind IN ('receipt','sale','sale_return','supplier_return','adjustment_in','adjustment_out','transfer_in','transfer_out','expiry_writeoff','damage')`; `quantity <> 0`. Indexes: `idx_stock_movements_lot_at(lot_id, at)`, `idx_stock_movements_branch_at(branch_id, at)`. |
| `stock_transfers` | Header of a movement between two branches. `id`, `from_branch_id`, `to_branch_id`, `at`, `user_id`, `note`. | Both branches reference `branches(id)`; `CHECK (from_branch_id <> to_branch_id)`. |
| `stock_transfer_lines` | One source lot moved by a transfer. `id`, `transfer_id`, `lot_id`, `quantity`. | `transfer_id REFERENCES stock_transfers(id) ON DELETE CASCADE`; `lot_id REFERENCES lots(id)`; `quantity > 0`. Index: `idx_stock_transfer_lines_transfer(transfer_id)`. |

### Purchasing

| Table | Purpose and key columns | Constraints and indexes |
| --- | --- | --- |
| `purchase_orders` | Order sent to a supplier for a branch. `id`, `supplier_id`, `branch_id`, `status`, `ordered_at`, `expected_at`, `user_id`, `notes`. | `supplier_id REFERENCES suppliers(id)`; `branch_id REFERENCES branches(id)`; `status IN ('draft','sent','partial','received','cancelled')`. |
| `purchase_order_items` | Ordered product and expected unit cost. `id`, `purchase_order_id`, `product_id`, `quantity_ordered`, `quantity_received`, `unit_cost_cents`. | `purchase_order_id REFERENCES purchase_orders(id) ON DELETE CASCADE`; `quantity_ordered > 0`; `0 <= quantity_received <= quantity_ordered`; `unit_cost_cents >= 0`. Index: `idx_purchase_order_items_order(purchase_order_id)`. |
| `purchase_receipts` | Delivery received at a branch, optionally against an order. `id`, `purchase_order_id`, `supplier_id`, `branch_id`, `number`, `received_at`, `total_cents`, `user_id`, `note`. | `purchase_order_id REFERENCES purchase_orders(id)` nullable; supplier and branch references; `total_cents >= 0`. Index: `idx_purchase_receipts_supplier(supplier_id, received_at)`. |
| `purchase_receipt_items` | One received line, linked to the lot it created or topped up. `id`, `receipt_id`, `product_id`, `lot_id`, `batch_number`, `expires_on`, `quantity`, `unit_cost_cents`, `subtotal_cents`. | `receipt_id REFERENCES purchase_receipts(id) ON DELETE CASCADE`; `product_id REFERENCES products(id)`; `lot_id REFERENCES lots(id)`; `quantity > 0`; cost and subtotal `>= 0`. Index: `idx_purchase_receipt_items_receipt(receipt_id)`. |

### Prescriptions, controlled drugs and coverage

| Table | Purpose and key columns | Constraints and indexes |
| --- | --- | --- |
| `prescribers` | Doctors allowed to prescribe. `id`, `name`, `license_number` (matrícula), `specialty`, `is_active`. | `license_number NOT NULL UNIQUE`; `is_active IN (0,1)`. |
| `prescriptions` | Prescription header for `medica`, `archivada` (psychotropics) or `valorada` (narcotics). `id`, `customer_id`, `prescriber_id`, `kind`, `issued_on`, `valid_until`, `retenida`, `recetario_number`, `folio`, `patient_doc`, `patient_address`, `patient_phone`, `notes`. | `prescriber_id REFERENCES prescribers(id)`; `customer_id REFERENCES customers(id)` nullable; `kind IN ('medica','archivada','valorada')`; `valid_until >= issued_on`; `kind NOT IN ('archivada','valorada') OR patient_doc <> ''`; `retenida IN (0,1)`. Indexes: `idx_prescriptions_customer(customer_id)`, `idx_prescriptions_prescriber(prescriber_id)`, `idx_prescriptions_kind_issued(kind, issued_on)`. |
| `prescription_items` | One prescribed medicine. `id`, `prescription_id`, `product_id`, `prescribed_name`, `quantity_prescribed`, `quantity_dispensed`, `instructions`. `product_id` may be null when only `prescribed_name` is recorded. | `prescription_id REFERENCES prescriptions(id) ON DELETE CASCADE`; `product_id REFERENCES products(id)` nullable; `quantity_prescribed > 0`; `quantity_dispensed >= 0`; `quantity_dispensed <= quantity_prescribed`; `product_id IS NOT NULL OR prescribed_name <> ''`. Indexes: `idx_prescription_items_prescription(prescription_id)`, `idx_prescription_items_product(product_id)`. |
| `dispensings` | Immutable controlled-drugs book row (D.S. 25235 arts. 85–86). `id`, `prescription_id`, `sale_id`, `product_id`, `lot_id`, `quantity`, `folio`, `dispensed_by`, `at`. `folio` is the next number for the prescription's kind. | All parent rows are foreign keys; `quantity > 0`; `folio > 0`. Triggers `trg_dispensings_no_update` and `trg_dispensings_no_delete` abort with `dispensings are immutable`. Indexes: `idx_dispensings_prescription`, `idx_dispensings_sale`, `idx_dispensings_product`, `idx_dispensings_lot`, `idx_dispensings_at`. |
| `insurers` | Payer: `seguro`, `caja` or `sus`. `id`, `name`, `kind`, `is_active`. | `kind IN ('seguro','caja','sus')`; `is_active IN (0,1)`. Index: `idx_insurers_name(name)`. |
| `patient_policies` | A customer's coverage policy. `id`, `customer_id`, `insurer_id`, `affiliate_number`, `coverage_percent`, `valid_from`, `valid_to`. Empty `valid_to` means open-ended. | `customer_id REFERENCES customers(id)`; `insurer_id REFERENCES insurers(id)`; `coverage_percent BETWEEN 0 AND 100`; `valid_to = '' OR valid_to >= valid_from`. Indexes: `idx_patient_policies_customer(customer_id)`, `idx_patient_policies_insurer(insurer_id)`. |
| `sale_coverages` | Coverage split applied to a sale. `id`, `sale_id`, `policy_id`, `covered_cents`, `copay_cents`, `authorization_number`. | `sale_id REFERENCES sales(id) ON DELETE CASCADE`; `policy_id REFERENCES patient_policies(id)`; `covered_cents >= 0`; `copay_cents >= 0`; `UNIQUE (sale_id, policy_id)`. Indexes: `idx_sale_coverages_sale(sale_id)`, `idx_sale_coverages_policy(policy_id)`. |

## Invariants

- **Stock ledger is the source of truth.** `lots.quantity_on_hand` is a cache and must
  equal the sum of that lot's `stock_movements.quantity`. The domain validates every
  movement's kind and sign (`inbound > 0`, `outbound < 0`); storage writes the kardex row
  and updates the cache in the same transaction, refuses a movement whose lot belongs to
  another branch, and never lets the cache go below zero.
- **Expiry day and FEFO.** A lot expires at the end of its `expires_on` day, so the expiry
  day itself is still sellable. FEFO allocation only considers active lots with stock in
  the sale's branch that are not expired, orders them by expiry day then lot id, and
  splits the requested quantity across them.
- **One sale line per allocated lot.** A sale line names its exact `product_id` and
  `lot_id`. When a requested quantity has to be split across lots, FEFO produces one sale
  line per lot, each with its own quantity and snapshot price.
- **Prices and totals are frozen snapshots.** `product_prices` keeps price history; the
  current price is the latest `valid_from`. `sale_lines` copy `unit_price_cents`,
  `discount_cents` and `subtotal_cents`, and `sales` freeze `subtotal_cents`,
  `discount_cents` and `total_cents` as well as the customer document/name snapshot.
  Changing a product's price or a customer's data later does not rewrite a sale. Sale
  returns copy the sale line's unit price snapshot. Payments must add up to the sale total.
- **Dispensings are immutable.** Database triggers reject every update and delete on
  `dispensings`. Each dispensing row is written in the sale transaction with the next
  `folio` for its prescription kind (`medica`, `archivada` or `valorada`), and
  `prescription_items.quantity_dispensed` is incremented without exceeding
  `quantity_prescribed`.
- **Retained prescriptions carry patient identity and contact details.** `archivada` and
  `valorada` prescriptions require a retained prescription (`retenida` set on dispensing),
  a patient document (`patient_doc`), and, enforced by the domain, patient address and
  phone. Prescription validity includes both `issued_on` and `valid_until`.
- **Coverage belongs to the sale's customer.** A policy must be valid on the sale date and
  its `customer_id` must match the sale's customer; an anonymous sale cannot use coverage.
  `covered_cents + copay_cents` must equal the sale total, and the `coverage` payment must
  equal `covered_cents`.
- **Internal receipt numbers are per branch.** `sales` is unique on `(branch_id, number)`.
  Storage assigns the next number for the branch inside the sale transaction and formats
  the internal document as `R-000001` (recibo) or `N-000001` (nota); there are no SIAT or
  fiscal fields.
- **Cash session totals.** A sale requires an open cash session at a point of sale in the
  same branch. The expected drawer total at closing is the opening float, plus `in` cash
  movements, minus `out` cash movements, plus completed `cash` payments of sales in that
  session. Closing without a count stores that expected total in `closing_cents`; closing
  with a counted total stores the counted amount and appends an adjusting cash movement
  for any surplus or shortfall.

## How the pieces talk

- **Receipt → lot + kardex.** `ReceivePurchase` runs in one transaction: it stores the
  receipt and each item, finds or creates the lot keyed by
  `(product_id, branch_id, batch_number, expires_on)`, writes a positive `receipt` kardex
  row, and updates the lot's cached `quantity_on_hand` and `initial_quantity`.
- **Sale → FEFO → sale lines + kardex + payments.** `Sell` (also used by
  `SellWithPrescription`) validates the till/branch, open session, customer snapshot and,
  when needed, the prescription and coverage; allocates each product FEFO from the
  branch's active non-expired lots; assigns the branch's next receipt number; then inserts
  the sale, one `sale_lines` row per allocated lot, a negative `sale` kardex row per line,
  the `payments`, any `sale_coverages`, and any `dispensings` plus prescription updates.
  All of it commits or rolls back together.
- **Return → sale_return + writeoff.** `SaleReturn` validates returned quantities against
  the original sale line's remaining quantity and copies its price snapshot. Each returned
  line always writes a `sale_return` `+quantity` kardex row; when `restock` is false it
  immediately writes a negative `expiry_writeoff` or `damage` row for the same quantity,
  so the shelf ends where it started and the ledger explains both moves. Voiding a sale
  restores its quantities with `sale_return` rows and refuses sales that already have
  returns or whose cash session is closed.
- **Transfer → two kardex rows.** `TransferStock` runs in one transaction: for each line it
  writes `transfer_out -quantity` on the source branch's lot, finds or creates the matching
  lot in the destination branch, and writes `transfer_in +quantity` there. Both movements
  share the transfer header and update the two cached lot quantities.
