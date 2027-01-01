package storage

import (
	"errors"
	"fmt"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

func pointOfSaleToModel(p farmacia.PointOfSale) pointOfSaleModel {
	return pointOfSaleModel{
		ID: p.ID, BranchID: p.BranchID, Code: p.Code, Name: p.Name, IsActive: p.IsActive,
	}
}

func pointOfSaleFromModel(m pointOfSaleModel) farmacia.PointOfSale {
	return farmacia.PointOfSale{
		ID: m.ID, BranchID: m.BranchID, Code: m.Code, Name: m.Name, IsActive: m.IsActive,
	}
}

// SavePointOfSale inserts or updates a till keyed by id, or by branch and code
// when no id is given.
func (s *Store) SavePointOfSale(p farmacia.PointOfSale) (farmacia.PointOfSale, error) {
	validated, err := farmacia.NewPointOfSale(p)
	if err != nil {
		return farmacia.PointOfSale{}, err
	}
	if validated.ID == 0 {
		var existing pointOfSaleModel
		err := s.db.Where("branch_id = ? AND code = ?", validated.BranchID, validated.Code).
			First(&existing).Error
		switch {
		case err == nil:
			validated.ID = existing.ID
		case errors.Is(err, gorm.ErrRecordNotFound):
		default:
			return farmacia.PointOfSale{}, err
		}
	}
	m := pointOfSaleToModel(validated)
	if err := s.db.Save(&m).Error; err != nil {
		return farmacia.PointOfSale{}, err
	}
	return pointOfSaleFromModel(m), nil
}

// PointOfSale returns one till by id or ErrNotFound.
func (s *Store) PointOfSale(id int64) (farmacia.PointOfSale, error) {
	var m pointOfSaleModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.PointOfSale{}, fmt.Errorf("point of sale %d: %w", id, ErrNotFound)
		}
		return farmacia.PointOfSale{}, err
	}
	return pointOfSaleFromModel(m), nil
}

// PointsOfSale returns every till ordered by branch and code.
func (s *Store) PointsOfSale() ([]farmacia.PointOfSale, error) {
	var models []pointOfSaleModel
	if err := s.db.Order("branch_id, code, id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.PointOfSale, 0, len(models))
	for _, m := range models {
		out = append(out, pointOfSaleFromModel(m))
	}
	return out, nil
}

// PointsOfSaleByBranch returns the tills of one branch ordered by code.
func (s *Store) PointsOfSaleByBranch(branchID int64) ([]farmacia.PointOfSale, error) {
	var models []pointOfSaleModel
	if err := s.db.Where("branch_id = ?", branchID).Order("code, id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.PointOfSale, 0, len(models))
	for _, m := range models {
		out = append(out, pointOfSaleFromModel(m))
	}
	return out, nil
}

// DeletePointOfSale removes a till that no session or sale references.
func (s *Store) DeletePointOfSale(id int64) error {
	res := s.db.Where("id = ?", id).Delete(&pointOfSaleModel{})
	if res.Error != nil {
		return fmt.Errorf("delete point of sale %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("delete point of sale %d: %w", id, ErrNotFound)
	}
	return nil
}

func customerToModel(c farmacia.Customer) customerModel {
	return customerModel{
		ID: c.ID, Name: c.Name, DocType: string(c.DocType), DocNumber: c.DocNumber,
		BirthDate: formatDay(c.BirthDate), Phone: c.Phone, Address: c.Address, Notes: c.Notes,
	}
}

func customerFromModel(m customerModel) (farmacia.Customer, error) {
	birthDate, err := parseDay(m.BirthDate)
	if err != nil {
		return farmacia.Customer{}, err
	}
	return farmacia.Customer{
		ID: m.ID, Name: m.Name, DocType: farmacia.CustomerDocType(m.DocType),
		DocNumber: m.DocNumber, BirthDate: birthDate, Phone: m.Phone,
		Address: m.Address, Notes: m.Notes,
	}, nil
}

// SaveCustomer inserts or updates a customer keyed by id, or by document type
// and number when no id is given.
func (s *Store) SaveCustomer(c farmacia.Customer) (farmacia.Customer, error) {
	validated, err := farmacia.NewCustomer(c)
	if err != nil {
		return farmacia.Customer{}, err
	}
	if validated.ID == 0 {
		var existing customerModel
		err := s.db.Where("doc_type = ? AND doc_number = ?", validated.DocType, validated.DocNumber).
			First(&existing).Error
		switch {
		case err == nil:
			validated.ID = existing.ID
		case errors.Is(err, gorm.ErrRecordNotFound):
		default:
			return farmacia.Customer{}, err
		}
	}
	m := customerToModel(validated)
	if err := s.db.Save(&m).Error; err != nil {
		return farmacia.Customer{}, err
	}
	return customerFromModel(m)
}

// Customer returns one customer by id or ErrNotFound.
func (s *Store) Customer(id int64) (farmacia.Customer, error) {
	var m customerModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Customer{}, fmt.Errorf("customer %d: %w", id, ErrNotFound)
		}
		return farmacia.Customer{}, err
	}
	return customerFromModel(m)
}

// CustomerByDoc returns one customer by document type and number or ErrNotFound.
func (s *Store) CustomerByDoc(docType farmacia.CustomerDocType, docNumber string) (farmacia.Customer, error) {
	var m customerModel
	if err := s.db.Where("doc_type = ? AND doc_number = ?", docType, docNumber).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Customer{}, fmt.Errorf("customer %s %s: %w", docType, docNumber, ErrNotFound)
		}
		return farmacia.Customer{}, err
	}
	return customerFromModel(m)
}

// Customers returns every customer ordered by name and id.
func (s *Store) Customers() ([]farmacia.Customer, error) {
	var models []customerModel
	if err := s.db.Order("name, id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.Customer, 0, len(models))
	for _, m := range models {
		c, err := customerFromModel(m)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// DeleteCustomer removes a customer that no sale references.
func (s *Store) DeleteCustomer(id int64) error {
	res := s.db.Where("id = ?", id).Delete(&customerModel{})
	if res.Error != nil {
		return fmt.Errorf("delete customer %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("delete customer %d: %w", id, ErrNotFound)
	}
	return nil
}
