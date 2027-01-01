package storage

import (
	"errors"
	"fmt"
	"strings"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

func saleReturnToModel(r farmacia.SaleReturn) saleReturnModel {
	return saleReturnModel{
		ID: r.ID, SaleID: r.SaleID, BranchID: r.BranchID, UserID: int64Ptr(r.UserID),
		ReturnedAt: formatTimestamp(r.ReturnedAt), Reason: r.Reason,
		Restock: r.Restock, WriteoffKind: string(r.WriteoffKind), TotalCents: r.TotalCents,
	}
}

func saleReturnFromModel(m saleReturnModel) (farmacia.SaleReturn, error) {
	returnedAt, err := parseTimestamp(m.ReturnedAt)
	if err != nil {
		return farmacia.SaleReturn{}, err
	}
	return farmacia.SaleReturn{
		ID: m.ID, SaleID: m.SaleID, BranchID: m.BranchID, UserID: valueInt64(m.UserID),
		ReturnedAt: returnedAt, Reason: m.Reason, Restock: m.Restock,
		WriteoffKind: farmacia.MovementKind(m.WriteoffKind), TotalCents: m.TotalCents,
	}, nil
}

func saleReturnLineToModel(l farmacia.SaleReturnLine) saleReturnLineModel {
	return saleReturnLineModel{
		ID: l.ID, ReturnID: l.ReturnID, SaleLineID: l.SaleLineID,
		ProductID: l.ProductID, LotID: l.LotID, Quantity: l.Quantity,
		UnitPriceCents: l.UnitPriceCents, SubtotalCents: l.SubtotalCents,
	}
}

func saleReturnLineFromModel(m saleReturnLineModel) farmacia.SaleReturnLine {
	return farmacia.SaleReturnLine{
		ID: m.ID, ReturnID: m.ReturnID, SaleLineID: m.SaleLineID,
		ProductID: m.ProductID, LotID: m.LotID, Quantity: m.Quantity,
		UnitPriceCents: m.UnitPriceCents, SubtotalCents: m.SubtotalCents,
	}
}

func inferWriteoffKind(reason string) farmacia.MovementKind {
	lower := strings.ToLower(reason)
	if strings.Contains(lower, "venc") || strings.Contains(lower, "expir") {
		return farmacia.MovementExpiryWriteoff
	}
	return farmacia.MovementDamage
}

// SaleReturn stores a full or partial return in one transaction. With restock
// it adds a sale_return kardex row per line; without restock it writes the
// returned units off as expiry or damage.
func (s *Store) SaleReturn(r farmacia.SaleReturn) (farmacia.SaleReturn, error) {
	if r.SaleID <= 0 {
		return farmacia.SaleReturn{}, farmacia.ErrSaleRequired
	}
	var result farmacia.SaleReturn
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var sale saleModel
		if err := tx.First(&sale, "id = ?", r.SaleID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("sale %d: %w", r.SaleID, ErrNotFound)
			}
			return err
		}
		if farmacia.SaleStatus(sale.Status) == farmacia.SaleVoided {
			return farmacia.ErrSaleVoided
		}
		if farmacia.SaleStatus(sale.Status) != farmacia.SaleCompleted {
			return farmacia.ErrInvalidSaleStatus
		}
		if r.BranchID == 0 {
			r.BranchID = sale.BranchID
		} else if r.BranchID != sale.BranchID {
			return fmt.Errorf("%w: sale is in branch %d", ErrSaleBranchMismatch, sale.BranchID)
		}
		if r.WriteoffKind == "" {
			r.WriteoffKind = inferWriteoffKind(r.Reason)
		}

		var lineModels []saleLineModel
		if err := tx.Where("sale_id = ?", r.SaleID).Order("id").Find(&lineModels).Error; err != nil {
			return err
		}
		byID := make(map[int64]saleLineModel, len(lineModels))
		for _, lm := range lineModels {
			byID[lm.ID] = lm
		}
		lines := make([]farmacia.SaleReturnLine, len(r.Lines))
		for i, line := range r.Lines {
			if line.SaleLineID <= 0 {
				lines[i] = line
				continue
			}
			original, ok := byID[line.SaleLineID]
			if !ok {
				return fmt.Errorf("sale line %d of sale %d: %w", line.SaleLineID, r.SaleID, ErrNotFound)
			}
			if line.ProductID == 0 {
				line.ProductID = original.ProductID
			} else if line.ProductID != original.ProductID {
				return fmt.Errorf("sale line %d product mismatch", line.SaleLineID)
			}
			if line.LotID == 0 {
				line.LotID = original.LotID
			} else if line.LotID != original.LotID {
				return fmt.Errorf("sale line %d lot mismatch", line.SaleLineID)
			}
			if line.UnitPriceCents == 0 {
				line.UnitPriceCents = original.UnitPriceCents
			} else if line.UnitPriceCents != original.UnitPriceCents {
				return fmt.Errorf("sale line %d price mismatch", line.SaleLineID)
			}
			if line.Quantity > 0 {
				var already int
				if err := tx.Raw(
					"SELECT COALESCE(SUM(quantity), 0) FROM sale_return_lines WHERE sale_line_id = ?",
					line.SaleLineID,
				).Row().Scan(&already); err != nil {
					return err
				}
				if line.Quantity > original.Quantity-already {
					return fmt.Errorf("%w: returning %d of sale line %d, %d remaining",
						farmacia.ErrReturnExceedsSaleLine, line.Quantity, original.ID, original.Quantity-already)
				}
			}
			lines[i] = line
		}
		r.Lines = lines
		validated, err := farmacia.NewSaleReturn(r)
		if err != nil {
			return err
		}

		returnModel := saleReturnToModel(validated)
		if err := tx.Create(&returnModel).Error; err != nil {
			return err
		}
		confirmed, err := saleReturnFromModel(returnModel)
		if err != nil {
			return err
		}
		confirmed.Lines = make([]farmacia.SaleReturnLine, len(validated.Lines))
		for i, line := range validated.Lines {
			line.ReturnID = returnModel.ID
			lineModel := saleReturnLineToModel(line)
			if err := tx.Create(&lineModel).Error; err != nil {
				return err
			}
			line.ID = lineModel.ID
			reason := validated.Reason
			if strings.TrimSpace(reason) == "" {
				reason = "sale return"
			}
			// The returned units were with the customer, never on the shelf.
			// Bring them back into the ledger with a sale_return row first;
			// without restock they are written off right after, so the shelf
			// ends where it started and the kardex explains both moves.
			if _, err := writeMovement(tx, farmacia.StockMovement{
				LotID: line.LotID, BranchID: validated.BranchID, Kind: farmacia.MovementSaleReturn,
				Quantity: line.Quantity, Reason: reason, RefType: "sale_return",
				RefID: movementRefID(returnModel.ID), UserID: validated.UserID,
				At: validated.ReturnedAt,
			}); err != nil {
				return err
			}
			if !validated.Restock {
				if _, err := writeMovement(tx, farmacia.StockMovement{
					LotID: line.LotID, BranchID: validated.BranchID, Kind: validated.WriteoffKind,
					Quantity: -line.Quantity, Reason: reason, RefType: "sale_return",
					RefID: movementRefID(returnModel.ID), UserID: validated.UserID,
					At: validated.ReturnedAt,
				}); err != nil {
					return err
				}
			}
			confirmed.Lines[i] = line
		}
		result = confirmed
		return nil
	})
	if err != nil {
		return farmacia.SaleReturn{}, err
	}
	return result, nil
}

