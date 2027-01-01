package farmacia

import (
	"strings"
	"time"
)

// Branch is a pharmacy location or warehouse. All stock hangs off a branch.
type Branch struct {
	ID       int64
	Code     string
	Name     string
	Address  string
	Phone    string
	IsActive bool
}

// NewBranch validates a branch.
func NewBranch(b Branch) (Branch, error) {
	if strings.TrimSpace(b.Code) == "" {
		return Branch{}, ErrCodeRequired
	}
	if strings.TrimSpace(b.Name) == "" {
		return Branch{}, ErrNameRequired
	}
	return b, nil
}

// Role is the job a user does in the pharmacy.
type Role string

const (
	RoleAdmin      Role = "admin"
	RolePharmacist Role = "pharmacist"
	RoleCashier    Role = "cashier"
)

// Valid reports whether the role is one of the three allowed values.
func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RolePharmacist, RoleCashier:
		return true
	}
	return false
}

// ParseRole converts stored text into a valid role.
func ParseRole(text string) (Role, error) {
	r := Role(text)
	if !r.Valid() {
		return "", ErrInvalidRole
	}
	return r, nil
}

// User is a member of staff. LicenseNumber is the regente farmacéutico's
// professional licence when the user is a pharmacist.
type User struct {
	ID            int64
	Name          string
	Role          Role
	LicenseNumber string
	IsActive      bool
}

// NewUser validates a user.
func NewUser(u User) (User, error) {
	if strings.TrimSpace(u.Name) == "" {
		return User{}, ErrNameRequired
	}
	if !u.Role.Valid() {
		return User{}, ErrInvalidRole
	}
	return u, nil
}

// Laboratory is the maker of a product.
type Laboratory struct {
	ID   int64
	Name string
}

// NewLaboratory validates a laboratory.
func NewLaboratory(l Laboratory) (Laboratory, error) {
	if strings.TrimSpace(l.Name) == "" {
		return Laboratory{}, ErrNameRequired
	}
	return l, nil
}

// Supplier is a company the pharmacy buys from.
type Supplier struct {
	ID       int64
	Name     string
	TaxID    string
	Phone    string
	Email    string
	Address  string
	IsActive bool
}

// NewSupplier validates a supplier.
func NewSupplier(s Supplier) (Supplier, error) {
	if strings.TrimSpace(s.Name) == "" {
		return Supplier{}, ErrNameRequired
	}
	return s, nil
}

// AuditEntry is one row of the audit log. UserID is 0 when there is no user.
type AuditEntry struct {
	ID       int64
	At       time.Time
	UserID   int64
	Entity   string
	EntityID string
	Action   string
	Reason   string
}

// NewAuditEntry validates an audit entry.
func NewAuditEntry(e AuditEntry) (AuditEntry, error) {
	if e.At.IsZero() {
		return AuditEntry{}, ErrDateRequired
	}
	if strings.TrimSpace(e.Entity) == "" {
		return AuditEntry{}, ErrEntityRequired
	}
	if strings.TrimSpace(e.Action) == "" {
		return AuditEntry{}, ErrActionRequired
	}
	return e, nil
}
