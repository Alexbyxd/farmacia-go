package storage

import (
	"errors"
	"fmt"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

func productToModel(p farmacia.Product) productModel {
	return productModel{
		ID: p.ID, Code: p.Code, Barcode: p.Barcode, Name: p.Name, GenericName: p.GenericName,
		LaboratoryID: int64Ptr(p.LaboratoryID), Form: p.Form, Strength: p.Strength,
		PackSize: p.PackSize, Unit: p.Unit, DispenseCategory: string(p.DispenseCategory),
		RegistroSanitario: p.RegistroSanitario, MinStock: p.MinStock, IsActive: p.IsActive,
	}
}

func productFromModel(m productModel) farmacia.Product {
	return farmacia.Product{
		ID: m.ID, Code: m.Code, Barcode: m.Barcode, Name: m.Name, GenericName: m.GenericName,
		LaboratoryID: valueInt64(m.LaboratoryID), Form: m.Form, Strength: m.Strength,
		PackSize: m.PackSize, Unit: m.Unit, DispenseCategory: farmacia.DispenseCategory(m.DispenseCategory),
		RegistroSanitario: m.RegistroSanitario, MinStock: m.MinStock, IsActive: m.IsActive,
	}
}

// SaveProduct inserts or updates a product keyed by its code, and returns the
// stored row including its id.
func (s *Store) SaveProduct(p farmacia.Product) (farmacia.Product, error) {
	validated, err := farmacia.NewProduct(p)
	if err != nil {
		return farmacia.Product{}, err
	}
	if validated.ID == 0 {
		var existing productModel
		err := s.db.Where("code = ?", validated.Code).First(&existing).Error
		switch {
		case err == nil:
			validated.ID = existing.ID
		case errors.Is(err, gorm.ErrRecordNotFound):
		default:
			return farmacia.Product{}, err
		}
	}
	m := productToModel(validated)
	if err := s.db.Save(&m).Error; err != nil {
		return farmacia.Product{}, err
	}
	return productFromModel(m), nil
}

// DeleteProduct removes the product with the given code. It fails when the
// product is still referenced by lots or purchase lines.
func (s *Store) DeleteProduct(code string) error {
	res := s.db.Where("code = ?", code).Delete(&productModel{})
	if res.Error != nil {
		return fmt.Errorf("delete product %q: %w", code, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("delete product %q: %w", code, ErrNotFound)
	}
	return nil
}

// Product returns one product by id or ErrNotFound.
func (s *Store) Product(id int64) (farmacia.Product, error) {
	var m productModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Product{}, fmt.Errorf("product %d: %w", id, ErrNotFound)
		}
		return farmacia.Product{}, err
	}
	return productFromModel(m), nil
}

// ProductByCode returns one product by code or ErrNotFound.
func (s *Store) ProductByCode(code string) (farmacia.Product, error) {
	var m productModel
	if err := s.db.First(&m, "code = ?", code).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Product{}, fmt.Errorf("product %q: %w", code, ErrNotFound)
		}
		return farmacia.Product{}, err
	}
	return productFromModel(m), nil
}

// Products returns every product ordered by name and then code.
func (s *Store) Products() ([]farmacia.Product, error) {
	var models []productModel
	if err := s.db.Order("name, code").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.Product, 0, len(models))
	for _, m := range models {
		out = append(out, productFromModel(m))
	}
	return out, nil
}

func priceToModel(p farmacia.Price) productPriceModel {
	return productPriceModel{
		ID: p.ID, ProductID: p.ProductID, PriceCents: p.PriceCents,
		ValidFrom: formatTimestamp(p.ValidFrom),
	}
}

func priceFromModel(m productPriceModel) (farmacia.Price, error) {
	validFrom, err := parseTimestamp(m.ValidFrom)
	if err != nil {
		return farmacia.Price{}, err
	}
	return farmacia.Price{ID: m.ID, ProductID: m.ProductID, PriceCents: m.PriceCents, ValidFrom: validFrom}, nil
}

// AddPrice appends one row to a product's price history.
func (s *Store) AddPrice(p farmacia.Price) (farmacia.Price, error) {
	validated, err := farmacia.NewPrice(p)
	if err != nil {
		return farmacia.Price{}, err
	}
	m := priceToModel(validated)
	if err := s.db.Create(&m).Error; err != nil {
		return farmacia.Price{}, err
	}
	return priceFromModel(m)
}

// PriceHistory returns every price of a product ordered by valid_from.
func (s *Store) PriceHistory(productID int64) ([]farmacia.Price, error) {
	var models []productPriceModel
	if err := s.db.Where("product_id = ?", productID).Order("valid_from, id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.Price, 0, len(models))
	for _, m := range models {
		p, err := priceFromModel(m)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// Prices returns every price history row ordered by product and valid_from.
func (s *Store) Prices() ([]farmacia.Price, error) {
	var models []productPriceModel
	if err := s.db.Order("product_id, valid_from, id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.Price, 0, len(models))
	for _, m := range models {
		p, err := priceFromModel(m)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// CurrentPrice returns the latest price of a product or ErrNotFound.
func (s *Store) CurrentPrice(productID int64) (farmacia.Price, error) {
	var m productPriceModel
	if err := s.db.Where("product_id = ?", productID).Order("valid_from DESC, id DESC").First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Price{}, fmt.Errorf("price for product %d: %w", productID, ErrNotFound)
		}
		return farmacia.Price{}, err
	}
	return priceFromModel(m)
}
