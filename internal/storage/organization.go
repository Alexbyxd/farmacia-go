package storage

import (
	"errors"
	"fmt"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

func branchToModel(b farmacia.Branch) branchModel {
	return branchModel{
		ID: b.ID, Code: b.Code, Name: b.Name, Address: b.Address, Phone: b.Phone, IsActive: b.IsActive,
	}
}

func branchFromModel(m branchModel) farmacia.Branch {
	return farmacia.Branch{
		ID: m.ID, Code: m.Code, Name: m.Name, Address: m.Address, Phone: m.Phone, IsActive: m.IsActive,
	}
}

// SaveBranch inserts or updates a branch and returns the stored row.
func (s *Store) SaveBranch(b farmacia.Branch) (farmacia.Branch, error) {
	validated, err := farmacia.NewBranch(b)
	if err != nil {
		return farmacia.Branch{}, err
	}
	m := branchToModel(validated)
	if err := s.db.Save(&m).Error; err != nil {
		return farmacia.Branch{}, err
	}
	return branchFromModel(m), nil
}

// Branch returns one branch or ErrNotFound.
func (s *Store) Branch(id int64) (farmacia.Branch, error) {
	var m branchModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Branch{}, fmt.Errorf("branch %d: %w", id, ErrNotFound)
		}
		return farmacia.Branch{}, err
	}
	return branchFromModel(m), nil
}

// Branches returns every branch ordered by code.
func (s *Store) Branches() ([]farmacia.Branch, error) {
	var models []branchModel
	if err := s.db.Order("code").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.Branch, 0, len(models))
	for _, m := range models {
		out = append(out, branchFromModel(m))
	}
	return out, nil
}

func userToModel(u farmacia.User) userModel {
	return userModel{
		ID: u.ID, Name: u.Name, Role: string(u.Role), LicenseNumber: u.LicenseNumber, IsActive: u.IsActive,
	}
}

func userFromModel(m userModel) farmacia.User {
	return farmacia.User{
		ID: m.ID, Name: m.Name, Role: farmacia.Role(m.Role), LicenseNumber: m.LicenseNumber, IsActive: m.IsActive,
	}
}

// SaveUser inserts or updates a user and returns the stored row.
func (s *Store) SaveUser(u farmacia.User) (farmacia.User, error) {
	validated, err := farmacia.NewUser(u)
	if err != nil {
		return farmacia.User{}, err
	}
	m := userToModel(validated)
	if err := s.db.Save(&m).Error; err != nil {
		return farmacia.User{}, err
	}
	return userFromModel(m), nil
}

// User returns one user or ErrNotFound.
func (s *Store) User(id int64) (farmacia.User, error) {
	var m userModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.User{}, fmt.Errorf("user %d: %w", id, ErrNotFound)
		}
		return farmacia.User{}, err
	}
	return userFromModel(m), nil
}

// Users returns every user ordered by name and id.
func (s *Store) Users() ([]farmacia.User, error) {
	var models []userModel
	if err := s.db.Order("name, id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.User, 0, len(models))
	for _, m := range models {
		out = append(out, userFromModel(m))
	}
	return out, nil
}

func laboratoryToModel(l farmacia.Laboratory) laboratoryModel {
	return laboratoryModel{ID: l.ID, Name: l.Name}
}

func laboratoryFromModel(m laboratoryModel) farmacia.Laboratory {
	return farmacia.Laboratory{ID: m.ID, Name: m.Name}
}

// SaveLaboratory inserts or updates a laboratory.
func (s *Store) SaveLaboratory(l farmacia.Laboratory) (farmacia.Laboratory, error) {
	validated, err := farmacia.NewLaboratory(l)
	if err != nil {
		return farmacia.Laboratory{}, err
	}
	m := laboratoryToModel(validated)
	if err := s.db.Save(&m).Error; err != nil {
		return farmacia.Laboratory{}, err
	}
	return laboratoryFromModel(m), nil
}

// Laboratory returns one laboratory or ErrNotFound.
func (s *Store) Laboratory(id int64) (farmacia.Laboratory, error) {
	var m laboratoryModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Laboratory{}, fmt.Errorf("laboratory %d: %w", id, ErrNotFound)
		}
		return farmacia.Laboratory{}, err
	}
	return laboratoryFromModel(m), nil
}

