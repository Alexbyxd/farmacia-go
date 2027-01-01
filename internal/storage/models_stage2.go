package storage

type pointOfSaleModel struct {
	ID       int64  `gorm:"column:id;primaryKey;autoIncrement"`
	BranchID int64  `gorm:"column:branch_id;not null"`
	Code     string `gorm:"column:code;not null"`
	Name     string `gorm:"column:name;not null"`
	IsActive bool   `gorm:"column:is_active;not null"`
}

func (pointOfSaleModel) TableName() string { return "points_of_sale" }

type cashSessionModel struct {
	ID            int64  `gorm:"column:id;primaryKey;autoIncrement"`
	PointOfSaleID int64  `gorm:"column:point_of_sale_id;not null"`
	OpenedBy      *int64 `gorm:"column:opened_by"`
	OpenedAt      string `gorm:"column:opened_at;not null"`
	OpeningCents  int64  `gorm:"column:opening_cents;not null"`
	ClosedBy      *int64 `gorm:"column:closed_by"`
	ClosedAt      string `gorm:"column:closed_at;not null"`
	ClosingCents  int64  `gorm:"column:closing_cents;not null"`
	Status        string `gorm:"column:status;not null"`
}

func (cashSessionModel) TableName() string { return "cash_sessions" }

type cashMovementModel struct {
	ID          int64  `gorm:"column:id;primaryKey;autoIncrement"`
	SessionID   int64  `gorm:"column:session_id;not null"`
	Kind        string `gorm:"column:kind;not null"`
	AmountCents int64  `gorm:"column:amount_cents;not null"`
	Reason      string `gorm:"column:reason;not null"`
	UserID      *int64 `gorm:"column:user_id"`
	At          string `gorm:"column:at;not null"`
}

func (cashMovementModel) TableName() string { return "cash_movements" }

type customerModel struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Name      string `gorm:"column:name;not null"`
	DocType   string `gorm:"column:doc_type;not null"`
	DocNumber string `gorm:"column:doc_number;not null"`
	BirthDate string `gorm:"column:birth_date;not null"`
	Phone     string `gorm:"column:phone;not null"`
	Address   string `gorm:"column:address;not null"`
	Notes     string `gorm:"column:notes;not null"`
}

func (customerModel) TableName() string { return "customers" }

type saleModel struct {
	ID                int64  `gorm:"column:id;primaryKey;autoIncrement"`
	BranchID          int64  `gorm:"column:branch_id;not null"`
	PointOfSaleID     int64  `gorm:"column:point_of_sale_id;not null"`
	CashSessionID     int64  `gorm:"column:cash_session_id;not null"`
	Number            int    `gorm:"column:number;not null"`
	CustomerID        *int64 `gorm:"column:customer_id"`
	UserID            *int64 `gorm:"column:user_id"`
	SoldAt            string `gorm:"column:sold_at;not null"`
	SubtotalCents     int64  `gorm:"column:subtotal_cents;not null"`
	DiscountCents     int64  `gorm:"column:discount_cents;not null"`
	TotalCents        int64  `gorm:"column:total_cents;not null"`
	Status            string `gorm:"column:status;not null"`
	DocType           string `gorm:"column:doc_type;not null"`
	DocNumber         string `gorm:"column:doc_number;not null"`
	CustomerDocType   string `gorm:"column:customer_doc_type;not null"`
	CustomerDocNumber string `gorm:"column:customer_doc_number;not null"`
	CustomerName      string `gorm:"column:customer_name;not null"`
}

func (saleModel) TableName() string { return "sales" }

type saleLineModel struct {
	ID             int64 `gorm:"column:id;primaryKey;autoIncrement"`
	SaleID         int64 `gorm:"column:sale_id;not null"`
	ProductID      int64 `gorm:"column:product_id;not null"`
	LotID          int64 `gorm:"column:lot_id;not null"`
	Quantity       int   `gorm:"column:quantity;not null"`
	UnitPriceCents int64 `gorm:"column:unit_price_cents;not null"`
	DiscountCents  int64 `gorm:"column:discount_cents;not null"`
	SubtotalCents  int64 `gorm:"column:subtotal_cents;not null"`
}

func (saleLineModel) TableName() string { return "sale_lines" }

type paymentModel struct {
	ID          int64  `gorm:"column:id;primaryKey;autoIncrement"`
	SaleID      int64  `gorm:"column:sale_id;not null"`
	Method      string `gorm:"column:method;not null"`
	AmountCents int64  `gorm:"column:amount_cents;not null"`
	Reference   string `gorm:"column:reference;not null"`
}

func (paymentModel) TableName() string { return "payments" }

type saleReturnModel struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement"`
	SaleID       int64  `gorm:"column:sale_id;not null"`
	BranchID     int64  `gorm:"column:branch_id;not null"`
	UserID       *int64 `gorm:"column:user_id"`
	ReturnedAt   string `gorm:"column:returned_at;not null"`
	Reason       string `gorm:"column:reason;not null"`
	Restock      bool   `gorm:"column:restock;not null"`
	WriteoffKind string `gorm:"column:writeoff_kind;not null"`
	TotalCents   int64  `gorm:"column:total_cents;not null"`
}

func (saleReturnModel) TableName() string { return "sale_returns" }

type saleReturnLineModel struct {
	ID             int64 `gorm:"column:id;primaryKey;autoIncrement"`
	ReturnID       int64 `gorm:"column:return_id;not null"`
	SaleLineID     int64 `gorm:"column:sale_line_id;not null"`
	ProductID      int64 `gorm:"column:product_id;not null"`
	LotID          int64 `gorm:"column:lot_id;not null"`
	Quantity       int   `gorm:"column:quantity;not null"`
	UnitPriceCents int64 `gorm:"column:unit_price_cents;not null"`
	SubtotalCents  int64 `gorm:"column:subtotal_cents;not null"`
}

func (saleReturnLineModel) TableName() string { return "sale_return_lines" }
