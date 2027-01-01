package storage

import (
	"errors"
	"fmt"
	"strings"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

// ErrPolicyCustomerMismatch is returned when a coverage policy belongs to a
// different customer than the sale.
var ErrPolicyCustomerMismatch = errors.New("policy does not belong to the sale customer")

type stage3SalePlan struct {
	prescription       *farmacia.Prescription
	requiredProducts   map[int64]bool
	itemAdditions      map[int64]int
	retainPrescription bool
	coverage           *farmacia.SaleCoverage
}

// prepareStage3Sale validates prescription rules and coverage against the
// sale before lots are allocated or anything is written. It mutates sale only
// by filling in the coverage split and appending the coverage payment.
func prepareStage3Sale(tx *gorm.DB, sale *farmacia.Sale) (*stage3SalePlan, error) {
	plan := &stage3SalePlan{
		requiredProducts: make(map[int64]bool),
		itemAdditions:    make(map[int64]int),
	}
	if len(sale.Lines) == 0 {
		return plan, nil
	}

	productIDs := make([]int64, 0, len(sale.Lines))
	seen := make(map[int64]bool, len(sale.Lines))
	for _, line := range sale.Lines {
		if line.ProductID <= 0 || seen[line.ProductID] {
			continue
		}
		seen[line.ProductID] = true
		productIDs = append(productIDs, line.ProductID)
	}
	products := make(map[int64]productModel, len(productIDs))
	if len(productIDs) > 0 {
		var models []productModel
		if err := tx.Where("id IN ?", productIDs).Find(&models).Error; err != nil {
			return nil, err
		}
		for _, m := range models {
			products[m.ID] = m
		}
		for _, id := range productIDs {
			if _, ok := products[id]; !ok {
				return nil, fmt.Errorf("product %d: %w", id, ErrNotFound)
			}
		}
	}

	if sale.PrescriptionID < 0 {
		return nil, fmt.Errorf("prescription %d: %w", sale.PrescriptionID, ErrNotFound)
	}
	var prescription *farmacia.Prescription
	if sale.PrescriptionID > 0 {
		var pm prescriptionModel
		if err := tx.First(&pm, "id = ?", sale.PrescriptionID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("prescription %d: %w", sale.PrescriptionID, ErrNotFound)
			}
			return nil, err
		}
		p, err := prescriptionWithItemsDB(tx, pm)
		if err != nil {
			return nil, err
		}
		prescription = &p
		plan.prescription = prescription
	}

	for _, line := range sale.Lines {
		if line.ProductID <= 0 {
			continue
		}
		product := products[line.ProductID]
		category := farmacia.DispenseCategory(product.DispenseCategory)
		rule, err := farmacia.DispenseRule(category)
		if err != nil {
			return nil, err
		}
		if !rule.Required {
			continue
		}
		plan.requiredProducts[line.ProductID] = true
		if sale.PrescriptionID <= 0 || prescription == nil {
			return nil, farmacia.ErrPrescriptionRequired
		}
		if _, err := farmacia.ValidateDispense(category, prescription, sale.SoldAt); err != nil {
			return nil, err
		}
		if rule.Retained || prescription.Kind.RequiresRetention() {
			plan.retainPrescription = true
		}
		if line.Quantity <= 0 {
			// Let PrepareSale report the invalid quantity.
			continue
		}
		itemIndex, item := findPrescriptionItem(prescription.Items, line.ProductID, product.Name)
		if itemIndex < 0 {
			return nil, fmt.Errorf("%w: product %d in prescription %d",
				farmacia.ErrPrescriptionItemNotFound, line.ProductID, prescription.ID)
		}
		key := item.ID
		if key == 0 {
			key = -int64(itemIndex + 1)
		}
		plan.itemAdditions[key] += line.Quantity
		if item.QuantityDispensed+plan.itemAdditions[key] > item.QuantityPrescribed {
			return nil, fmt.Errorf("%w: product %d, dispensing %d, %d already dispensed of %d prescribed",
				farmacia.ErrDispenseExceedsPrescribed, line.ProductID,
				plan.itemAdditions[key], item.QuantityDispensed, item.QuantityPrescribed)
		}
	}

	if sale.Coverage != nil {
		c := *sale.Coverage
		if c.PolicyID <= 0 {
			return nil, farmacia.ErrPolicyRequired
		}
		var pm patientPolicyModel
		if err := tx.First(&pm, "id = ?", c.PolicyID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("patient policy %d: %w", c.PolicyID, ErrNotFound)
			}
			return nil, err
		}
		policy, err := patientPolicyFromModel(pm)
		if err != nil {
			return nil, err
		}
		if !policy.ValidOn(sale.SoldAt) {
			return nil, farmacia.ErrPolicyNotValid
		}
		if sale.CustomerID <= 0 {
			return nil, fmt.Errorf("%w: coverage needs the sale customer that owns policy %d",
				ErrPolicyCustomerMismatch, policy.ID)
		}
		if policy.CustomerID != sale.CustomerID {
			return nil, fmt.Errorf("%w: policy %d belongs to customer %d, sale customer %d",
				ErrPolicyCustomerMismatch, policy.ID, policy.CustomerID, sale.CustomerID)
		}
		total := farmacia.SaleRequestTotalCents(*sale)
		switch {
		case c.CoveredCents == 0 && c.CopayCents == 0:
			covered, copay, err := farmacia.CoverageSplit(total, policy.CoveragePercent)
			if err != nil {
				return nil, err
			}
			c.CoveredCents, c.CopayCents = covered, copay
		case c.CopayCents == 0:
			if c.CoveredCents < 0 || c.CoveredCents > total {
				return nil, farmacia.ErrCoverageExceedsTotal
			}
			c.CopayCents = total - c.CoveredCents
		case c.CoveredCents == 0:
			if c.CopayCents < 0 || c.CopayCents > total {
				return nil, farmacia.ErrCoverageExceedsTotal
			}
			c.CoveredCents = total - c.CopayCents
		default:
			if c.CoveredCents < 0 || c.CopayCents < 0 || c.CoveredCents+c.CopayCents > total {
				return nil, farmacia.ErrCoverageExceedsTotal
			}
			if c.CoveredCents+c.CopayCents != total {
				return nil, farmacia.ErrCoverageMismatch
			}
		}
		if c.CoveredCents > 0 && c.CoveredCents+c.CopayCents != total {
			return nil, farmacia.ErrCoverageMismatch
		}
		var coveragePaid int64
		for _, payment := range sale.Payments {
			if payment.Method == farmacia.PaymentCoverage {
				coveragePaid += payment.AmountCents
			}
		}
		if coveragePaid == 0 && c.CoveredCents > 0 {
			sale.Payments = append(sale.Payments, farmacia.Payment{
				Method: farmacia.PaymentCoverage, AmountCents: c.CoveredCents,
				Reference: c.AuthorizationNumber,
			})
		} else if coveragePaid != c.CoveredCents {
			return nil, farmacia.ErrCoveragePaymentMismatch
		}
		sale.Coverage = &c
		plan.coverage = &c
	}
	return plan, nil
}

func findPrescriptionItem(items []farmacia.PrescriptionItem, productID int64, productName string) (int, farmacia.PrescriptionItem) {
	for i, item := range items {
		if item.ProductID == productID {
			return i, item
		}
	}
	for i, item := range items {
		if item.ProductID == 0 && strings.EqualFold(strings.TrimSpace(item.PrescribedName), strings.TrimSpace(productName)) {
			return i, item
		}
	}
	return -1, farmacia.PrescriptionItem{}
}
