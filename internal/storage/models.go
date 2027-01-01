package storage

import (
	"fmt"
	"time"
)

const (
	dayLayout       = "2006-01-02"
	timestampLayout = "2006-01-02T15:04:05.000000000Z"
)

type branchModel struct {
	ID       int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Code     string `gorm:"column:code;not null;unique"`
	Name     string `gorm:"column:name;not null"`
	Address  string `gorm:"column:address;not null"`
	Phone    string `gorm:"column:phone;not null"`
	IsActive bool   `gorm:"column:is_active;not null"`
}

func (branchModel) TableName() string { return "branches" }

type userModel struct {
	ID            int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Name          string `gorm:"column:name;not null"`
	Role          string `gorm:"column:role;not null"`
	LicenseNumber string `gorm:"column:license_number;not null"`
	IsActive      bool   `gorm:"column:is_active;not null"`
}

func (userModel) TableName() string { return "users" }

type auditLogModel struct {
	ID       int64  `gorm:"column:id;primaryKey;autoIncrement"`
	At       string `gorm:"column:at;not null"`
	UserID   *int64 `gorm:"column:user_id"`
	Entity   string `gorm:"column:entity;not null"`
	EntityID string `gorm:"column:entity_id;not null"`
	Action   string `gorm:"column:action;not null"`
	Reason   string `gorm:"column:reason;not null"`
}

func (auditLogModel) TableName() string { return "audit_log" }

type laboratoryModel struct {
	ID   int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Name string `gorm:"column:name;not null;unique"`
}

func (laboratoryModel) TableName() string { return "laboratories" }

type productModel struct {
	ID                int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Code              string `gorm:"column:code;not null;unique"`
	Barcode           string `gorm:"column:barcode;not null"`
	Name              string `gorm:"column:name;not null"`
	GenericName       string `gorm:"column:generic_name;not null"`
	LaboratoryID      *int64 `gorm:"column:laboratory_id"`
	Form              string `gorm:"column:form;not null"`
	Strength          string `gorm:"column:strength;not null"`
	PackSize          int    `gorm:"column:pack_size;not null"`
	Unit              string `gorm:"column:unit;not null"`
	DispenseCategory  string `gorm:"column:dispense_category;not null"`
	RegistroSanitario string `gorm:"column:registro_sanitario;not null"`
	MinStock          int    `gorm:"column:min_stock;not null"`
	IsActive          bool   `gorm:"column:is_active;not null"`
}

func (productModel) TableName() string { return "products" }

type productPriceModel struct {
	ID         int64  `gorm:"column:id;primaryKey;autoIncrement"`
	ProductID  int64  `gorm:"column:product_id;not null"`
	PriceCents int64  `gorm:"column:price_cents;not null"`
	ValidFrom  string `gorm:"column:valid_from;not null"`
}

func (productPriceModel) TableName() string { return "product_prices" }

type supplierModel struct {
	ID       int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Name     string `gorm:"column:name;not null"`
	TaxID    string `gorm:"column:tax_id;not null"`
	Phone    string `gorm:"column:phone;not null"`
	Email    string `gorm:"column:email;not null"`
	Address  string `gorm:"column:address;not null"`
	IsActive bool   `gorm:"column:is_active;not null"`
}

func (supplierModel) TableName() string { return "suppliers" }

type lotModel struct {
	ID                int64  `gorm:"column:id;primaryKey;autoIncrement"`
	ProductID         int64  `gorm:"column:product_id;not null"`
	BranchID          int64  `gorm:"column:branch_id;not null"`
	BatchNumber       string `gorm:"column:batch_number;not null"`
	ExpiresOn         string `gorm:"column:expires_on;not null"`
	ManufacturedOn    string `gorm:"column:manufactured_on;not null"`
	SupplierID        *int64 `gorm:"column:supplier_id"`
	ReceivedCostCents int64  `gorm:"column:received_cost_cents;not null"`
	InitialQuantity   int    `gorm:"column:initial_quantity;not null"`
	QuantityOnHand    int    `gorm:"column:quantity_on_hand;not null"`
	Location          string `gorm:"column:location;not null"`
	Status            string `gorm:"column:status;not null"`
	Note              string `gorm:"column:note;not null"`
}

func (lotModel) TableName() string { return "lots" }

