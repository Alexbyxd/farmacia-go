// Package storage persists the pharmacy domain in SQLite.
package storage

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"farmacia-go/internal/farmacia"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

const dayLayout = "2006-01-02"

// ErrNotFound is returned when a record the caller named does not exist.
var ErrNotFound = errors.New("not found")

// Store is a SQLite-backed repository for products, stock and sales.
type Store struct {
	db *gorm.DB
}

// Open opens the SQLite database at path, enables foreign keys, keeps a single
// connection so an in-memory database is shared, and creates the tables.
func Open(path string) (*Store, error) {
	db, err := gorm.Open(sqlite.Open(withForeignKeys(path)), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	if err := migrate(db); err != nil {
		sqlDB.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// withForeignKeys adds the driver pragma that makes SQLite enforce them.
func withForeignKeys(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "_pragma=foreign_keys(1)"
}

// Close releases the database connection.
func (s *Store) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// SaveProduct inserts or updates a product, keyed by its code.
func (s *Store) SaveProduct(p farmacia.Product) error {
	m := productToModel(p)
	return s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "price_cents", "pack_size"}),
	}).Create(&m).Error
}

// DeleteProduct removes the product with the given code. It fails when the
// product is still referenced by lots, purchase lines or sale lines.
func (s *Store) DeleteProduct(code string) error {
	res := s.db.Delete(&productModel{}, "code = ?", code)
	if res.Error != nil {
		return fmt.Errorf("delete product %q: %w", code, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("delete product %q: %w", code, ErrNotFound)
	}
	return nil
}

// Products returns every product, ordered by name and then code.
func (s *Store) Products() ([]farmacia.Product, error) {
	var models []productModel
	if err := s.db.Order("name, code").Find(&models).Error; err != nil {
		return nil, err
	}
	products := make([]farmacia.Product, 0, len(models))
	for _, m := range models {
		products = append(products, productFromModel(m))
	}
	return products, nil
}

// Lots returns every lot, ordered by product code, expiry and id.
func (s *Store) Lots() ([]farmacia.Lot, error) {
	return lotsFrom(s.db)
}

func lotsFrom(db *gorm.DB) ([]farmacia.Lot, error) {
	var models []lotModel
	if err := db.Order("product_code, expires, id").Find(&models).Error; err != nil {
		return nil, err
	}
	lots := make([]farmacia.Lot, 0, len(models))
	for _, m := range models {
		expires, err := parseDay(m.Expires)
		if err != nil {
			return nil, err
		}
		lots = append(lots, lotFromModel(m, expires))
	}
	return lots, nil
}

// ReceivePurchase stores a purchase with its lines and adds the units to
// matching lots in one transaction. It returns the new purchase id.
func (s *Store) ReceivePurchase(p farmacia.Purchase) (int64, error) {
	var purchaseID int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		purchase := purchaseToModel(p)
		if err := tx.Create(&purchase).Error; err != nil {
			return err
		}
		purchaseID = purchase.ID

		for _, line := range p.Lines {
			m := purchaseLineToModel(purchase.ID, line)
			if err := tx.Create(&m).Error; err != nil {
				return err
			}

			res := tx.Model(&lotModel{}).
				Where("product_code = ? AND batch = ? AND expires = ?", m.ProductCode, m.Batch, m.Expires).
				Update("quantity", gorm.Expr("quantity + ?", line.Quantity))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				lot := lotToModel(farmacia.Lot{
					ProductCode: line.ProductCode,
					Batch:       line.Batch,
					Expires:     line.Expires,
					Quantity:    line.Quantity,
				})
				if err := tx.Create(&lot).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return purchaseID, nil
}

// Sell records a sale and removes the units from the lots using FEFO order in
// one transaction. It returns the new sale id, or leaves the database untouched
// when stock is insufficient.
func (s *Store) Sell(sale farmacia.Sale) (int64, error) {
	var saleID int64
	err := s.db.Transaction(func(tx *gorm.DB) error {
		lots, err := lotsFrom(tx)
		if err != nil {
			return err
		}
		stock := farmacia.NewStock(lots)
		touched := map[int64]bool{}
		for _, line := range sale.Lines {
			allocations, err := stock.Take(line.ProductCode, line.Quantity, sale.Date)
			if err != nil {
				return err
			}
			for _, a := range allocations {
				touched[a.LotID] = true
			}
		}

		record := saleToModel(sale)
		if err := tx.Create(&record).Error; err != nil {
			return err
		}
		saleID = record.ID
		for _, line := range sale.Lines {
			m := saleLineToModel(record.ID, line)
			if err := tx.Create(&m).Error; err != nil {
				return err
			}
		}

		for _, l := range stock.Lots() {
			if !touched[l.ID] {
				continue
			}
			if err := tx.Model(&lotModel{}).Where("id = ?", l.ID).Update("quantity", l.Quantity).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return saleID, nil
}

func productToModel(p farmacia.Product) productModel {
	return productModel{
		Code:       p.Code,
		Name:       p.Name,
		PriceCents: p.PriceCents,
		PackSize:   p.PackSize,
	}
}

func productFromModel(m productModel) farmacia.Product {
	return farmacia.Product{
		Code:       m.Code,
		Name:       m.Name,
		PriceCents: m.PriceCents,
		PackSize:   m.PackSize,
	}
}

func lotToModel(l farmacia.Lot) lotModel {
	return lotModel{
		ID:          l.ID,
		ProductCode: l.ProductCode,
		Batch:       l.Batch,
		Expires:     formatDay(l.Expires),
		Quantity:    l.Quantity,
	}
}

func lotFromModel(m lotModel, expires time.Time) farmacia.Lot {
	return farmacia.Lot{
		ID:          m.ID,
		ProductCode: m.ProductCode,
		Batch:       m.Batch,
		Expires:     expires,
		Quantity:    m.Quantity,
	}
}

func purchaseToModel(p farmacia.Purchase) purchaseModel {
	return purchaseModel{
		Supplier: p.Supplier,
		Date:     formatDate(p.Date),
	}
}

func purchaseLineToModel(purchaseID int64, line farmacia.PurchaseLine) purchaseLineModel {
	return purchaseLineModel{
		PurchaseID:    purchaseID,
		ProductCode:   line.ProductCode,
		Batch:         line.Batch,
		Expires:       formatDay(line.Expires),
		Quantity:      line.Quantity,
		PurchaseCents: line.PurchaseCents,
	}
}

func saleToModel(sale farmacia.Sale) saleModel {
	return saleModel{Date: formatDate(sale.Date)}
}

func saleLineToModel(saleID int64, line farmacia.SaleLine) saleLineModel {
	return saleLineModel{
		SaleID:      saleID,
		ProductCode: line.ProductCode,
		Quantity:    line.Quantity,
		PriceCents:  line.PriceCents,
	}
}

func formatDay(t time.Time) string {
	return t.Format(dayLayout)
}

func parseDay(s string) (time.Time, error) {
	t, err := time.Parse(dayLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse day %q: %w", s, err)
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), nil
}

func formatDate(t time.Time) string {
	return t.Format(time.RFC3339Nano)
}
