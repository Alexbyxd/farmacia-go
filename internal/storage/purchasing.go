package storage

import (
	"errors"
	"fmt"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

func purchaseOrderToModel(o farmacia.PurchaseOrder) purchaseOrderModel {
	return purchaseOrderModel{
		ID: o.ID, SupplierID: o.SupplierID, BranchID: o.BranchID, Status: string(o.Status),
		OrderedAt: formatTimestamp(o.OrderedAt), ExpectedAt: formatTimestamp(o.ExpectedAt),
		UserID: int64Ptr(o.UserID), Notes: o.Notes,
	}
}

func purchaseOrderFromModel(m purchaseOrderModel) (farmacia.PurchaseOrder, error) {
	orderedAt, err := parseTimestamp(m.OrderedAt)
	if err != nil {
		return farmacia.PurchaseOrder{}, err
	}
	expectedAt, err := parseTimestamp(m.ExpectedAt)
	if err != nil {
		return farmacia.PurchaseOrder{}, err
	}
	return farmacia.PurchaseOrder{
		ID: m.ID, SupplierID: m.SupplierID, BranchID: m.BranchID,
		Status: farmacia.PurchaseOrderStatus(m.Status), OrderedAt: orderedAt,
		ExpectedAt: expectedAt, UserID: valueInt64(m.UserID), Notes: m.Notes,
	}, nil
}

func purchaseOrderItemToModel(orderID int64, item farmacia.PurchaseOrderItem) purchaseOrderItemModel {
	return purchaseOrderItemModel{
		ID: item.ID, PurchaseOrderID: orderID, ProductID: item.ProductID,
		QuantityOrdered: item.QuantityOrdered, QuantityReceived: item.QuantityReceived,
		UnitCostCents: item.UnitCostCents,
	}
}

func purchaseOrderItemFromModel(m purchaseOrderItemModel) farmacia.PurchaseOrderItem {
	return farmacia.PurchaseOrderItem{
		ID: m.ID, PurchaseOrderID: m.PurchaseOrderID, ProductID: m.ProductID,
		QuantityOrdered: m.QuantityOrdered, QuantityReceived: m.QuantityReceived,
		UnitCostCents: m.UnitCostCents,
	}
}

// CreatePurchaseOrder stores an order with its items in one transaction.
func (s *Store) CreatePurchaseOrder(o farmacia.PurchaseOrder) (farmacia.PurchaseOrder, error) {
	validated, err := farmacia.NewPurchaseOrder(o)
	if err != nil {
		return farmacia.PurchaseOrder{}, err
	}
	var result farmacia.PurchaseOrder
	err = s.db.Transaction(func(tx *gorm.DB) error {
		m := purchaseOrderToModel(validated)
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
		items := make([]farmacia.PurchaseOrderItem, len(validated.Items))
		for i, item := range validated.Items {
			im := purchaseOrderItemToModel(m.ID, item)
			if err := tx.Create(&im).Error; err != nil {
				return err
			}
			item.ID = im.ID
			item.PurchaseOrderID = m.ID
			items[i] = item
		}
		stored, err := purchaseOrderFromModel(m)
		if err != nil {
			return err
		}
		stored.Items = items
		result = stored
		return nil
	})
	if err != nil {
		return farmacia.PurchaseOrder{}, err
	}
	return result, nil
}

// PurchaseOrder returns one order with its items or ErrNotFound.
func (s *Store) PurchaseOrder(id int64) (farmacia.PurchaseOrder, error) {
	var m purchaseOrderModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.PurchaseOrder{}, fmt.Errorf("purchase order %d: %w", id, ErrNotFound)
		}
		return farmacia.PurchaseOrder{}, err
	}
	order, err := purchaseOrderFromModel(m)
	if err != nil {
		return farmacia.PurchaseOrder{}, err
	}
	var itemModels []purchaseOrderItemModel
	if err := s.db.Where("purchase_order_id = ?", id).Order("id").Find(&itemModels).Error; err != nil {
		return farmacia.PurchaseOrder{}, err
	}
	order.Items = make([]farmacia.PurchaseOrderItem, 0, len(itemModels))
	for _, im := range itemModels {
		order.Items = append(order.Items, purchaseOrderItemFromModel(im))
	}
	return order, nil
}

