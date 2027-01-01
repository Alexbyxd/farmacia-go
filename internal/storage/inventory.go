package storage

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

func lotToModel(l farmacia.Lot) lotModel {
	return lotModel{
		ID: l.ID, ProductID: l.ProductID, BranchID: l.BranchID, BatchNumber: l.BatchNumber,
		ExpiresOn: formatDay(l.ExpiresOn), ManufacturedOn: formatDay(l.ManufacturedOn),
		SupplierID: int64Ptr(l.SupplierID), ReceivedCostCents: l.ReceivedCostCents,
		InitialQuantity: l.InitialQuantity, QuantityOnHand: l.QuantityOnHand,
		Location: l.Location, Status: string(l.Status), Note: l.Note,
	}
}

func lotFromModel(m lotModel) (farmacia.Lot, error) {
	expires, err := parseDay(m.ExpiresOn)
	if err != nil {
		return farmacia.Lot{}, err
	}
	manufactured, err := parseDay(m.ManufacturedOn)
	if err != nil {
		return farmacia.Lot{}, err
	}
	return farmacia.Lot{
		ID: m.ID, ProductID: m.ProductID, BranchID: m.BranchID, BatchNumber: m.BatchNumber,
		ExpiresOn: expires, ManufacturedOn: manufactured, SupplierID: valueInt64(m.SupplierID),
		ReceivedCostCents: m.ReceivedCostCents, InitialQuantity: m.InitialQuantity,
		QuantityOnHand: m.QuantityOnHand, Location: m.Location,
		Status: farmacia.LotStatus(m.Status), Note: m.Note,
	}, nil
}

// Lots returns every lot ordered by product, branch, expiry and id.
func (s *Store) Lots() ([]farmacia.Lot, error) {
	var models []lotModel
	if err := s.db.Order("product_id, branch_id, expires_on, batch_number, id").Find(&models).Error; err != nil {
		return nil, err
	}
	return lotsFromModels(models)
}

// LotsByBranch returns the stock lots of one branch.
func (s *Store) LotsByBranch(branchID int64) ([]farmacia.Lot, error) {
	var models []lotModel
	if err := s.db.Where("branch_id = ?", branchID).Order("product_id, expires_on, batch_number, id").Find(&models).Error; err != nil {
		return nil, err
	}
	return lotsFromModels(models)
}

// LotsByProduct returns the lots of one product across every branch.
func (s *Store) LotsByProduct(productID int64) ([]farmacia.Lot, error) {
	var models []lotModel
	if err := s.db.Where("product_id = ?", productID).Order("branch_id, expires_on, batch_number, id").Find(&models).Error; err != nil {
		return nil, err
	}
	return lotsFromModels(models)
}

// Lot returns one lot by id or ErrNotFound.
func (s *Store) Lot(id int64) (farmacia.Lot, error) {
	var m lotModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.Lot{}, fmt.Errorf("lot %d: %w", id, ErrNotFound)
		}
		return farmacia.Lot{}, err
	}
	return lotFromModel(m)
}

func lotsFromModels(models []lotModel) ([]farmacia.Lot, error) {
	out := make([]farmacia.Lot, 0, len(models))
	for _, m := range models {
		l, err := lotFromModel(m)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

func movementToModel(m farmacia.StockMovement) stockMovementModel {
	return stockMovementModel{
		ID: m.ID, LotID: m.LotID, BranchID: m.BranchID, Kind: string(m.Kind),
		Quantity: m.Quantity, Reason: m.Reason, RefType: m.RefType, RefID: m.RefID,
		UserID: int64Ptr(m.UserID), At: formatTimestamp(m.At),
	}
}

func movementFromModel(m stockMovementModel) (farmacia.StockMovement, error) {
	at, err := parseTimestamp(m.At)
	if err != nil {
		return farmacia.StockMovement{}, err
	}
	return farmacia.StockMovement{
		ID: m.ID, LotID: m.LotID, BranchID: m.BranchID, Kind: farmacia.MovementKind(m.Kind),
		Quantity: m.Quantity, Reason: m.Reason, RefType: m.RefType, RefID: m.RefID,
		UserID: valueInt64(m.UserID), At: at,
	}, nil
}

// StockMovements returns the whole kardex ordered by time and id.
func (s *Store) StockMovements() ([]farmacia.StockMovement, error) {
	var models []stockMovementModel
	if err := s.db.Order("at, id").Find(&models).Error; err != nil {
		return nil, err
	}
	return movementsFromModels(models)
}

// StockMovementsByLot returns a lot's kardex ordered by time and id.
func (s *Store) StockMovementsByLot(lotID int64) ([]farmacia.StockMovement, error) {
	var models []stockMovementModel
	if err := s.db.Where("lot_id = ?", lotID).Order("at, id").Find(&models).Error; err != nil {
		return nil, err
	}
	return movementsFromModels(models)
}

// StockMovementsByBranch returns a branch's kardex ordered by time and id.
func (s *Store) StockMovementsByBranch(branchID int64) ([]farmacia.StockMovement, error) {
	var models []stockMovementModel
	if err := s.db.Where("branch_id = ?", branchID).Order("at, id").Find(&models).Error; err != nil {
		return nil, err
	}
	return movementsFromModels(models)
}

func movementsFromModels(models []stockMovementModel) ([]farmacia.StockMovement, error) {
	out := make([]farmacia.StockMovement, 0, len(models))
	for _, m := range models {
		movement, err := movementFromModel(m)
		if err != nil {
			return nil, err
		}
		out = append(out, movement)
	}
	return out, nil
}

// Adjustment changes a lot's cached quantity by a signed delta and appends the
// matching adjustment_in or adjustment_out kardex row in one transaction.
type Adjustment struct {
	LotID    int64
	Quantity int
	Reason   string
	RefType  string
	RefID    string
	UserID   int64
	At       time.Time
}

// AdjustStock applies a signed adjustment to one lot.
func (s *Store) AdjustStock(a Adjustment) (farmacia.StockMovement, error) {
	if a.Quantity == 0 {
		return farmacia.StockMovement{}, farmacia.ErrQuantityZero
	}
	var result farmacia.StockMovement
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var lot lotModel
		if err := tx.First(&lot, "id = ?", a.LotID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("lot %d: %w", a.LotID, ErrNotFound)
			}
			return err
		}
		kind := farmacia.MovementAdjustmentIn
		if a.Quantity < 0 {
			kind = farmacia.MovementAdjustmentOut
		}
		movement := farmacia.StockMovement{
			LotID: a.LotID, BranchID: lot.BranchID, Kind: kind, Quantity: a.Quantity,
			Reason: a.Reason, RefType: a.RefType, RefID: a.RefID, UserID: a.UserID, At: a.At,
		}
		validated, err := farmacia.NewMovement(movement)
		if err != nil {
			return err
		}
		next, err := validated.NextQuantityOnHand(int(lot.QuantityOnHand))
		if err != nil {
			return err
		}
		m := movementToModel(validated)
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
		if err := tx.Model(&lotModel{}).Where("id = ?", lot.ID).Update("quantity_on_hand", next).Error; err != nil {
			return err
		}
		validated.ID = m.ID
		result = validated
		return nil
	})
	if err != nil {
		return farmacia.StockMovement{}, err
	}
	return result, nil
}

// movementRefID formats a numeric record id for the kardex ref_id column.
func movementRefID(id int64) string {
	return strconv.FormatInt(id, 10)
}
