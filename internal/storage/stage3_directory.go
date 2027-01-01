package storage

import (
	"errors"
	"fmt"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

func prescriberToModel(p farmacia.Prescriber) prescriberModel {
	return prescriberModel{
		ID: p.ID, Name: p.Name, LicenseNumber: p.LicenseNumber,
		Specialty: p.Specialty, IsActive: p.IsActive,
	}
}

func prescriberFromModel(m prescriberModel) farmacia.Prescriber {
	return farmacia.Prescriber{
		ID: m.ID, Name: m.Name, LicenseNumber: m.LicenseNumber,
		Specialty: m.Specialty, IsActive: m.IsActive,
	}
}

// SavePrescriber inserts or updates a prescriber.
func (s *Store) SavePrescriber(p farmacia.Prescriber) (farmacia.Prescriber, error) {
	validated, err := farmacia.NewPrescriber(p)
	if err != nil {
		return farmacia.Prescriber{}, err
	}
	m := prescriberToModel(validated)
	if err := s.db.Save(&m).Error; err != nil {
		return farmacia.Prescriber{}, err
	}
	return prescriberFromModel(m), nil
}

// Prescriber returns one prescriber by id or ErrNotFound.
func (s *Store) Prescriber(id int64) (farmacia.Prescriber, error) {
	var m prescriberModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Prescriber{}, fmt.Errorf("prescriber %d: %w", id, ErrNotFound)
		}
		return farmacia.Prescriber{}, err
	}
	return prescriberFromModel(m), nil
}

// Prescribers returns every prescriber ordered by id.
func (s *Store) Prescribers() ([]farmacia.Prescriber, error) {
	var models []prescriberModel
	if err := s.db.Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.Prescriber, 0, len(models))
	for _, m := range models {
		out = append(out, prescriberFromModel(m))
	}
	return out, nil
}

// DeletePrescriber removes a prescriber that no prescription references.
func (s *Store) DeletePrescriber(id int64) error {
	res := s.db.Where("id = ?", id).Delete(&prescriberModel{})
	if res.Error != nil {
		return fmt.Errorf("delete prescriber %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("prescriber %d: %w", id, ErrNotFound)
	}
	return nil
}

func insurerToModel(i farmacia.Insurer) insurerModel {
	return insurerModel{ID: i.ID, Name: i.Name, Kind: string(i.Kind), IsActive: i.IsActive}
}

func insurerFromModel(m insurerModel) farmacia.Insurer {
	return farmacia.Insurer{
		ID: m.ID, Name: m.Name, Kind: farmacia.InsurerKind(m.Kind), IsActive: m.IsActive,
	}
}

// SaveInsurer inserts or updates an insurer.
func (s *Store) SaveInsurer(i farmacia.Insurer) (farmacia.Insurer, error) {
	validated, err := farmacia.NewInsurer(i)
	if err != nil {
		return farmacia.Insurer{}, err
	}
	m := insurerToModel(validated)
	if err := s.db.Save(&m).Error; err != nil {
		return farmacia.Insurer{}, err
	}
	return insurerFromModel(m), nil
}

// Insurer returns one insurer by id or ErrNotFound.
func (s *Store) Insurer(id int64) (farmacia.Insurer, error) {
	var m insurerModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Insurer{}, fmt.Errorf("insurer %d: %w", id, ErrNotFound)
		}
		return farmacia.Insurer{}, err
	}
	return insurerFromModel(m), nil
}

// Insurers returns every insurer ordered by name and id.
func (s *Store) Insurers() ([]farmacia.Insurer, error) {
	var models []insurerModel
	if err := s.db.Order("name, id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.Insurer, 0, len(models))
	for _, m := range models {
		out = append(out, insurerFromModel(m))
	}
	return out, nil
}

// DeleteInsurer removes an insurer that no patient policy references.
func (s *Store) DeleteInsurer(id int64) error {
	res := s.db.Where("id = ?", id).Delete(&insurerModel{})
	if res.Error != nil {
		return fmt.Errorf("delete insurer %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("insurer %d: %w", id, ErrNotFound)
	}
	return nil
}

func patientPolicyToModel(p farmacia.PatientPolicy) patientPolicyModel {
	return patientPolicyModel{
		ID: p.ID, CustomerID: p.CustomerID, InsurerID: p.InsurerID,
		AffiliateNumber: p.AffiliateNumber, CoveragePercent: p.CoveragePercent,
		ValidFrom: formatDay(p.ValidFrom), ValidTo: formatDay(p.ValidTo),
	}
}

func patientPolicyFromModel(m patientPolicyModel) (farmacia.PatientPolicy, error) {
	from, err := parseDay(m.ValidFrom)
	if err != nil {
		return farmacia.PatientPolicy{}, err
	}
	to, err := parseDay(m.ValidTo)
	if err != nil {
		return farmacia.PatientPolicy{}, err
	}
	return farmacia.PatientPolicy{
		ID: m.ID, CustomerID: m.CustomerID, InsurerID: m.InsurerID,
		AffiliateNumber: m.AffiliateNumber, CoveragePercent: m.CoveragePercent,
		ValidFrom: from, ValidTo: to,
	}, nil
}

// SavePatientPolicy inserts or updates a patient's policy.
func (s *Store) SavePatientPolicy(p farmacia.PatientPolicy) (farmacia.PatientPolicy, error) {
	validated, err := farmacia.NewPatientPolicy(p)
	if err != nil {
		return farmacia.PatientPolicy{}, err
	}
	m := patientPolicyToModel(validated)
	if err := s.db.Save(&m).Error; err != nil {
		return farmacia.PatientPolicy{}, err
	}
	return patientPolicyFromModel(m)
}

// PatientPolicy returns one policy by id or ErrNotFound.
func (s *Store) PatientPolicy(id int64) (farmacia.PatientPolicy, error) {
	var m patientPolicyModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.PatientPolicy{}, fmt.Errorf("patient policy %d: %w", id, ErrNotFound)
		}
		return farmacia.PatientPolicy{}, err
	}
	return patientPolicyFromModel(m)
}

// PatientPolicies returns every policy ordered by id.
func (s *Store) PatientPolicies() ([]farmacia.PatientPolicy, error) {
	var models []patientPolicyModel
	if err := s.db.Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.PatientPolicy, 0, len(models))
	for _, m := range models {
		p, err := patientPolicyFromModel(m)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// PatientPoliciesByCustomer returns a customer's policies ordered by id.
func (s *Store) PatientPoliciesByCustomer(customerID int64) ([]farmacia.PatientPolicy, error) {
	var models []patientPolicyModel
	if err := s.db.Where("customer_id = ?", customerID).Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.PatientPolicy, 0, len(models))
	for _, m := range models {
		p, err := patientPolicyFromModel(m)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}
