package storage

import "gorm.io/gorm"

// Persistence models keep the farmacia domain free of GORM tags. The table
// and column names match the existing SQLite schema.

type productModel struct {
	Code       string `gorm:"column:code;primaryKey"`
	Name       string `gorm:"column:name;not null"`
	PriceCents int64  `gorm:"column:price_cents;not null"`
	PackSize   int    `gorm:"column:pack_size;not null"`
}

func (productModel) TableName() string { return "products" }

type lotModel struct {
	ID          int64         `gorm:"column:id;primaryKey;autoIncrement"`
	ProductCode string        `gorm:"column:product_code;not null"`
	Product     *productModel `gorm:"foreignKey:ProductCode;references:Code"`
	Batch       string        `gorm:"column:batch;not null"`
	Expires     string        `gorm:"column:expires;not null"`
	Quantity    int           `gorm:"column:quantity;not null"`
}

func (lotModel) TableName() string { return "lots" }

type purchaseModel struct {
	ID       int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Supplier string `gorm:"column:supplier;not null"`
	Date     string `gorm:"column:date;not null"`
}

func (purchaseModel) TableName() string { return "purchases" }

type purchaseLineModel struct {
	PurchaseID    int64          `gorm:"column:purchase_id;not null"`
	Purchase      *purchaseModel `gorm:"foreignKey:PurchaseID;references:ID"`
	ProductCode   string         `gorm:"column:product_code;not null"`
	Product       *productModel  `gorm:"foreignKey:ProductCode;references:Code"`
	Batch         string         `gorm:"column:batch;not null"`
	Expires       string         `gorm:"column:expires;not null"`
	Quantity      int            `gorm:"column:quantity;not null"`
	PurchaseCents int64          `gorm:"column:purchase_cents;not null"`
}

func (purchaseLineModel) TableName() string { return "purchase_lines" }

type saleModel struct {
	ID   int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Date string `gorm:"column:date;not null"`
}

func (saleModel) TableName() string { return "sales" }

type saleLineModel struct {
	SaleID      int64         `gorm:"column:sale_id;not null"`
	Sale        *saleModel    `gorm:"foreignKey:SaleID;references:ID"`
	ProductCode string        `gorm:"column:product_code;not null"`
	Product     *productModel `gorm:"foreignKey:ProductCode;references:Code"`
	Quantity    int           `gorm:"column:quantity;not null"`
	PriceCents  int64         `gorm:"column:price_cents;not null"`
}

func (saleLineModel) TableName() string { return "sale_lines" }

func migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&productModel{},
		&lotModel{},
		&purchaseModel{},
		&purchaseLineModel{},
		&saleModel{},
		&saleLineModel{},
	)
}
