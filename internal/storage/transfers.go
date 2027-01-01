package storage

import (
	"errors"
	"fmt"

	"farmacia-go/internal/farmacia"
	"gorm.io/gorm"
)

// TransferStock moves quantities between branches in one transaction. Each
// line writes a transfer_out movement on the source lot and a transfer_in
// movement on the destination lot.
func (s *Store) TransferStock(t farmacia.Transfer) (farmacia.Transfer, error) {
	validated, err := farmacia.NewTransfer(t)
	if err != nil {
		return farmacia.Transfer{}, err
	}
	var result farmacia.Transfer
	err = s.db.Transaction(func(tx *gorm.DB) error {
		transferModel := stockTransferModel{
			ID: validated.ID, FromBranchID: validated.FromBranchID, ToBranchID: validated.ToBranchID,
			At: formatTimestamp(validated.At), UserID: int64Ptr(validated.UserID), Note: validated.Note,
		}
		if err := tx.Create(&transferModel).Error; err != nil {
			return err
		}
		confirmed := validated
		confirmed.ID = transferModel.ID
		confirmed.Lines = make([]farmacia.TransferLine, len(validated.Lines))

		for i, line := range validated.Lines {
			var source lotModel
			if err := tx.First(&source, "id = ?", line.LotID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return fmt.Errorf("lot %d: %w", line.LotID, ErrNotFound)
				}
				return err
			}
			if source.BranchID != validated.FromBranchID {
				return fmt.Errorf("%w: lot %d", ErrLotBranchMismatch, source.ID)
			}
			sourceLot, err := lotFromModel(source)
			if err != nil {
				return err
			}

			outMovement := farmacia.StockMovement{
				LotID: source.ID, BranchID: validated.FromBranchID, Kind: farmacia.MovementTransferOut,
				Quantity: -line.Quantity, Reason: validated.Note, RefType: "stock_transfer",
				RefID: movementRefID(transferModel.ID), UserID: validated.UserID, At: validated.At,
			}
			validatedOut, err := farmacia.NewMovement(outMovement)
			if err != nil {
				return err
			}
			sourceNext, err := validatedOut.NextQuantityOnHand(sourceLot.QuantityOnHand)
			if err != nil {
				return err
			}
			outModel := movementToModel(validatedOut)
			if err := tx.Create(&outModel).Error; err != nil {
				return err
			}
			if err := tx.Model(&lotModel{}).Where("id = ?", source.ID).
				Update("quantity_on_hand", sourceNext).Error; err != nil {
				return err
			}

			var destination lotModel
			err = tx.Where(
				"product_id = ? AND branch_id = ? AND batch_number = ? AND expires_on = ?",
				sourceLot.ProductID, validated.ToBranchID, sourceLot.BatchNumber, formatDay(sourceLot.ExpiresOn),
			).First(&destination).Error
			switch {
			case errors.Is(err, gorm.ErrRecordNotFound):
				destLot, err := farmacia.NewLot(farmacia.Lot{
					ProductID: sourceLot.ProductID, BranchID: validated.ToBranchID,
					BatchNumber: sourceLot.BatchNumber, ExpiresOn: sourceLot.ExpiresOn,
					ManufacturedOn: sourceLot.ManufacturedOn, SupplierID: sourceLot.SupplierID,
					ReceivedCostCents: sourceLot.ReceivedCostCents, InitialQuantity: 0,
					QuantityOnHand: 0, Location: sourceLot.Location, Status: sourceLot.Status,
					Note: sourceLot.Note,
				})
				if err != nil {
					return err
				}
				destination = lotToModel(destLot)
				if err := tx.Create(&destination).Error; err != nil {
					return err
				}
			case err != nil:
				return err
			}

			destinationLot, err := lotFromModel(destination)
			if err != nil {
				return err
			}
			inMovement := farmacia.StockMovement{
				LotID: destination.ID, BranchID: validated.ToBranchID, Kind: farmacia.MovementTransferIn,
				Quantity: line.Quantity, Reason: validated.Note, RefType: "stock_transfer",
				RefID: movementRefID(transferModel.ID), UserID: validated.UserID, At: validated.At,
			}
			validatedIn, err := farmacia.NewMovement(inMovement)
			if err != nil {
				return err
			}
			destNext, err := validatedIn.NextQuantityOnHand(destinationLot.QuantityOnHand)
			if err != nil {
				return err
			}
			inModel := movementToModel(validatedIn)
			if err := tx.Create(&inModel).Error; err != nil {
				return err
			}
			if err := tx.Model(&lotModel{}).Where("id = ?", destination.ID).
				Update("quantity_on_hand", destNext).Error; err != nil {
				return err
			}

			lineModel := stockTransferLineModel{
				TransferID: transferModel.ID, LotID: source.ID, Quantity: line.Quantity,
			}
			if err := tx.Create(&lineModel).Error; err != nil {
				return err
			}
			line.ID = lineModel.ID
			line.TransferID = transferModel.ID
			confirmed.Lines[i] = line
		}
		result = confirmed
		return nil
	})
	if err != nil {
		return farmacia.Transfer{}, err
	}
	return result, nil
}
