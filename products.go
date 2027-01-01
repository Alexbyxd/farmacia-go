package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"farmacia-go/internal/farmacia"
	"farmacia-go/internal/storage"
)

// productForm is the text shape of a product while it is being edited. Prices
// are typed in pesos and converted to cents on save.
type productForm struct {
	ID                int64
	IsActive          bool
	Barcode           string
	Code              string
	Name              string
	GenericName       string
	DispenseCategory  string
	Laboratory        string
	Form              string
	Strength          string
	PackSize          string
	Unit              string
	RegistroSanitario string
	MinStock          string
	Price             string // pesos; on edit, blank keeps the current price
}

// saveProduct validates the form, stores the product and, when a price was
// entered, appends a new product_prices row, reloads the catalogue and returns
// to the list.
func (m *productsModel) saveProduct(p productForm) error {
	packSize, err := strconv.Atoi(strings.TrimSpace(p.PackSize))
	if err != nil || packSize < 1 {
		return errors.New(userMessage(farmacia.ErrInvalidPackSize))
	}
	minStock, err := parseMinStock(p.MinStock)
	if err != nil {
		return err
	}
	category, err := farmacia.ParseDispenseCategory(strings.TrimSpace(p.DispenseCategory))
	if err != nil {
		return errors.New(userMessage(err))
	}

	priceText := strings.TrimSpace(p.Price)
	var cents int64
	if p.ID == 0 && priceText == "" {
		return errors.New("Ingresá el precio por unidad.")
	}
	if priceText != "" {
		cents, err = parsePesosToCents(priceText)
		if err != nil {
			return err
		}
	}

	var history []farmacia.Price
	if p.ID != 0 {
		history, err = m.store.PriceHistory(p.ID)
		if err != nil {
			return err
		}
	}

	laboratoryID, err := resolveLaboratoryID(m.store, p.Laboratory)
	if err != nil {
		return err
	}

	product, err := farmacia.NewProduct(farmacia.Product{
		ID:                p.ID,
		Code:              p.Code,
		Barcode:           p.Barcode,
		Name:              p.Name,
		GenericName:       p.GenericName,
		LaboratoryID:      laboratoryID,
		Form:              p.Form,
		Strength:          p.Strength,
		PackSize:          packSize,
		Unit:              p.Unit,
		DispenseCategory:  category,
		RegistroSanitario: p.RegistroSanitario,
		MinStock:          minStock,
		IsActive:          p.IsActive,
	})
	if err != nil {
		return errors.New(userMessage(err))
	}
	saved, err := m.store.SaveProduct(product)
	if err != nil {
		return errors.New(userMessage(err))
	}

	if p.ID == 0 || priceText != "" {
		price, err := farmacia.NewPrice(farmacia.Price{
			ProductID:  saved.ID,
			PriceCents: cents,
			ValidFrom:  nextPriceValidFrom(time.Now().UTC(), history),
		})
		if err != nil {
			return errors.New(userMessage(err))
		}
		if _, err := m.store.AddPrice(price); err != nil {
			return errors.New(userMessage(err))
		}
	}

	if err := reloadCatalog(m.store, m); err != nil {
		return err
	}
	m.form.Set(productForm{})
	m.editing.Set(false)
	m.mode.Set(productListPage)
	return nil
}

// parseMinStock reads the minimum stock field; blank means no minimum.
func parseMinStock(text string) (int, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0, nil
	}
	value, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, fmt.Errorf("stock mínimo inválido: %q", text)
	}
	if value < 0 {
		return 0, errors.New(userMessage(farmacia.ErrNegativeMinStock))
	}
	return value, nil
}

// resolveLaboratoryID finds a laboratory by name case-insensitively and
// creates it when it does not exist yet. A blank name means no laboratory.
func resolveLaboratoryID(store *storage.Store, name string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, nil
	}
	laboratories, err := store.Laboratories()
	if err != nil {
		return 0, err
	}
	for _, laboratory := range laboratories {
		if strings.EqualFold(strings.TrimSpace(laboratory.Name), name) {
			return laboratory.ID, nil
		}
	}
	saved, err := store.SaveLaboratory(farmacia.Laboratory{Name: name})
	if err != nil {
		return 0, err
	}
	return saved.ID, nil
}

