package farmacia

import (
	"strings"
	"time"
)

// CustomerDocType is the identity document a customer presents in Bolivia.
type CustomerDocType string

const (
	CustomerCI       CustomerDocType = "ci"
	CustomerCE       CustomerDocType = "ce"
	CustomerNIT      CustomerDocType = "nit"
	CustomerPassport CustomerDocType = "passport"
)

// Valid reports whether the document type is one of the four allowed values.
func (t CustomerDocType) Valid() bool {
	switch t {
	case CustomerCI, CustomerCE, CustomerNIT, CustomerPassport:
		return true
	}
	return false
}

// ParseCustomerDocType converts stored text into a valid document type.
func ParseCustomerDocType(text string) (CustomerDocType, error) {
	t := CustomerDocType(text)
	if !t.Valid() {
		return "", ErrInvalidDocType
	}
	return t, nil
}

// Customer is a person or company a sale can name. BirthDate is optional.
type Customer struct {
	ID        int64
	Name      string
	DocType   CustomerDocType
	DocNumber string
	BirthDate time.Time
	Phone     string
	Address   string
	Notes     string
}

// NewCustomer validates a customer's name and identity document.
func NewCustomer(c Customer) (Customer, error) {
	if strings.TrimSpace(c.Name) == "" {
		return Customer{}, ErrNameRequired
	}
	if !c.DocType.Valid() {
		return Customer{}, ErrInvalidDocType
	}
	if strings.TrimSpace(c.DocNumber) == "" {
		return Customer{}, ErrDocNumberRequired
	}
	return c, nil
}

// PointOfSale is a till inside a branch.
type PointOfSale struct {
	ID       int64
	BranchID int64
	Code     string
	Name     string
	IsActive bool
}

// NewPointOfSale validates a till's branch, code and name.
func NewPointOfSale(p PointOfSale) (PointOfSale, error) {
	if p.BranchID <= 0 {
		return PointOfSale{}, ErrBranchRequired
	}
	if strings.TrimSpace(p.Code) == "" {
		return PointOfSale{}, ErrCodeRequired
	}
	if strings.TrimSpace(p.Name) == "" {
		return PointOfSale{}, ErrNameRequired
	}
	return p, nil
}
