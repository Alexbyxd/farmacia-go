package storage

import (
	"errors"
	"fmt"
	"time"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

// ErrPointOfSaleBranchMismatch is returned when a sale names a till from a
// different branch.
var ErrPointOfSaleBranchMismatch = errors.New("point of sale does not belong to sale branch")

// ErrCashSessionPointOfSaleMismatch is returned when a sale's cash session
// belongs to another point of sale.
var ErrCashSessionPointOfSaleMismatch = errors.New("cash session belongs to another point of sale")

// ErrSaleBranchMismatch is returned when a return names a branch different
// from its sale's branch.
var ErrSaleBranchMismatch = errors.New("sale return branch does not match sale branch")

func saleToModel(s farmacia.Sale) saleModel {
	return saleModel{
		ID: s.ID, BranchID: s.BranchID, PointOfSaleID: s.PointOfSaleID,
		CashSessionID: s.CashSessionID, Number: s.Number, CustomerID: int64Ptr(s.CustomerID),
		UserID: int64Ptr(s.UserID), SoldAt: formatTimestamp(s.SoldAt),
		SubtotalCents: s.SubtotalCents, DiscountCents: s.DiscountCents, TotalCents: s.TotalCents,
		Status: string(s.Status), DocType: string(s.DocType), DocNumber: s.DocNumber,
		CustomerDocType: string(s.CustomerDocType), CustomerDocNumber: s.CustomerDocNumber,
		CustomerName: s.CustomerName,
	}
}

func saleFromModel(m saleModel) (farmacia.Sale, error) {
	soldAt, err := parseTimestamp(m.SoldAt)
	if err != nil {
		return farmacia.Sale{}, err
	}
	return farmacia.Sale{
		ID: m.ID, BranchID: m.BranchID, PointOfSaleID: m.PointOfSaleID,
		CashSessionID: m.CashSessionID, Number: m.Number, CustomerID: valueInt64(m.CustomerID),
		UserID: valueInt64(m.UserID), SoldAt: soldAt, SubtotalCents: m.SubtotalCents,
		DiscountCents: m.DiscountCents, TotalCents: m.TotalCents,
		Status: farmacia.SaleStatus(m.Status), DocType: farmacia.DocType(m.DocType),
		DocNumber: m.DocNumber, CustomerDocType: farmacia.CustomerDocType(m.CustomerDocType),
		CustomerDocNumber: m.CustomerDocNumber, CustomerName: m.CustomerName,
	}, nil
}

func saleLineToModel(l farmacia.SaleLine) saleLineModel {
	return saleLineModel{
		ID: l.ID, SaleID: l.SaleID, ProductID: l.ProductID, LotID: l.LotID,
		Quantity: l.Quantity, UnitPriceCents: l.UnitPriceCents,
		DiscountCents: l.DiscountCents, SubtotalCents: l.SubtotalCents,
	}
}

func saleLineFromModel(m saleLineModel) farmacia.SaleLine {
	return farmacia.SaleLine{
		ID: m.ID, SaleID: m.SaleID, ProductID: m.ProductID, LotID: m.LotID,
		Quantity: m.Quantity, UnitPriceCents: m.UnitPriceCents,
		DiscountCents: m.DiscountCents, SubtotalCents: m.SubtotalCents,
	}
}

func paymentToModel(p farmacia.Payment) paymentModel {
	return paymentModel{
		ID: p.ID, SaleID: p.SaleID, Method: string(p.Method),
		AmountCents: p.AmountCents, Reference: p.Reference,
	}
}

func paymentFromModel(m paymentModel) farmacia.Payment {
	return farmacia.Payment{
		ID: m.ID, SaleID: m.SaleID, Method: farmacia.PaymentMethod(m.Method),
		AmountCents: m.AmountCents, Reference: m.Reference,
	}
}

// writeMovement validates a kardex row, applies it to its lot's cached
// quantity and appends the movement, inside the caller's transaction.
func writeMovement(tx *gorm.DB, m farmacia.StockMovement) (farmacia.StockMovement, error) {
	validated, err := farmacia.NewMovement(m)
	if err != nil {
		return farmacia.StockMovement{}, err
	}
	var lot lotModel
	if err := tx.First(&lot, "id = ?", validated.LotID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.StockMovement{}, fmt.Errorf("lot %d: %w", validated.LotID, ErrNotFound)
		}
		return farmacia.StockMovement{}, err
	}
	if lot.BranchID != validated.BranchID {
		return farmacia.StockMovement{}, fmt.Errorf("%w: lot %d", ErrLotBranchMismatch, lot.ID)
	}
	next, err := validated.NextQuantityOnHand(int(lot.QuantityOnHand))
	if err != nil {
		return farmacia.StockMovement{}, err
	}
	model := movementToModel(validated)
	if err := tx.Create(&model).Error; err != nil {
		return farmacia.StockMovement{}, err
	}
	if err := tx.Model(&lotModel{}).Where("id = ?", lot.ID).
		Update("quantity_on_hand", next).Error; err != nil {
		return farmacia.StockMovement{}, err
	}
	validated.ID = model.ID
	return validated, nil
}

