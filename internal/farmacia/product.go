// Package farmacia holds the pharmacy's domain: catalogue, lots, stock and
// purchasing. It knows nothing about SQLite or FluidUI, so it can be tested
// without opening a window.
package farmacia

import (
	"strings"
	"time"
)

// DispenseCategory is the legal way a product may be sold in Bolivia.
type DispenseCategory string

const (
	DispenseOTC         DispenseCategory = "otc"
	DispenseReceta      DispenseCategory = "receta"
	DispenseArchivada   DispenseCategory = "archivada"
	DispenseValorada    DispenseCategory = "valorada"
	DispenseRestringido DispenseCategory = "restringido"
)

// Valid reports whether the category is one of the five allowed values.
func (c DispenseCategory) Valid() bool {
	switch c {
	case DispenseOTC, DispenseReceta, DispenseArchivada, DispenseValorada, DispenseRestringido:
		return true
	}
	return false
}

// ParseDispenseCategory converts stored text into a valid category.
func ParseDispenseCategory(text string) (DispenseCategory, error) {
	c := DispenseCategory(text)
	if !c.Valid() {
		return "", ErrInvalidDispenseCategory
	}
	return c, nil
}

// Product is an item the pharmacy buys and sells. Prices live in product_prices
// so the history is preserved; GenericName is the DCI.
type Product struct {
	ID                int64
	Code              string
	Barcode           string
	Name              string
	GenericName       string
	LaboratoryID      int64
	Form              string
	Strength          string
	PackSize          int
	Unit              string
	DispenseCategory  DispenseCategory
	RegistroSanitario string
	MinStock          int
	IsActive          bool
}

// NewProduct validates the product and fills defaults for optional fields.
func NewProduct(p Product) (Product, error) {
	if strings.TrimSpace(p.Code) == "" {
		return Product{}, ErrCodeRequired
	}
	if strings.TrimSpace(p.Name) == "" {
		return Product{}, ErrNameRequired
	}
	if p.PackSize < 1 {
		return Product{}, ErrInvalidPackSize
	}
	if p.MinStock < 0 {
		return Product{}, ErrNegativeMinStock
	}
	if !p.DispenseCategory.Valid() {
		return Product{}, ErrInvalidDispenseCategory
	}
	if strings.TrimSpace(p.Unit) == "" {
		p.Unit = "unit"
	}
	return p, nil
}

// Boxes splits a quantity of units into whole boxes and loose units, the way
// the shop shows it: 53 units of a 20-unit box is 2 boxes and 13 loose units.
func (p Product) Boxes(units int) (boxes, loose int) {
	if p.PackSize <= 0 {
		return 0, units
	}
	return units / p.PackSize, units % p.PackSize
}

// BoxPriceCents is what a whole box costs at the given unit price in cents.
func (p Product) BoxPriceCents(unitPriceCents int64) int64 {
	return unitPriceCents * int64(p.PackSize)
}

// Price is one row of a product's price history. Money is kept in cents so
// prices never touch floating point.
type Price struct {
	ID         int64
	ProductID  int64
	PriceCents int64
	ValidFrom  time.Time
}

// NewPrice validates one price history entry.
func NewPrice(p Price) (Price, error) {
	if p.ProductID <= 0 {
		return Price{}, ErrProductRequired
	}
	if p.PriceCents < 0 {
		return Price{}, ErrNegativePrice
	}
	if p.ValidFrom.IsZero() {
		return Price{}, ErrDateRequired
	}
	return p, nil
}

// CurrentPrice returns the price with the latest ValidFrom. When two rows share
// the same ValidFrom, the higher ID wins, so the last row inserted is current.
func CurrentPrice(prices []Price) (Price, bool) {
	var best Price
	found := false
	for _, p := range prices {
		if !found || p.ValidFrom.After(best.ValidFrom) ||
			(p.ValidFrom.Equal(best.ValidFrom) && p.ID > best.ID) {
			best = p
			found = true
		}
	}
	return best, found
}