type stockMovementModel struct {
	ID       int64  `gorm:"column:id;primaryKey;autoIncrement"`
	LotID    int64  `gorm:"column:lot_id;not null"`
	BranchID int64  `gorm:"column:branch_id;not null"`
	Kind     string `gorm:"column:kind;not null"`
	Quantity int    `gorm:"column:quantity;not null"`
	Reason   string `gorm:"column:reason;not null"`
	RefType  string `gorm:"column:ref_type;not null"`
	RefID    string `gorm:"column:ref_id;not null"`
	UserID   *int64 `gorm:"column:user_id"`
	At       string `gorm:"column:at;not null"`
}

func (stockMovementModel) TableName() string { return "stock_movements" }

type stockTransferModel struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement"`
	FromBranchID int64  `gorm:"column:from_branch_id;not null"`
	ToBranchID   int64  `gorm:"column:to_branch_id;not null"`
	At           string `gorm:"column:at;not null"`
	UserID       *int64 `gorm:"column:user_id"`
	Note         string `gorm:"column:note;not null"`
}

func (stockTransferModel) TableName() string { return "stock_transfers" }

type stockTransferLineModel struct {
	ID         int64 `gorm:"column:id;primaryKey;autoIncrement"`
	TransferID int64 `gorm:"column:transfer_id;not null"`
	LotID      int64 `gorm:"column:lot_id;not null"`
	Quantity   int   `gorm:"column:quantity;not null"`
}

func (stockTransferLineModel) TableName() string { return "stock_transfer_lines" }

type purchaseOrderModel struct {
	ID         int64  `gorm:"column:id;primaryKey;autoIncrement"`
	SupplierID int64  `gorm:"column:supplier_id;not null"`
	BranchID   int64  `gorm:"column:branch_id;not null"`
	Status     string `gorm:"column:status;not null"`
	OrderedAt  string `gorm:"column:ordered_at;not null"`
	ExpectedAt string `gorm:"column:expected_at;not null"`
	UserID     *int64 `gorm:"column:user_id"`
	Notes      string `gorm:"column:notes;not null"`
}

func (purchaseOrderModel) TableName() string { return "purchase_orders" }

type purchaseOrderItemModel struct {
	ID               int64 `gorm:"column:id;primaryKey;autoIncrement"`
	PurchaseOrderID  int64 `gorm:"column:purchase_order_id;not null"`
	ProductID        int64 `gorm:"column:product_id;not null"`
	QuantityOrdered  int   `gorm:"column:quantity_ordered;not null"`
	QuantityReceived int   `gorm:"column:quantity_received;not null"`
	UnitCostCents    int64 `gorm:"column:unit_cost_cents;not null"`
}

func (purchaseOrderItemModel) TableName() string { return "purchase_order_items" }

type purchaseReceiptModel struct {
	ID              int64  `gorm:"column:id;primaryKey;autoIncrement"`
	PurchaseOrderID *int64 `gorm:"column:purchase_order_id"`
	SupplierID      int64  `gorm:"column:supplier_id;not null"`
	BranchID        int64  `gorm:"column:branch_id;not null"`
	Number          string `gorm:"column:number;not null"`
	ReceivedAt      string `gorm:"column:received_at;not null"`
	TotalCents      int64  `gorm:"column:total_cents;not null"`
	UserID          *int64 `gorm:"column:user_id"`
	Note            string `gorm:"column:note;not null"`
}

func (purchaseReceiptModel) TableName() string { return "purchase_receipts" }

type purchaseReceiptItemModel struct {
	ID            int64  `gorm:"column:id;primaryKey;autoIncrement"`
	ReceiptID     int64  `gorm:"column:receipt_id;not null"`
	ProductID     int64  `gorm:"column:product_id;not null"`
	LotID         int64  `gorm:"column:lot_id;not null"`
	BatchNumber   string `gorm:"column:batch_number;not null"`
	ExpiresOn     string `gorm:"column:expires_on;not null"`
	Quantity      int    `gorm:"column:quantity;not null"`
	UnitCostCents int64  `gorm:"column:unit_cost_cents;not null"`
	SubtotalCents int64  `gorm:"column:subtotal_cents;not null"`
}

func (purchaseReceiptItemModel) TableName() string { return "purchase_receipt_items" }

func formatDay(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(dayLayout)
}

func parseDay(text string) (time.Time, error) {
	if text == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(dayLayout, text)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse day %q: %w", text, err)
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), nil
}

func formatTimestamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(timestampLayout)
}

func parseTimestamp(text string) (time.Time, error) {
	if text == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse timestamp %q: %w", text, err)
	}
	return t.UTC(), nil
}

func int64Ptr(v int64) *int64 {
	if v == 0 {
		return nil
	}
	return &v
}

func valueInt64(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}
