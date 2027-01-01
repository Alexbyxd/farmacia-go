package storage

import (
	"errors"
	"fmt"
	"time"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

func prescriptionToModel(p farmacia.Prescription) prescriptionModel {
	return prescriptionModel{
		ID: p.ID, CustomerID: int64Ptr(p.CustomerID), PrescriberID: p.PrescriberID,
		Kind: string(p.Kind), IssuedOn: formatDay(p.IssuedOn), ValidUntil: formatDay(p.ValidUntil),
		Retained: p.Retained, RecetarioNumber: p.RecetarioNumber, Folio: p.Folio,
		PatientDoc: p.PatientDoc, PatientAddress: p.PatientAddress, PatientPhone: p.PatientPhone,
		Notes: p.Notes,
	}
}

func prescriptionFromModel(m prescriptionModel) (farmacia.Prescription, error) {
	issued, err := parseDay(m.IssuedOn)
	if err != nil {
		return farmacia.Prescription{}, err
	}
	validUntil, err := parseDay(m.ValidUntil)
	if err != nil {
		return farmacia.Prescription{}, err
	}
	return farmacia.Prescription{
		ID: m.ID, CustomerID: valueInt64(m.CustomerID), PrescriberID: m.PrescriberID,
		Kind: farmacia.PrescriptionKind(m.Kind), IssuedOn: issued, ValidUntil: validUntil,
		Retained: m.Retained, RecetarioNumber: m.RecetarioNumber, Folio: m.Folio,
		PatientDoc: m.PatientDoc, PatientAddress: m.PatientAddress, PatientPhone: m.PatientPhone,
		Notes: m.Notes,
	}, nil
}

func prescriptionItemToModel(prescriptionID int64, item farmacia.PrescriptionItem) prescriptionItemModel {
	return prescriptionItemModel{
		ID: item.ID, PrescriptionID: prescriptionID, ProductID: int64Ptr(item.ProductID),
		PrescribedName: item.PrescribedName, QuantityPrescribed: item.QuantityPrescribed,
		QuantityDispensed: item.QuantityDispensed, Instructions: item.Instructions,
	}
}

func prescriptionItemFromModel(m prescriptionItemModel) farmacia.PrescriptionItem {
	return farmacia.PrescriptionItem{
		ID: m.ID, PrescriptionID: m.PrescriptionID, ProductID: valueInt64(m.ProductID),
		PrescribedName: m.PrescribedName, QuantityPrescribed: m.QuantityPrescribed,
		QuantityDispensed: m.QuantityDispensed, Instructions: m.Instructions,
	}
}

// CreatePrescription stores a prescription and its items in one transaction.
func (s *Store) CreatePrescription(p farmacia.Prescription) (farmacia.Prescription, error) {
	validated, err := farmacia.NewPrescription(p)
	if err != nil {
		return farmacia.Prescription{}, err
	}
	var result farmacia.Prescription
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var prescriber prescriberModel
		if err := tx.First(&prescriber, "id = ?", validated.PrescriberID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("prescriber %d: %w", validated.PrescriberID, ErrNotFound)
			}
			return err
		}
		if validated.CustomerID > 0 {
			var customer customerModel
			if err := tx.First(&customer, "id = ?", validated.CustomerID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("customer %d: %w", validated.CustomerID, ErrNotFound)
				}
				return err
			}
		}
		m := prescriptionToModel(validated)
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
		stored, err := prescriptionFromModel(m)
		if err != nil {
			return err
		}
		stored.Items = make([]farmacia.PrescriptionItem, len(validated.Items))
		for i, item := range validated.Items {
			im := prescriptionItemToModel(m.ID, item)
			if err := tx.Create(&im).Error; err != nil {
				return err
			}
			item.ID = im.ID
			item.PrescriptionID = m.ID
			stored.Items[i] = item
		}
		result = stored
		return nil
	})
	if err != nil {
		return farmacia.Prescription{}, err
	}
	return result, nil
}

// Prescription returns one prescription with its items or ErrNotFound.
func (s *Store) Prescription(id int64) (farmacia.Prescription, error) {
	var m prescriptionModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Prescription{}, fmt.Errorf("prescription %d: %w", id, ErrNotFound)
		}
		return farmacia.Prescription{}, err
	}
	return s.prescriptionWithItems(m)
}

func (s *Store) prescriptionWithItems(m prescriptionModel) (farmacia.Prescription, error) {
	return prescriptionWithItemsDB(s.db, m)
}

func prescriptionWithItemsDB(db *gorm.DB, m prescriptionModel) (farmacia.Prescription, error) {
	p, err := prescriptionFromModel(m)
	if err != nil {
		return farmacia.Prescription{}, err
	}
	var itemModels []prescriptionItemModel
	if err := db.Where("prescription_id = ?", m.ID).Order("id").Find(&itemModels).Error; err != nil {
		return farmacia.Prescription{}, err
	}
	p.Items = make([]farmacia.PrescriptionItem, 0, len(itemModels))
	for _, im := range itemModels {
		p.Items = append(p.Items, prescriptionItemFromModel(im))
	}
	return p, nil
}