// Sell stores one sale in a single transaction: it allocates each requested
// line FEFO from the branch's active non-expired lots, decrements the lots,
// writes the sale kardex movements, numbers the internal receipt per branch
// and stores the lines, price snapshots and payments.
func (s *Store) Sell(sale farmacia.Sale) (farmacia.Sale, error) {
	if sale.BranchID <= 0 {
		return farmacia.Sale{}, farmacia.ErrBranchRequired
	}
	if sale.PointOfSaleID <= 0 {
		return farmacia.Sale{}, farmacia.ErrPointOfSaleRequired
	}
	if sale.CashSessionID <= 0 {
		return farmacia.Sale{}, farmacia.ErrCashSessionRequired
	}
	var result farmacia.Sale
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var pos pointOfSaleModel
		if err := tx.First(&pos, "id = ?", sale.PointOfSaleID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("point of sale %d: %w", sale.PointOfSaleID, ErrNotFound)
			}
			return err
		}
		if pos.BranchID != sale.BranchID {
			return fmt.Errorf("%w: point of sale %d is in branch %d", ErrPointOfSaleBranchMismatch, pos.ID, pos.BranchID)
		}
		var session cashSessionModel
		if err := tx.First(&session, "id = ?", sale.CashSessionID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("cash session %d: %w", sale.CashSessionID, ErrNotFound)
			}
			return err
		}
		if farmacia.CashSessionStatus(session.Status) != farmacia.CashOpen {
			return farmacia.ErrCashSessionClosed
		}
		if session.PointOfSaleID != sale.PointOfSaleID {
			return fmt.Errorf("%w: session %d is at till %d", ErrCashSessionPointOfSaleMismatch, session.ID, session.PointOfSaleID)
		}
		if sale.CustomerID < 0 {
			return fmt.Errorf("customer %d: %w", sale.CustomerID, ErrNotFound)
		}
		if sale.CustomerID > 0 {
			var customer customerModel
			if err := tx.First(&customer, "id = ?", sale.CustomerID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("customer %d: %w", sale.CustomerID, ErrNotFound)
				}
				return err
			}
			sale.CustomerDocType = farmacia.CustomerDocType(customer.DocType)
			sale.CustomerDocNumber = customer.DocNumber
			sale.CustomerName = customer.Name
		}

		plan, err := prepareStage3Sale(tx, &sale)
		if err != nil {
			return err
		}

		var lotModels []lotModel
		if err := tx.Where("branch_id = ?", sale.BranchID).
			Order("product_id, expires_on, batch_number, id").Find(&lotModels).Error; err != nil {
			return err
		}
		lots, err := lotsFromModels(lotModels)
		if err != nil {
			return err
		}
		prepared, err := farmacia.PrepareSale(sale, lots)
		if err != nil {
			return err
		}
		if prepared.Status != farmacia.SaleCompleted {
			return farmacia.ErrInvalidSaleStatus
		}

		var lastNumber int
		if err := tx.Raw("SELECT COALESCE(MAX(number), 0) FROM sales WHERE branch_id = ?", sale.BranchID).
			Row().Scan(&lastNumber); err != nil {
			return err
		}
		prepared.Number = lastNumber + 1
		prepared.DocNumber = farmacia.FormatDocNumber(prepared.DocType, prepared.Number)

		model := saleToModel(prepared)
		if err := tx.Create(&model).Error; err != nil {
			return err
		}
		confirmed, err := saleFromModel(model)
		if err != nil {
			return err
		}
		confirmed.Lines = make([]farmacia.SaleLine, len(prepared.Lines))
		for i, line := range prepared.Lines {
			line.SaleID = model.ID
			lineModel := saleLineToModel(line)
			if err := tx.Create(&lineModel).Error; err != nil {
				return err
			}
			line.ID = lineModel.ID
			if _, err := writeMovement(tx, farmacia.StockMovement{
				LotID: line.LotID, BranchID: prepared.BranchID, Kind: farmacia.MovementSale,
				Quantity: -line.Quantity, Reason: "sale " + prepared.DocNumber,
				RefType: "sale", RefID: movementRefID(model.ID),
				UserID: prepared.UserID, At: prepared.SoldAt,
			}); err != nil {
				return err
			}
			confirmed.Lines[i] = line
		}
		confirmed.Payments = make([]farmacia.Payment, len(prepared.Payments))
		for i, payment := range prepared.Payments {
			payment.SaleID = model.ID
			paymentModel := paymentToModel(payment)
			if err := tx.Create(&paymentModel).Error; err != nil {
				return err
			}
			payment.ID = paymentModel.ID
			confirmed.Payments[i] = payment
		}
		if sale.Coverage != nil {
			coverageModel := saleCoverageModel{
				SaleID: model.ID, PolicyID: sale.Coverage.PolicyID,
				CoveredCents: sale.Coverage.CoveredCents, CopayCents: sale.Coverage.CopayCents,
				AuthorizationNumber: sale.Coverage.AuthorizationNumber,
			}
			if err := tx.Create(&coverageModel).Error; err != nil {
				return err
			}
			coverage := saleCoverageFromModel(coverageModel)
			confirmed.Coverage = &coverage
		}
		if plan.prescription != nil && len(plan.requiredProducts) > 0 {
			kind := string(plan.prescription.Kind)
			var maxFolio int
			if err := tx.Raw(`
				SELECT COALESCE(MAX(d.folio), 0)
				FROM dispensings d
				JOIN prescriptions p ON p.id = d.prescription_id
				WHERE p.kind = ?`, kind).Row().Scan(&maxFolio); err != nil {
				return err
			}
			nextFolio := maxFolio
			for _, line := range confirmed.Lines {
				if !plan.requiredProducts[line.ProductID] {
					continue
				}
				nextFolio++
				dispensingModel := dispensingModel{
					PrescriptionID: plan.prescription.ID, SaleID: model.ID,
					ProductID: line.ProductID, LotID: line.LotID, Quantity: line.Quantity,
					Folio: nextFolio, DispensedBy: int64Ptr(prepared.UserID),
					At: formatTimestamp(prepared.SoldAt),
				}
				if err := tx.Create(&dispensingModel).Error; err != nil {
					return err
				}
			}
			for itemKey, quantity := range plan.itemAdditions {
				if itemKey <= 0 {
					// Pure-domain item ids are always persisted in storage.
					return fmt.Errorf("prescription item id missing for prescription %d", plan.prescription.ID)
				}
				if err := tx.Model(&prescriptionItemModel{}).Where("id = ?", itemKey).
					Update("quantity_dispensed", gorm.Expr("quantity_dispensed + ?", quantity)).Error; err != nil {
					return err
				}
			}
			if plan.retainPrescription {
				if err := tx.Model(&prescriptionModel{}).
					Where("id = ?", plan.prescription.ID).
					Update("retenida", true).Error; err != nil {
					return err
				}
			}
			confirmed.PrescriptionID = plan.prescription.ID
		}
		result = confirmed
		return nil
	})
	if err != nil {
		return farmacia.Sale{}, err
	}
	return result, nil
}