// SaleReturnRecord returns one sale return with its lines or ErrNotFound.
func (s *Store) SaleReturnRecord(id int64) (farmacia.SaleReturn, error) {
	var m saleReturnModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.SaleReturn{}, fmt.Errorf("sale return %d: %w", id, ErrNotFound)
		}
		return farmacia.SaleReturn{}, err
	}
	return s.saleReturnWithLines(m)
}

func (s *Store) saleReturnWithLines(m saleReturnModel) (farmacia.SaleReturn, error) {
	ret, err := saleReturnFromModel(m)
	if err != nil {
		return farmacia.SaleReturn{}, err
	}
	var lineModels []saleReturnLineModel
	if err := s.db.Where("return_id = ?", m.ID).Order("id").Find(&lineModels).Error; err != nil {
		return farmacia.SaleReturn{}, err
	}
	ret.Lines = make([]farmacia.SaleReturnLine, 0, len(lineModels))
	for _, lm := range lineModels {
		ret.Lines = append(ret.Lines, saleReturnLineFromModel(lm))
	}
	return ret, nil
}

// SaleReturns returns every sale return with its lines ordered by id.
func (s *Store) SaleReturns() ([]farmacia.SaleReturn, error) {
	var models []saleReturnModel
	if err := s.db.Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.SaleReturn, 0, len(models))
	for _, m := range models {
		ret, err := s.saleReturnWithLines(m)
		if err != nil {
			return nil, err
		}
		out = append(out, ret)
	}
	return out, nil
}