// PurchaseOrders returns every purchase order with its items ordered by id.
func (s *Store) PurchaseOrders() ([]farmacia.PurchaseOrder, error) {
	var models []purchaseOrderModel
	if err := s.db.Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.PurchaseOrder, 0, len(models))
	for _, m := range models {
		order, err := s.PurchaseOrder(m.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, order)
	}
	return out, nil
}

// UpdatePurchaseOrderStatus changes the status of an existing order.
func (s *Store) UpdatePurchaseOrderStatus(id int64, status farmacia.PurchaseOrderStatus) error {
	if !status.Valid() {
		return farmacia.ErrInvalidOrderStatus
	}
	res := s.db.Model(&purchaseOrderModel{}).Where("id = ?", id).Update("status", string(status))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("purchase order %d: %w", id, ErrNotFound)
	}
	return nil
}

func purchaseReceiptToModel(r farmacia.PurchaseReceipt) purchaseReceiptModel {
	return purchaseReceiptModel{
		ID: r.ID, PurchaseOrderID: int64Ptr(r.PurchaseOrderID), SupplierID: r.SupplierID,
		BranchID: r.BranchID, Number: r.Number, ReceivedAt: formatTimestamp(r.ReceivedAt),
		TotalCents: r.TotalCents, UserID: int64Ptr(r.UserID), Note: r.Note,
	}
}

func purchaseReceiptFromModel(m purchaseReceiptModel) (farmacia.PurchaseReceipt, error) {
	receivedAt, err := parseTimestamp(m.ReceivedAt)
	if err != nil {
		return farmacia.PurchaseReceipt{}, err
	}
	return farmacia.PurchaseReceipt{
		ID: m.ID, PurchaseOrderID: valueInt64(m.PurchaseOrderID), SupplierID: m.SupplierID,
		BranchID: m.BranchID, Number: m.Number, ReceivedAt: receivedAt,
		TotalCents: m.TotalCents, UserID: valueInt64(m.UserID), Note: m.Note,
	}, nil
}

