package storage

import (
	"errors"
	"fmt"
	"time"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

func cashSessionToModel(c farmacia.CashSession) cashSessionModel {
	return cashSessionModel{
		ID: c.ID, PointOfSaleID: c.PointOfSaleID, OpenedBy: int64Ptr(c.OpenedBy),
		OpenedAt: formatTimestamp(c.OpenedAt), OpeningCents: c.OpeningCents,
		ClosedBy: int64Ptr(c.ClosedBy), ClosedAt: formatTimestamp(c.ClosedAt),
		ClosingCents: c.ClosingCents, Status: string(c.Status),
	}
}

func cashSessionFromModel(m cashSessionModel) (farmacia.CashSession, error) {
	openedAt, err := parseTimestamp(m.OpenedAt)
	if err != nil {
		return farmacia.CashSession{}, err
	}
	closedAt, err := parseTimestamp(m.ClosedAt)
	if err != nil {
		return farmacia.CashSession{}, err
	}
	return farmacia.CashSession{
		ID: m.ID, PointOfSaleID: m.PointOfSaleID, OpenedBy: valueInt64(m.OpenedBy),
		OpenedAt: openedAt, OpeningCents: m.OpeningCents, ClosedBy: valueInt64(m.ClosedBy),
		ClosedAt: closedAt, ClosingCents: m.ClosingCents,
		Status: farmacia.CashSessionStatus(m.Status),
	}, nil
}

// OpenCashSession inserts a new open shift at a point of sale.
func (s *Store) OpenCashSession(c farmacia.CashSession) (farmacia.CashSession, error) {
	if c.Status != "" && c.Status != farmacia.CashOpen {
		return farmacia.CashSession{}, farmacia.ErrInvalidCashSessionStatus
	}
	validated, err := farmacia.NewCashSession(c)
	if err != nil {
		return farmacia.CashSession{}, err
	}
	validated.Status = farmacia.CashOpen
	validated.ClosedBy = 0
	validated.ClosedAt = time.Time{}
	validated.ClosingCents = 0
	m := cashSessionToModel(validated)
	if err := s.db.Create(&m).Error; err != nil {
		return farmacia.CashSession{}, err
	}
	return cashSessionFromModel(m)
}

// CashSession returns one shift by id or ErrNotFound.
func (s *Store) CashSession(id int64) (farmacia.CashSession, error) {
	var m cashSessionModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.CashSession{}, fmt.Errorf("cash session %d: %w", id, ErrNotFound)
		}
		return farmacia.CashSession{}, err
	}
	return cashSessionFromModel(m)
}

// CashSessions returns every shift ordered by opening time and id.
func (s *Store) CashSessions() ([]farmacia.CashSession, error) {
	var models []cashSessionModel
	if err := s.db.Order("opened_at, id").Find(&models).Error; err != nil {
		return nil, err
	}
	return cashSessionsFromModels(models)
}

// CashSessionsByPointOfSale returns a till's shifts ordered by opening time.
func (s *Store) CashSessionsByPointOfSale(pointOfSaleID int64) ([]farmacia.CashSession, error) {
	var models []cashSessionModel
	if err := s.db.Where("point_of_sale_id = ?", pointOfSaleID).Order("opened_at, id").Find(&models).Error; err != nil {
		return nil, err
	}
	return cashSessionsFromModels(models)
}

func cashSessionsFromModels(models []cashSessionModel) ([]farmacia.CashSession, error) {
	out := make([]farmacia.CashSession, 0, len(models))
	for _, m := range models {
		c, err := cashSessionFromModel(m)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func cashMovementToModel(m farmacia.CashMovement) cashMovementModel {
	return cashMovementModel{
		ID: m.ID, SessionID: m.SessionID, Kind: string(m.Kind), AmountCents: m.AmountCents,
		Reason: m.Reason, UserID: int64Ptr(m.UserID), At: formatTimestamp(m.At),
	}
}

func cashMovementFromModel(m cashMovementModel) (farmacia.CashMovement, error) {
	at, err := parseTimestamp(m.At)
	if err != nil {
		return farmacia.CashMovement{}, err
	}
	return farmacia.CashMovement{
		ID: m.ID, SessionID: m.SessionID, Kind: farmacia.CashMovementKind(m.Kind),
		AmountCents: m.AmountCents, Reason: m.Reason, UserID: valueInt64(m.UserID), At: at,
	}, nil
}

// CashMovement appends a manual cash movement to an open shift.
func (s *Store) CashMovement(m farmacia.CashMovement) (farmacia.CashMovement, error) {
	validated, err := farmacia.NewCashMovement(m)
	if err != nil {
		return farmacia.CashMovement{}, err
	}
	var result farmacia.CashMovement
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var session cashSessionModel
		if err := tx.First(&session, "id = ?", validated.SessionID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("cash session %d: %w", validated.SessionID, ErrNotFound)
			}
			return err
		}
		if farmacia.CashSessionStatus(session.Status) != farmacia.CashOpen {
			return farmacia.ErrCashSessionClosed
		}
		model := cashMovementToModel(validated)
		if err := tx.Create(&model).Error; err != nil {
			return err
		}
		stored, err := cashMovementFromModel(model)
		if err != nil {
			return err
		}
		result = stored
		return nil
	})
	if err != nil {
		return farmacia.CashMovement{}, err
	}
	return result, nil
}