// Laboratories returns every laboratory ordered by name.
func (s *Store) Laboratories() ([]farmacia.Laboratory, error) {
	var models []laboratoryModel
	if err := s.db.Order("name").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.Laboratory, 0, len(models))
	for _, m := range models {
		out = append(out, laboratoryFromModel(m))
	}
	return out, nil
}

func supplierToModel(sp farmacia.Supplier) supplierModel {
	return supplierModel{
		ID: sp.ID, Name: sp.Name, TaxID: sp.TaxID, Phone: sp.Phone,
		Email: sp.Email, Address: sp.Address, IsActive: sp.IsActive,
	}
}

func supplierFromModel(m supplierModel) farmacia.Supplier {
	return farmacia.Supplier{
		ID: m.ID, Name: m.Name, TaxID: m.TaxID, Phone: m.Phone,
		Email: m.Email, Address: m.Address, IsActive: m.IsActive,
	}
}

// SaveSupplier inserts or updates a supplier.
func (s *Store) SaveSupplier(sp farmacia.Supplier) (farmacia.Supplier, error) {
	validated, err := farmacia.NewSupplier(sp)
	if err != nil {
		return farmacia.Supplier{}, err
	}
	m := supplierToModel(validated)
	if err := s.db.Save(&m).Error; err != nil {
		return farmacia.Supplier{}, err
	}
	return supplierFromModel(m), nil
}

// Supplier returns one supplier or ErrNotFound.
func (s *Store) Supplier(id int64) (farmacia.Supplier, error) {
	var m supplierModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Supplier{}, fmt.Errorf("supplier %d: %w", id, ErrNotFound)
		}
		return farmacia.Supplier{}, err
	}
	return supplierFromModel(m), nil
}

// Suppliers returns every supplier ordered by name.
func (s *Store) Suppliers() ([]farmacia.Supplier, error) {
	var models []supplierModel
	if err := s.db.Order("name").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.Supplier, 0, len(models))
	for _, m := range models {
		out = append(out, supplierFromModel(m))
	}
	return out, nil
}

func auditToModel(e farmacia.AuditEntry) auditLogModel {
	return auditLogModel{
		ID: e.ID, At: formatTimestamp(e.At), UserID: int64Ptr(e.UserID),
		Entity: e.Entity, EntityID: e.EntityID, Action: e.Action, Reason: e.Reason,
	}
}

func auditFromModel(m auditLogModel) (farmacia.AuditEntry, error) {
	at, err := parseTimestamp(m.At)
	if err != nil {
		return farmacia.AuditEntry{}, err
	}
	return farmacia.AuditEntry{
		ID: m.ID, At: at, UserID: valueInt64(m.UserID),
		Entity: m.Entity, EntityID: m.EntityID, Action: m.Action, Reason: m.Reason,
	}, nil
}

// RecordAudit appends one audit log row.
func (s *Store) RecordAudit(e farmacia.AuditEntry) (farmacia.AuditEntry, error) {
	validated, err := farmacia.NewAuditEntry(e)
	if err != nil {
		return farmacia.AuditEntry{}, err
	}
	m := auditToModel(validated)
	if err := s.db.Create(&m).Error; err != nil {
		return farmacia.AuditEntry{}, err
	}
	return auditFromModel(m)
}

// AuditLog returns every audit row ordered by time and id.
func (s *Store) AuditLog() ([]farmacia.AuditEntry, error) {
	var models []auditLogModel
	if err := s.db.Order("at, id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.AuditEntry, 0, len(models))
	for _, m := range models {
		entry, err := auditFromModel(m)
		if err != nil {
			return nil, err
		}
		out = append(out, entry)
	}
	return out, nil
}
