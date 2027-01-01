package main

import (
	"errors"

	"farmacia-go/internal/farmacia"
	"farmacia-go/internal/storage"
)

// userMessage turns a domain or storage error into the text shown to the user.
func userMessage(err error) string {
	if err == nil {
		return ""
	}
	messages := []struct {
		target error
		text   string
	}{
		{farmacia.ErrCodeRequired, "El código es obligatorio."},
		{farmacia.ErrNameRequired, "El nombre es obligatorio."},
		{farmacia.ErrNegativePrice, "El precio no puede ser negativo."},
		{farmacia.ErrInvalidPackSize, "Las unidades por caja deben ser al menos 1."},
		{farmacia.ErrInvalidDispenseCategory, "La categoría de expendio no es válida."},
		{farmacia.ErrNegativeMinStock, "El stock mínimo no puede ser negativo."},
		{farmacia.ErrBranchRequired, "Elegí una sucursal."},
		{farmacia.ErrSupplierRequired, "Elegí un proveedor."},
		{farmacia.ErrProductRequired, "Elegí un producto en cada ítem."},
		{farmacia.ErrBatchRequired, "El número de lote es obligatorio."},
		{farmacia.ErrExpiresRequired, "La fecha de vencimiento es obligatoria."},
		{farmacia.ErrDateRequired, "La fecha es obligatoria."},
		{farmacia.ErrNumberRequired, "El número de comprobante es obligatorio."},
		{farmacia.ErrNoLines, "Agregá al menos un ítem."},
		{farmacia.ErrQuantityNotPositive, "La cantidad debe ser mayor a cero."},
		{farmacia.ErrQuantityNegative, "La cantidad no puede ser negativa."},
		{farmacia.ErrInvalidLotStatus, "El estado del lote no es válido."},
		{farmacia.ErrInsufficientStock, "No hay stock suficiente en esta sucursal."},
		{farmacia.ErrPointOfSaleRequired, "Elegí un punto de venta."},
		{farmacia.ErrCashSessionRequired, "Abrí un turno de caja antes de vender."},
		{farmacia.ErrCashSessionClosed, "El turno de caja ya está cerrado."},
		{farmacia.ErrInvalidSaleDocType, "El tipo de comprobante no es válido."},
		{farmacia.ErrInvalidDocType, "El tipo de documento no es válido."},
		{farmacia.ErrDocNumberRequired, "El número de documento es obligatorio."},
		{farmacia.ErrInvalidPaymentMethod, "El medio de pago no es válido."},
		{farmacia.ErrNoPayments, "Agregá al menos un pago."},
		{farmacia.ErrPaymentsMismatch, "Los pagos no coinciden con el total de la venta."},
		{farmacia.ErrInvalidAmount, "El importe debe ser mayor a cero."},
		{farmacia.ErrNegativeAmount, "El importe no puede ser negativo."},
		{farmacia.ErrInvalidCashMovementKind, "El tipo de movimiento no es válido."},
		{farmacia.ErrSaleVoided, "La venta está anulada."},
		{farmacia.ErrSaleAlreadyVoided, "La venta ya está anulada."},
		{farmacia.ErrSaleHasReturns, "La venta tiene devoluciones registradas."},
		{farmacia.ErrReturnExceedsSaleLine, "La cantidad a devolver supera la vendida."},
		{farmacia.ErrLicenseRequired, "La matrícula es obligatoria."},
		{farmacia.ErrInvalidPrescriptionKind, "El tipo de receta no es válido."},
		{farmacia.ErrInvalidInsurerKind, "El tipo de cobertura no es válido."},
		{farmacia.ErrPrescriberRequired, "Elegí un médico prescriptor."},
		{farmacia.ErrPatientDocRequired, "La receta archivada o valorada requiere el documento del paciente."},
		{farmacia.ErrPatientContactRequired, "La receta archivada o valorada requiere domicilio y teléfono del paciente."},
		{farmacia.ErrPrescribedNameRequired, "Indicá el producto o el nombre prescripto en cada ítem."},
		{farmacia.ErrPrescriptionRequired, "Esta venta requiere una receta."},
		{farmacia.ErrPrescriptionKindMismatch, "La receta elegida no corresponde a la categoría de expendio del producto."},
		{farmacia.ErrPrescriptionItemNotFound, "El producto no figura en la receta elegida."},
		{farmacia.ErrPrescriptionExpired, "La receta está vencida."},
		{farmacia.ErrPrescriptionNotYetValid, "La receta todavía no está vigente."},
		{farmacia.ErrDispenseExceedsPrescribed, "La cantidad supera lo indicado en la receta."},
		{farmacia.ErrInvalidValidityWindow, "La fecha de vigencia no puede ser anterior a la de emisión."},
		{farmacia.ErrInvalidCoveragePercent, "El porcentaje de cobertura debe estar entre 0 y 100."},
		{farmacia.ErrCustomerRequired, "Elegí un cliente."},
		{farmacia.ErrInsurerRequired, "Elegí una obra social o seguro."},
		{farmacia.ErrPolicyRequired, "Elegí una póliza."},
		{farmacia.ErrPolicyNotValid, "La póliza no está vigente para la fecha de la venta."},
		{farmacia.ErrInvalidPolicyWindow, "La fecha de fin de vigencia no puede ser anterior al inicio."},
		{farmacia.ErrCoverageExceedsTotal, "La cobertura supera el total de la venta."},
		{farmacia.ErrCoverageMismatch, "La cobertura y el copago no suman el total de la venta."},
		{farmacia.ErrCoveragePaymentMismatch, "El pago de cobertura no coincide con el monto cubierto."},
		{storage.ErrPolicyCustomerMismatch, "La póliza elegida no pertenece al cliente de la venta."},
		{storage.ErrNotFound, "El producto ya no existe."},
	}
	for _, m := range messages {
		if errors.Is(err, m.target) {
			return m.text
		}
	}
	return err.Error()
}