// Sale returns one sale with its lines and payments or ErrNotFound.
func (s *Store) Sale(id int64) (farmacia.Sale, error) {
	var m saleModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Sale{}, fmt.Errorf("sale %d: %w", id, ErrNotFound)
		}
		return farmacia.Sale{}, err
	}
	return s.saleWithDetails(m)
}

func (s *Store) saleWithDetails(m saleModel) (farmacia.Sale, error) {
	sale, err := saleFromModel(m)
	if err != nil {
		return farmacia.Sale{}, err
	}
	var lineModels []saleLineModel
	if err := s.db.Where("sale_id = ?", m.ID).Order("id").Find(&lineModels).Error; err != nil {
		return farmacia.Sale{}, err
	}
	sale.Lines = make([]farmacia.SaleLine, 0, len(lineModels))
	for _, lm := range lineModels {
		sale.Lines = append(sale.Lines, saleLineFromModel(lm))
	}
	var paymentModels []paymentModel
	if err := s.db.Where("sale_id = ?", m.ID).Order("id").Find(&paymentModels).Error; err != nil {
		return farmacia.Sale{}, err
	}
	sale.Payments = make([]farmacia.Payment, 0, len(paymentModels))
	for _, pm := range paymentModels {
		sale.Payments = append(sale.Payments, paymentFromModel(pm))
	}
	var coverageModels []saleCoverageModel
	if err := s.db.Where("sale_id = ?", m.ID).Order("id").Find(&coverageModels).Error; err != nil {
		return farmacia.Sale{}, err
	}
	if len(coverageModels) > 0 {
		coverage := saleCoverageFromModel(coverageModels[0])
		sale.Coverage = &coverage
	}
	var firstDispensing dispensingModel
	if err := s.db.Where("sale_id = ?", m.ID).Order("id").First(&firstDispensing).Error; err == nil {
		sale.PrescriptionID = firstDispensing.PrescriptionID
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return farmacia.Sale{}, err
	}
	return sale, nil
}

