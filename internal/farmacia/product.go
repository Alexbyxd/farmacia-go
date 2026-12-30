// Package farmacia holds the pharmacy's domain: products, lots, purchases
// and sales. It knows nothing about SQLite or FluidUI, so it can be tested
// without opening a window.
package farmacia

import "strings"

// Product is an item the pharmacy buys and sells.
// Money is kept in cents so prices never touch floating point.
// PriceCents is the price of one unit, and PackSize is how many units a box
// holds, so the shop can show stock as boxes plus loose units.
type Product struct {
	Code       string
	Name       string
	PriceCents int64
	PackSize   int
}

// NewProduct validates the fields and returns a Product ready to be stored.
func NewProduct(code, name string, priceCents int64, packSize int) (Product, error) {
	if strings.TrimSpace(code) == "" {
		return Product{}, ErrCodeRequired
	}
	if strings.TrimSpace(name) == "" {
		return Product{}, ErrNameRequired
	}
	if priceCents < 0 {
		return Product{}, ErrNegativePrice
	}
	if packSize < 1 {
		return Product{}, ErrInvalidPackSize
	}
	return Product{Code: code, Name: name, PriceCents: priceCents, PackSize: packSize}, nil
}

// Boxes splits a quantity of units into whole boxes and loose units, the way
// the shop shows it: 53 units of a 20-unit box is 2 boxes and 13 loose units.
func (p Product) Boxes(units int) (boxes, loose int) {
	return units / p.PackSize, units % p.PackSize
}

// BoxPriceCents is what a whole box costs at the product's unit price.
func (p Product) BoxPriceCents() int64 {
	return p.PriceCents * int64(p.PackSize)
}