// nextPriceValidFrom picks a valid_from strictly after the current price so a
// newly appended row is always the current one.
func nextPriceValidFrom(now time.Time, history []farmacia.Price) time.Time {
	validFrom := now.UTC()
	if current, ok := farmacia.CurrentPrice(history); ok && !validFrom.After(current.ValidFrom) {
		validFrom = current.ValidFrom.Add(time.Nanosecond)
	}
	return validFrom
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
		return errors.New("No se puede eliminar: el producto tiene lotes o compras registradas.")
	}
	if err := reloadCatalog(m.store, m); err != nil {
		return errors.New(userMessage(err))
	}
	m.form.Set(productForm{})
	m.editing.Set(false)
	m.deleteTarget.Set(farmacia.Product{})
	return nil
}

// loadCatalog reads every collection the Products screen joins together.
func loadCatalog(store *storage.Store) (catalogData, error) {
	products, err := store.Products()
	if err != nil {
		return catalogData{}, err
	}
	lots, err := store.Lots()
	if err != nil {
		return catalogData{}, err
	}
	prices, err := store.Prices()
	if err != nil {
		return catalogData{}, err
	}
	branches, err := store.Branches()
	if err != nil {
		return catalogData{}, err
	}
	laboratories, err := store.Laboratories()
	if err != nil {
		return catalogData{}, err
	}
	suppliers, err := store.Suppliers()
	if err != nil {
		return catalogData{}, err
	}
	receipts, err := store.PurchaseReceipts()
	if err != nil {
		return catalogData{}, err
	}
	customers, err := store.Customers()
	if err != nil {
		return catalogData{}, err
	}
	pointsOfSale, err := store.PointsOfSale()
	if err != nil {
		return catalogData{}, err
	}
	sessions, err := store.CashSessions()
	if err != nil {
		return catalogData{}, err
	}
	var cashMovements []farmacia.CashMovement
	for _, session := range sessions {
		movements, err := store.CashMovementsBySession(session.ID)
		if err != nil {
			return catalogData{}, err
		}
		cashMovements = append(cashMovements, movements...)
	}
	sales, err := store.Sales()
	if err != nil {
		return catalogData{}, err
	}
	users, err := store.Users()
	if err != nil {
		return catalogData{}, err
	}
	prescribers, err := store.Prescribers()
	if err != nil {
		return catalogData{}, err
	}
	prescriptions, err := store.Prescriptions()
	if err != nil {
		return catalogData{}, err
	}
	dispensings, err := store.Dispensings()
	if err != nil {
		return catalogData{}, err
	}
	insurers, err := store.Insurers()
	if err != nil {
		return catalogData{}, err
	}
	policies, err := store.PatientPolicies()
	if err != nil {
		return catalogData{}, err
	}
	coverages, err := store.SaleCoverages()
	if err != nil {
		return catalogData{}, err
	}
	return catalogData{
		Products:        products,
		Lots:            lots,
		Prices:          prices,
		Branches:        branches,
		Laboratories:    laboratories,
		Suppliers:       suppliers,
		Receipts:        receipts,
		Customers:       customers,
		PointsOfSale:    pointsOfSale,
		CashSessions:    sessions,
		CashMovements:   cashMovements,
		Sales:           sales,
		Users:           users,
		Prescribers:     prescribers,
		Prescriptions:   prescriptions,
		Dispensings:     dispensings,
		Insurers:        insurers,
		PatientPolicies: policies,
		Coverages:       coverages,
	}, nil
}

// reloadCatalog reads the catalogue again and updates the list model.
func reloadCatalog(store *storage.Store, m *productsModel) error {
	data, err := loadCatalog(store)
	if err != nil {
		return err
	}
	if !hasBranch(data.Branches, parseBranchID(m.branch.Get())) {
		if len(data.Branches) > 0 {
			m.branch.Set(strconv.FormatInt(data.Branches[0].ID, 10))
		} else {
			m.branch.Set("0")
		}
	}
	m.data.Set(data)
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