// Prescriptions returns every prescription with its items ordered by id.
func (s *Store) Prescriptions() ([]farmacia.Prescription, error) {
	var models []prescriptionModel
	if err := s.db.Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.Prescription, 0, len(models))
	for _, m := range models {
		p, err := s.prescriptionWithItems(m)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func dispensingFromModel(m dispensingModel) (farmacia.Dispensing, error) {
	at, err := parseTimestamp(m.At)
	if err != nil {
		return farmacia.Dispensing{}, err
	}
	return farmacia.Dispensing{
		ID: m.ID, PrescriptionID: m.PrescriptionID, SaleID: m.SaleID,
		ProductID: m.ProductID, LotID: m.LotID, Quantity: m.Quantity,
		Folio: m.Folio, DispensedBy: valueInt64(m.DispensedBy), At: at,
	}, nil
}

func dispensingsFromModels(models []dispensingModel) ([]farmacia.Dispensing, error) {
	out := make([]farmacia.Dispensing, 0, len(models))
	for _, m := range models {
		d, err := dispensingFromModel(m)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// Dispensings returns the whole controlled-drugs book ordered by time and id.
func (s *Store) Dispensings() ([]farmacia.Dispensing, error) {
	var models []dispensingModel
	if err := s.db.Order("at, id").Find(&models).Error; err != nil {
		return nil, err
	}
	return dispensingsFromModels(models)
}

// DispensingsByPrescription returns a prescription's dispensings.
func (s *Store) DispensingsByPrescription(prescriptionID int64) ([]farmacia.Dispensing, error) {
	var models []dispensingModel
	if err := s.db.Where("prescription_id = ?", prescriptionID).Order("at, id").Find(&models).Error; err != nil {
		return nil, err
	}
	return dispensingsFromModels(models)
}

// DispensingsBySale returns a sale's dispensings.
func (s *Store) DispensingsBySale(saleID int64) ([]farmacia.Dispensing, error) {
	var models []dispensingModel
	if err := s.db.Where("sale_id = ?", saleID).Order("at, id").Find(&models).Error; err != nil {
		return nil, err
	}
	return dispensingsFromModels(models)
}

// DispensingsByKind returns every dispensing whose prescription has the given
// kind.
func (s *Store) DispensingsByKind(kind farmacia.PrescriptionKind) ([]farmacia.Dispensing, error) {
	return s.dispensingsByDateAndKind(time.Time{}, time.Time{}, kind)
}

// DispensingsByDate returns dispensings between from and to, inclusive by day.
// A zero bound leaves that side open.
func (s *Store) DispensingsByDate(from, to time.Time) ([]farmacia.Dispensing, error) {
	return s.dispensingsByDateAndKind(from, to, "")
}

// DispensingsByDateAndKind returns dispensings in a date range filtered by
// prescription kind. A zero date bound leaves that side open and an empty kind
// includes every kind.
func (s *Store) DispensingsByDateAndKind(from, to time.Time, kind farmacia.PrescriptionKind) ([]farmacia.Dispensing, error) {
	return s.dispensingsByDateAndKind(from, to, kind)
}

func (s *Store) dispensingsByDateAndKind(from, to time.Time, kind farmacia.PrescriptionKind) ([]farmacia.Dispensing, error) {
	query := s.db.Table("dispensings").
		Select("dispensings.*").
		Joins("JOIN prescriptions ON prescriptions.id = dispensings.prescription_id")
	if kind != "" {
		if _, err := farmacia.ParsePrescriptionKind(string(kind)); err != nil {
			return nil, err
		}
		query = query.Where("prescriptions.kind = ?", string(kind))
	}
	if !from.IsZero() {
		query = query.Where("dispensings.at >= ?", formatTimestamp(stage3Day(from)))
	}
	if !to.IsZero() {
		query = query.Where("dispensings.at < ?", formatTimestamp(stage3Day(to).AddDate(0, 0, 1)))
	}
	var models []dispensingModel
	if err := query.Order("dispensings.at, dispensings.id").Find(&models).Error; err != nil {
		return nil, err
	}
	return dispensingsFromModels(models)
}

func stage3Day(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func saleCoverageFromModel(m saleCoverageModel) farmacia.SaleCoverage {
	return farmacia.SaleCoverage{
		ID: m.ID, SaleID: m.SaleID, PolicyID: m.PolicyID,
		CoveredCents: m.CoveredCents, CopayCents: m.CopayCents,
		AuthorizationNumber: m.AuthorizationNumber,
	}
}

// SaleCoverages returns every coverage row ordered by id.
func (s *Store) SaleCoverages() ([]farmacia.SaleCoverage, error) {
	var models []saleCoverageModel
	if err := s.db.Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.SaleCoverage, 0, len(models))
	for _, m := range models {
		out = append(out, saleCoverageFromModel(m))
	}
	return out, nil
}

// SaleCoveragesBySale returns the coverage rows applied to one sale.
func (s *Store) SaleCoveragesBySale(saleID int64) ([]farmacia.SaleCoverage, error) {
	var models []saleCoverageModel
	if err := s.db.Where("sale_id = ?", saleID).Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.SaleCoverage, 0, len(models))
	for _, m := range models {
		out = append(out, saleCoverageFromModel(m))
	}
	return out, nil
}

// SaleCoverage returns the first coverage row of a sale or ErrNotFound.
func (s *Store) SaleCoverage(saleID int64) (farmacia.SaleCoverage, error) {
	var m saleCoverageModel
	if err := s.db.Where("sale_id = ?", saleID).Order("id").First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.SaleCoverage{}, fmt.Errorf("coverage for sale %d: %w", saleID, ErrNotFound)
		}
		return farmacia.SaleCoverage{}, err
	}
	return saleCoverageFromModel(m), nil
}
