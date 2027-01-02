// Package tenant defines the BarberFlow multi-tenant domain model.
//
// A tenant represents a single barbershop business. Every tenant-scoped
// resource (shop, staff, customer, service, queue entry, ...) belongs to
// exactly one tenant. Tenant lifecycle is modeled explicitly: a tenant is
// either active (serving customers) or suspended (all access denied).
package tenant

import (
	"errors"
	"fmt"
	"time"
)

// Status represents the lifecycle state of a tenant.
type Status string

const (
	// Active means the tenant is operating normally and may serve customers.
	Active Status = "active"
	// Suspended means the tenant is suspended and all access is denied.
	Suspended Status = "suspended"
)

// IsActive reports whether the tenant is in the active state.
func (s Status) IsActive() bool {
	return s == Active
}

// IsSuspended reports whether the tenant is in the suspended state.
func (s Status) IsSuspended() bool {
	return s == Suspended
}

// String returns the status as a database-friendly string.
func (s Status) String() string {
	return string(s)
}

// Validate returns an error if the status is not a known tenant state.
func (s Status) Validate() error {
	switch s {
	case Active, Suspended:
		return nil
	default:
		return fmt.Errorf("invalid tenant status: %q", string(s))
	}
}

var (
	// ErrEmptyTenantID is returned when a tenant is created without an id.
	ErrEmptyTenantID = errors.New("tenant id is required")
	// ErrEmptyTenantName is returned when a tenant is created without a name.
	ErrEmptyTenantName = errors.New("tenant name is required")
)

// Tenant is the domain model for a barbershop business (tenant).
type Tenant struct {
	ID        string
	Name      string
	status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Status returns the tenant's current lifecycle status.
func (t *Tenant) Status() Status {
	return t.status
}

// SetStatus transitions the tenant to a new lifecycle status after validating
// it. Invalid statuses are rejected and leave the tenant unchanged.
func (t *Tenant) SetStatus(s Status) error {
	if err := s.Validate(); err != nil {
		return err
	}
	t.status = s
	t.UpdatedAt = time.Now()
	return nil
}

// NewTenant builds a new tenant in the active state. It rejects empty id or
// name values.
func NewTenant(id, name string) (Tenant, error) {
	if id == "" {
		return Tenant{}, ErrEmptyTenantID
	}
	if name == "" {
		return Tenant{}, ErrEmptyTenantName
	}
	now := time.Now()
	return Tenant{
		ID:        id,
		Name:      name,
		status:    Active,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

// Suspend transitions the tenant to the suspended state.
func (t *Tenant) Suspend() {
	t.status = Suspended
	t.UpdatedAt = time.Now()
}

// Reactivate transitions the tenant back to the active state.
func (t *Tenant) Reactivate() {
	t.status = Active
	t.UpdatedAt = time.Now()
}

// IsActive reports whether the tenant is active.
func (t *Tenant) IsActive() bool {
	return t.status.IsActive()
}

// IsSuspended reports whether the tenant is suspended.
func (t *Tenant) IsSuspended() bool {
	return t.status.IsSuspended()
}

// rowScanner is satisfied by *sql.Row and test doubles, allowing Tenant.Scan
// to be used with real database rows or in-memory fixtures.
type rowScanner interface {
	Scan(dest ...any) error
}

// Scan reads a Tenant from a row. Expected column order: id, name, status,
// created_at, updated_at.
func (t *Tenant) Scan(row rowScanner) error {
	var status string
	if err := row.Scan(&t.ID, &t.Name, &status, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return fmt.Errorf("scan tenant: %w", err)
	}
	if err := t.SetStatus(Status(status)); err != nil {
		return fmt.Errorf("invalid tenant status: %w", err)
	}
	return nil
}
