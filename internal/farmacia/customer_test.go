package farmacia

import (
	"errors"
	"testing"
	"time"
)

func TestCustomerDocType(t *testing.T) {
	for _, text := range []string{"ci", "ce", "nit", "passport"} {
		if _, err := ParseCustomerDocType(text); err != nil {
			t.Errorf("ParseCustomerDocType(%q) error = %v", text, err)
		}
	}
	for _, text := range []string{"", "dni", "CI"} {
		if _, err := ParseCustomerDocType(text); !errors.Is(err, ErrInvalidDocType) {
			t.Errorf("ParseCustomerDocType(%q) error = %v, want %v", text, err, ErrInvalidDocType)
		}
	}
}

func TestNewCustomer(t *testing.T) {
	valid := Customer{
		Name: "Ana Perez", DocType: CustomerCI, DocNumber: "1234567",
		BirthDate: time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC),
		Phone:     "77712345", Address: "Calle 1",
	}
	tests := []struct {
		name    string
		mutate  func(*Customer)
		wantErr error
	}{
		{name: "valid ci"},
		{name: "valid ce", mutate: func(c *Customer) { c.DocType = CustomerCE }},
		{name: "valid nit", mutate: func(c *Customer) { c.DocType = CustomerNIT }},
		{name: "valid passport", mutate: func(c *Customer) { c.DocType = CustomerPassport }},
		{name: "missing name", mutate: func(c *Customer) { c.Name = "  " }, wantErr: ErrNameRequired},
		{name: "missing doc type", mutate: func(c *Customer) { c.DocType = "" }, wantErr: ErrInvalidDocType},
		{name: "unknown doc type", mutate: func(c *Customer) { c.DocType = "dni" }, wantErr: ErrInvalidDocType},
		{name: "missing doc number", mutate: func(c *Customer) { c.DocNumber = "  " }, wantErr: ErrDocNumberRequired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := valid
			if tt.mutate != nil {
				tt.mutate(&c)
			}
			_, err := NewCustomer(c)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewCustomer() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
