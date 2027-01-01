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
		{storage.ErrNotFound, "El producto ya no existe."},
	}
	for _, m := range messages {
		if errors.Is(err, m.target) {
			return m.text
		}
	}
	return err.Error()
}