// CashMovementsBySession returns a shift's manual cash movements in order.
func (s *Store) CashMovementsBySession(sessionID int64) ([]farmacia.CashMovement, error) {
	var models []cashMovementModel
	if err := s.db.Where("session_id = ?", sessionID).Order("at, id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.CashMovement, 0, len(models))
	for _, m := range models {
		movement, err := cashMovementFromModel(m)
		if err != nil {
			return nil, err
		}
		out = append(out, movement)
	}
	return out, nil
}

// CloseCashSession closes an open shift, computing the expected drawer total
// from its opening float, manual cash movements and completed cash sales, and
// stores that total in closing_cents.
func (s *Store) CloseCashSession(sessionID, closedBy int64, at time.Time) (farmacia.CashSession, error) {
	return s.closeCashSession(sessionID, closedBy, at, nil)
}

// CloseCashSessionCounted closes an open shift against the amount physically
// counted in the drawer. When the counted amount differs from the expected
// total, it appends a cash_movements adjustment for the difference so the
// ledger explains it, then stores the counted amount in closing_cents.
func (s *Store) CloseCashSessionCounted(sessionID, closedBy int64, at time.Time, countedCents int64) (farmacia.CashSession, error) {
	if countedCents < 0 {
		return farmacia.CashSession{}, farmacia.ErrNegativeAmount
	}
	return s.closeCashSession(sessionID, closedBy, at, &countedCents)
}

func (s *Store) closeCashSession(sessionID, closedBy int64, at time.Time, countedCents *int64) (farmacia.CashSession, error) {
	if at.IsZero() {
		return farmacia.CashSession{}, farmacia.ErrDateRequired
	}
	var result farmacia.CashSession
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var session cashSessionModel
		if err := tx.First(&session, "id = ?", sessionID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("cash session %d: %w", sessionID, ErrNotFound)
			}
			return err
		}
		if farmacia.CashSessionStatus(session.Status) != farmacia.CashOpen {
			return farmacia.ErrCashSessionClosed
		}
		var movementModels []cashMovementModel
		if err := tx.Where("session_id = ?", sessionID).Order("at, id").Find(&movementModels).Error; err != nil {
			return err
		}
		movements := make([]farmacia.CashMovement, 0, len(movementModels))
		for _, m := range movementModels {
			movement, err := cashMovementFromModel(m)
			if err != nil {
				return err
			}
			movements = append(movements, movement)
		}
		var cashSales int64
		if err := tx.Raw(`
			SELECT COALESCE(SUM(p.amount_cents), 0)
			FROM payments p
			JOIN sales s ON s.id = p.sale_id
			WHERE s.cash_session_id = ? AND s.status = ? AND p.method = ?`,
			sessionID, string(farmacia.SaleCompleted), string(farmacia.PaymentCash),
		).Row().Scan(&cashSales); err != nil {
			return err
		}
		expected := farmacia.ExpectedCashCents(session.OpeningCents, movements, cashSales)
		if expected < 0 {
			return farmacia.ErrNegativeAmount
		}
		closing := expected
		if countedCents != nil {
			closing = *countedCents
			if diff := closing - expected; diff != 0 {
				kind, reason := farmacia.CashIn, "Ajuste de cierre (sobrante)"
				if diff < 0 {
					kind, reason = farmacia.CashOut, "Ajuste de cierre (faltante)"
					diff = -diff
				}
				adjustment, err := farmacia.NewCashMovement(farmacia.CashMovement{
					SessionID: sessionID, Kind: kind, AmountCents: diff,
					Reason: reason, UserID: closedBy, At: at,
				})
				if err != nil {
					return err
				}
				model := cashMovementToModel(adjustment)
				if err := tx.Create(&model).Error; err != nil {
					return err
				}
			}
		}
		if err := tx.Model(&cashSessionModel{}).Where("id = ?", sessionID).Updates(map[string]any{
			"status":        string(farmacia.CashClosed),
			"closed_by":     int64Ptr(closedBy),
			"closed_at":     formatTimestamp(at),
			"closing_cents": closing,
		}).Error; err != nil {
			return err
		}
		session.Status = string(farmacia.CashClosed)
		session.ClosedBy = int64Ptr(closedBy)
		session.ClosedAt = formatTimestamp(at)
		session.ClosingCents = closing
		stored, err := cashSessionFromModel(session)
		if err != nil {
			return err
		}
		result = stored
		return nil
	})
	if err != nil {
		return farmacia.CashSession{}, err
	}
	return result, nil
}
