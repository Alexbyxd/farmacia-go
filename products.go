package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"farmacia-go/internal/farmacia"
	"farmacia-go/internal/storage"
)

// productForm is the text shape of a product while it is being edited. The
// price is typed in pesos and converted to cents on save.
type productForm struct {
	Code     string
	Name     string
	Price    string // pesos, "2599" or "2599,00"
	PackSize string // "20"
}

// saveProduct validates the form, stores the product, reloads products and
// lots, clears the form and returns to the list.
func (m *productsModel) saveProduct(p productForm) error {
	cents, err := parsePesosToCents(p.Price)
	if err != nil {
		return err
	}
	packSize, err := strconv.Atoi(strings.TrimSpace(p.PackSize))
	if err != nil {
		return fmt.Errorf("unidades por caja inválidas: %q", p.PackSize)
	}
	product, err := farmacia.NewProduct(p.Code, p.Name, cents, packSize)
	if err != nil {
		return errors.New(userMessage(err))
	}
	if err := m.store.SaveProduct(product); err != nil {
		return err
	}
	if err := reloadCatalog(m.store, m); err != nil {
		return err
	}
	m.form.Set(productForm{})
	m.editing.Set(false)
	m.mode.Set(productListPage)
	return nil
}

// deleteProduct removes the product waiting for confirmation and reloads the
// catalogue.
func (m *productsModel) deleteProduct() error {
	product := m.deleteTarget.Get()
	if product.Code == "" {
		return nil
	}
	if err := m.store.DeleteProduct(product.Code); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			return errors.New(userMessage(err))
		}
		return errors.New("No se puede eliminar: el producto tiene stock, compras o ventas registradas.")
	}
	if err := reloadCatalog(m.store, m); err != nil {
		return errors.New(userMessage(err))
	}
	m.form.Set(productForm{})
	m.editing.Set(false)
	m.deleteTarget.Set(farmacia.Product{})
	return nil
}

// reloadCatalog reads products and lots again and updates the list model.
func reloadCatalog(store *storage.Store, m *productsModel) error {
	products, err := store.Products()
	if err != nil {
		return err
	}
	lots, err := store.Lots()
	if err != nil {
		return err
	}
	m.data.Set(catalogData{Products: products, Lots: lots})
	return nil
}

// parsePesosToCents reads a price typed in pesos, with a comma or a dot as
// decimal separator, and returns cents rounded to the nearest cent.
func parsePesosToCents(text string) (int64, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0, fmt.Errorf("ingresá un precio")
	}
	normalized := strings.Replace(trimmed, ",", ".", 1)
	if strings.Count(normalized, ".") > 1 {
		return 0, fmt.Errorf("precio inválido: %q", text)
	}
	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("precio inválido: %q", text)
	}
	return int64(math.Round(value * 100)), nil
}

// formatCentsToPesos renders cents as pesos with two decimals and a comma,
// for example 259900 -> "2599,00".
func formatCentsToPesos(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d,%02d", sign, cents/100, cents%100)
}
