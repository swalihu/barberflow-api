package tenant

import (
	"errors"
	"testing"
	"time"
)

func TestStatusConstantsRepresentActiveAndSuspended(t *testing.T) {
	if Active.String() != "active" {
		t.Errorf("Active.String() = %q, want %q", Active.String(), "active")
	}
	if Suspended.String() != "suspended" {
		t.Errorf("Suspended.String() = %q, want %q", Suspended.String(), "suspended")
	}
	if !Active.IsActive() {
		t.Error("Active.IsActive() = false, want true")
	}
	if Active.IsSuspended() {
		t.Error("Active.IsSuspended() = true, want false")
	}
	if !Suspended.IsSuspended() {
		t.Error("Suspended.IsSuspended() = false, want true")
	}
	if Suspended.IsActive() {
		t.Error("Suspended.IsActive() = true, want false")
	}
}

func TestStatusValidate(t *testing.T) {
	if err := Active.Validate(); err != nil {
		t.Errorf("Active.Validate() error: %v", err)
	}
	if err := Suspended.Validate(); err != nil {
		t.Errorf("Suspended.Validate() error: %v", err)
	}
	if err := Status("bogus").Validate(); err == nil {
		t.Error("Status(\"bogus\").Validate() = nil, want error")
	}
}

func TestNewTenantRejectsEmptyID(t *testing.T) {
	if _, err := NewTenant("", "Main Street Barbers"); !errors.Is(err, ErrEmptyTenantID) {
		t.Errorf("NewTenant with empty id = %v, want ErrEmptyTenantID", err)
	}
}

func TestNewTenantRejectsEmptyName(t *testing.T) {
	if _, err := NewTenant("t-1", ""); !errors.Is(err, ErrEmptyTenantName) {
		t.Errorf("NewTenant with empty name = %v, want ErrEmptyTenantName", err)
	}
}

func TestSetStatusRejectsInvalidStatus(t *testing.T) {
	tnt, err := NewTenant("t-1", "Main Street Barbers")
	if err != nil {
		t.Fatalf("NewTenant error: %v", err)
	}
	if err := tnt.SetStatus(Status("bogus")); err == nil {
		t.Error("SetStatus(\"bogus\") = nil, want error")
	}
	if !tnt.IsActive() {
		t.Error("tenant status changed despite invalid SetStatus")
	}
}

func TestSetStatusAcceptsValidStatus(t *testing.T) {
	tnt, err := NewTenant("t-1", "Main Street Barbers")
	if err != nil {
		t.Fatalf("NewTenant error: %v", err)
	}
	if err := tnt.SetStatus(Suspended); err != nil {
		t.Errorf("SetStatus(Suspended) error: %v", err)
	}
	if !tnt.IsSuspended() {
		t.Error("tenant not suspended after SetStatus(Suspended)")
	}
	if tnt.Status() != Suspended {
		t.Errorf("Status() = %q, want %q", tnt.Status(), Suspended)
	}
	if err := tnt.SetStatus(Active); err != nil {
		t.Errorf("SetStatus(Active) error: %v", err)
	}
	if !tnt.IsActive() {
		t.Error("tenant not active after SetStatus(Active)")
	}
}

func TestNewTenantIsActive(t *testing.T) {
	tnt, err := NewTenant("t-1", "Main Street Barbers")
	if err != nil {
		t.Fatalf("NewTenant error: %v", err)
	}
	if tnt.ID != "t-1" {
		t.Errorf("ID = %q, want %q", tnt.ID, "t-1")
	}
	if tnt.Name != "Main Street Barbers" {
		t.Errorf("Name = %q, want %q", tnt.Name, "Main Street Barbers")
	}
	if !tnt.IsActive() {
		t.Error("new tenant not active")
	}
	if tnt.IsSuspended() {
		t.Error("new tenant suspended")
	}
	if tnt.CreatedAt.IsZero() {
		t.Error("CreatedAt is zero")
	}
	if tnt.UpdatedAt.IsZero() {
		t.Error("UpdatedAt is zero")
	}
	if !tnt.UpdatedAt.Equal(tnt.CreatedAt) {
		t.Error("UpdatedAt != CreatedAt on new tenant")
	}
}

func TestSuspendAndReactivate(t *testing.T) {
	tnt, err := NewTenant("t-1", "Main Street Barbers")
	if err != nil {
		t.Fatalf("NewTenant error: %v", err)
	}

	time.Sleep(time.Millisecond) // ensure the clock advances
	tnt.Suspend()
	if !tnt.IsSuspended() {
		t.Error("tenant not suspended after Suspend()")
	}
	if tnt.IsActive() {
		t.Error("tenant active after Suspend()")
	}
	if !tnt.UpdatedAt.After(tnt.CreatedAt) {
		t.Error("UpdatedAt not advanced after Suspend()")
	}

	time.Sleep(time.Millisecond) // ensure the clock advances
	tnt.Reactivate()
	if !tnt.IsActive() {
		t.Error("tenant not active after Reactivate()")
	}
	if tnt.IsSuspended() {
		t.Error("tenant suspended after Reactivate()")
	}
	if !tnt.UpdatedAt.After(tnt.CreatedAt) {
		t.Error("UpdatedAt not advanced after Reactivate()")
	}
}

func TestScanReadsTenantFromRow(t *testing.T) {
	now := time.Now()
	row := &stubRow{
		id:        "t-1",
		name:      "Main Street Barbers",
		status:    string(Active),
		createdAt: now,
		updatedAt: now,
	}
	var tnt Tenant
	if err := tnt.Scan(row); err != nil {
		t.Fatalf("Scan error: %v", err)
	}
	if tnt.ID != "t-1" {
		t.Errorf("ID = %q, want %q", tnt.ID, "t-1")
	}
	if tnt.Name != "Main Street Barbers" {
		t.Errorf("Name = %q, want %q", tnt.Name, "Main Street Barbers")
	}
	if !tnt.IsActive() {
		t.Error("scanned tenant not active")
	}
	if !tnt.CreatedAt.Equal(now) {
		t.Errorf("CreatedAt = %v, want %v", tnt.CreatedAt, now)
	}
}

func TestScanRejectsInvalidStatus(t *testing.T) {
	row := &stubRow{
		id:        "t-1",
		name:      "Main Street Barbers",
		status:    "bogus",
		createdAt: time.Now(),
		updatedAt: time.Now(),
	}
	var tnt Tenant
	if err := tnt.Scan(row); err == nil {
		t.Error("Scan accepted invalid status, want error")
	}
}

// stubRow mimics *sql.Row for Scan testing without a database.
type stubRow struct {
	id        string
	name      string
	status    string
	createdAt time.Time
	updatedAt time.Time
}

func (s *stubRow) Scan(dest ...any) error {
	if len(dest) != 5 {
		return errors.New("stubRow: expected 5 destinations")
	}
	*dest[0].(*string) = s.id
	*dest[1].(*string) = s.name
	*dest[2].(*string) = s.status
	*dest[3].(*time.Time) = s.createdAt
	*dest[4].(*time.Time) = s.updatedAt
	return nil
}