// SellWithPrescription is Sell with a prescription id and optional coverage
// in the same transaction. A sale whose products require a prescription must
// carry one; archivada and valorada prescriptions are retained, dispensings
// are numbered by prescription kind and coverage is applied to the total.
func (s *Store) SellWithPrescription(sale farmacia.Sale) (farmacia.Sale, error) {
	return s.Sell(sale)
}

// Sales returns every sale with its lines and payments ordered by id.
func (s *Store) Sales() ([]farmacia.Sale, error) {
	var models []saleModel
	if err := s.db.Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	return s.salesWithDetails(models)
}

// SalesByBranch returns a branch's sales ordered by id.
func (s *Store) SalesByBranch(branchID int64) ([]farmacia.Sale, error) {
	var models []saleModel
	if err := s.db.Where("branch_id = ?", branchID).Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	return s.salesWithDetails(models)
}

// SalesByCashSession returns the sales of one cash shift ordered by id.
func (s *Store) SalesByCashSession(cashSessionID int64) ([]farmacia.Sale, error) {
	var models []saleModel
	if err := s.db.Where("cash_session_id = ?", cashSessionID).Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	return s.salesWithDetails(models)
}

func (s *Store) salesWithDetails(models []saleModel) ([]farmacia.Sale, error) {
	out := make([]farmacia.Sale, 0, len(models))
	for _, m := range models {
		sale, err := s.saleWithDetails(m)
		if err != nil {
			return nil, err
		}
		out = append(out, sale)
	}
	return out, nil
}

// VoidSale voids a completed sale and returns its units to their lots with
// sale_return kardex rows, all in one transaction. It refuses a sale that has
// returns or whose cash shift is already closed, so the stock and cash ledgers
// stay consistent.
func (s *Store) VoidSale(saleID int64, userID int64, at time.Time) error {
	if at.IsZero() {
		return farmacia.ErrDateRequired
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		var sale saleModel
		if err := tx.First(&sale, "id = ?", saleID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("sale %d: %w", saleID, ErrNotFound)
			}
			return err
		}
		if farmacia.SaleStatus(sale.Status) == farmacia.SaleVoided {
			return farmacia.ErrSaleAlreadyVoided
		}
		if farmacia.SaleStatus(sale.Status) != farmacia.SaleCompleted {
			return farmacia.ErrInvalidSaleStatus
		}
		var session cashSessionModel
		if err := tx.First(&session, "id = ?", sale.CashSessionID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("cash session %d: %w", sale.CashSessionID, ErrNotFound)
			}
			return err
		}
		if farmacia.CashSessionStatus(session.Status) != farmacia.CashOpen {
			return farmacia.ErrCashSessionClosed
		}
		var returns int64
		if err := tx.Raw("SELECT COUNT(*) FROM sale_returns WHERE sale_id = ?", saleID).
			Row().Scan(&returns); err != nil {
			return err
		}
		if returns > 0 {
			return farmacia.ErrSaleHasReturns
		}
		var lineModels []saleLineModel
		if err := tx.Where("sale_id = ?", saleID).Order("id").Find(&lineModels).Error; err != nil {
			return err
		}
		for _, lm := range lineModels {
			if _, err := writeMovement(tx, farmacia.StockMovement{
				LotID: lm.LotID, BranchID: sale.BranchID, Kind: farmacia.MovementSaleReturn,
				Quantity: lm.Quantity, Reason: "void sale " + sale.DocNumber,
				RefType: "sale", RefID: movementRefID(sale.ID), UserID: userID, At: at,
			}); err != nil {
				return err
			}
		}
		return tx.Model(&saleModel{}).Where("id = ?", saleID).
			Update("status", string(farmacia.SaleVoided)).Error
	})
}