// ReceivePurchase stores a receipt, creates its lots, writes one receipt
// movement per item and updates the cached lot quantities, all in one transaction.
func (s *Store) ReceivePurchase(r farmacia.PurchaseReceipt) (farmacia.PurchaseReceipt, error) {
	validated, err := farmacia.NewPurchaseReceipt(r)
	if err != nil {
		return farmacia.PurchaseReceipt{}, err
	}
	var result farmacia.PurchaseReceipt
	err = s.db.Transaction(func(tx *gorm.DB) error {
		receiptModel := purchaseReceiptToModel(validated)
		if err := tx.Create(&receiptModel).Error; err != nil {
			return err
		}
		confirmed, err := purchaseReceiptFromModel(receiptModel)
		if err != nil {
			return err
		}
		confirmed.Items = make([]farmacia.PurchaseReceiptItem, len(validated.Items))

		for i, item := range validated.Items {
			expiresOn := formatDay(item.ExpiresOn)
			var lot lotModel
			err := tx.Where(
				"product_id = ? AND branch_id = ? AND batch_number = ? AND expires_on = ?",
				item.ProductID, validated.BranchID, item.BatchNumber, expiresOn,
			).First(&lot).Error
			switch {
			case errors.Is(err, gorm.ErrRecordNotFound):
				newLot, err := farmacia.NewLot(farmacia.Lot{
					ProductID: item.ProductID, BranchID: validated.BranchID,
					BatchNumber: item.BatchNumber, ExpiresOn: item.ExpiresOn,
					ManufacturedOn: item.ManufacturedOn, SupplierID: validated.SupplierID,
					ReceivedCostCents: item.UnitCostCents,
					InitialQuantity:   item.Quantity, QuantityOnHand: 0,
					Status: farmacia.LotActive,
				})
				if err != nil {
					return err
				}
				lot = lotToModel(newLot)
				if err := tx.Create(&lot).Error; err != nil {
					return err
				}
			case err != nil:
				return err
			default:
				if err := tx.Model(&lotModel{}).Where("id = ?", lot.ID).Updates(map[string]any{
					"initial_quantity":    gorm.Expr("initial_quantity + ?", item.Quantity),
					"received_cost_cents": item.UnitCostCents,
				}).Error; err != nil {
					return err
				}
			}

			movement := farmacia.StockMovement{
				LotID: lot.ID, BranchID: validated.BranchID, Kind: farmacia.MovementReceipt,
				Quantity: item.Quantity, Reason: "purchase receipt " + validated.Number,
				RefType: "purchase_receipt", RefID: movementRefID(receiptModel.ID),
				UserID: validated.UserID, At: validated.ReceivedAt,
			}
			validatedMovement, err := farmacia.NewMovement(movement)
			if err != nil {
				return err
			}
			next, err := validatedMovement.NextQuantityOnHand(int(lot.QuantityOnHand))
			if err != nil {
				return err
			}
			movementModel := movementToModel(validatedMovement)
			if err := tx.Create(&movementModel).Error; err != nil {
				return err
			}
			if err := tx.Model(&lotModel{}).Where("id = ?", lot.ID).
				Update("quantity_on_hand", next).Error; err != nil {
				return err
			}

			item.ReceiptID = receiptModel.ID
			item.LotID = lot.ID
			itemModel := purchaseReceiptItemModel{
				ReceiptID: receiptModel.ID, ProductID: item.ProductID, LotID: lot.ID,
				BatchNumber: item.BatchNumber, ExpiresOn: expiresOn, Quantity: item.Quantity,
				UnitCostCents: item.UnitCostCents, SubtotalCents: item.SubtotalCents,
			}
			if err := tx.Create(&itemModel).Error; err != nil {
				return err
			}
			item.ID = itemModel.ID
			confirmed.Items[i] = item
		}
		result = confirmed
		return nil
	})
	if err != nil {
		return farmacia.PurchaseReceipt{}, err
	}
	return result, nil
}

// PurchaseReceipt returns one receipt with its items or ErrNotFound.
func (s *Store) PurchaseReceipt(id int64) (farmacia.PurchaseReceipt, error) {
	var m purchaseReceiptModel
	if err := s.db.First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return farmacia.PurchaseReceipt{}, fmt.Errorf("purchase receipt %d: %w", id, ErrNotFound)
		}
		return farmacia.PurchaseReceipt{}, err
	}
	return s.receiptWithItems(m)
}

func (s *Store) receiptWithItems(m purchaseReceiptModel) (farmacia.PurchaseReceipt, error) {
	receipt, err := purchaseReceiptFromModel(m)
	if err != nil {
		return farmacia.PurchaseReceipt{}, err
	}
	var itemModels []purchaseReceiptItemModel
	if err := s.db.Where("receipt_id = ?", m.ID).Order("id").Find(&itemModels).Error; err != nil {
		return farmacia.PurchaseReceipt{}, err
	}
	receipt.Items = make([]farmacia.PurchaseReceiptItem, 0, len(itemModels))
	for _, im := range itemModels {
		expires, err := parseDay(im.ExpiresOn)
		if err != nil {
			return farmacia.PurchaseReceipt{}, err
		}
		receipt.Items = append(receipt.Items, farmacia.PurchaseReceiptItem{
			ID: im.ID, ReceiptID: im.ReceiptID, ProductID: im.ProductID, LotID: im.LotID,
			BatchNumber: im.BatchNumber, ExpiresOn: expires, Quantity: im.Quantity,
			UnitCostCents: im.UnitCostCents, SubtotalCents: im.SubtotalCents,
		})
	}
	return receipt, nil
}

// PurchaseReceipts returns every receipt with its items ordered by id.
func (s *Store) PurchaseReceipts() ([]farmacia.PurchaseReceipt, error) {
	var models []purchaseReceiptModel
	if err := s.db.Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]farmacia.PurchaseReceipt, 0, len(models))
	for _, m := range models {
		receipt, err := s.receiptWithItems(m)
		if err != nil {
			return nil, err
		}
		out = append(out, receipt)
	}
	return out, nil
}
