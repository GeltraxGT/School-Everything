// Unit tests that need no database. The guards they cover run
// before any pool access, so a refusal here is the same refusal a
// live query would hit.
package database

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestParseConfigDefaults(t *testing.T) {
	cfg, err := ParseConfig(DefaultConfig("postgres://localhost:5432/testdb"))
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if cfg.MaxConns != 8 {
		t.Errorf("MaxConns = %d, want 8", cfg.MaxConns)
	}
	if cfg.MinConns != 1 {
		t.Errorf("MinConns = %d, want 1", cfg.MinConns)
	}
	if cfg.MaxConnLifetime != 30*time.Minute {
		t.Errorf("MaxConnLifetime = %v, want 30m", cfg.MaxConnLifetime)
	}
	if cfg.MaxConnIdleTime != 5*time.Minute {
		t.Errorf("MaxConnIdleTime = %v, want 5m", cfg.MaxConnIdleTime)
	}
	if cfg.ConnConfig.ConnectTimeout != 5*time.Second {
		t.Errorf("ConnectTimeout = %v, want 5s", cfg.ConnConfig.ConnectTimeout)
	}
}

func TestParseConfigRejectsEmptyDSN(t *testing.T) {
	if _, err := ParseConfig(DefaultConfig("")); err == nil {
		t.Error("ParseConfig with empty DSN: got nil error, want an error")
	}
}

func TestParseConfigRejectsOversizedPool(t *testing.T) {
	cfg := DefaultConfig("postgres://localhost:5432/testdb")
	cfg.MaxConns = 64
	if _, err := ParseConfig(cfg); err == nil {
		t.Error("ParseConfig with MaxConns 64: got nil error, want an error")
	}
}

func TestParseConfigRejectsMinAboveMax(t *testing.T) {
	cfg := DefaultConfig("postgres://localhost:5432/testdb")
	cfg.MinConns = 9
	if _, err := ParseConfig(cfg); err == nil {
		t.Error("ParseConfig with MinConns above MaxConns: got nil error, want an error")
	}
}

func TestRequireTenantRefusesEmpty(t *testing.T) {
	for _, id := range []string{"", "   "} {
		if err := RequireTenant(id); err == nil {
			t.Errorf("RequireTenant(%q): got nil error, want ErrEmptyTenant", id)
		}
	}
	if err := RequireTenant("tenant-a"); err != nil {
		t.Errorf("RequireTenant(tenant-a): got %v, want nil", err)
	}
}

func TestQueryTenantRefusesEmptyTenantWithoutDB(t *testing.T) {
	db := &DB{}
	_, err := db.QueryTenant(context.Background(), "", "SELECT 1 WHERE tenant_id = $1", "tenant-a")
	if err == nil {
		t.Fatal("QueryTenant with empty tenant: got nil error, want ErrEmptyTenant")
	}
	if !strings.Contains(err.Error(), "tenant_id is empty") {
		t.Errorf("QueryTenant error = %v, want it to mention the empty tenant", err)
	}
}

func TestQueryTenantRefusesQueryWithoutTenantFilter(t *testing.T) {
	db := &DB{}
	_, err := db.QueryTenant(context.Background(), "tenant-a", "SELECT * FROM outbox_events")
	if err == nil {
		t.Fatal("QueryTenant without a tenant_id filter: got nil error, want ErrTenantFilterMissing")
	}
	if !strings.Contains(err.Error(), "tenant_id") {
		t.Errorf("QueryTenant error = %v, want it to mention tenant_id", err)
	}
}

func TestExecTenantRefusesEmptyTenantWithoutDB(t *testing.T) {
	db := &DB{}
	_, err := db.ExecTenant(context.Background(), "", "DELETE FROM outbox_events WHERE tenant_id = $1", "tenant-a")
	if err == nil {
		t.Fatal("ExecTenant with empty tenant: got nil error, want an error")
	}
}

func TestNewTenantQuerierRefusesEmptyTenant(t *testing.T) {
	if _, err := NewTenantQuerier(&DB{}, ""); err == nil {
		t.Error("NewTenantQuerier with empty tenant: got nil error, want an error")
	}
}

func TestHealthWithoutPool(t *testing.T) {
	if err := (&DB{}).Health(context.Background()); err == nil {
		t.Error("Health with no pool: got nil error, want an error")
	}
}

func TestNewMigratorRefusesNilDB(t *testing.T) {
	if _, err := NewMigrator(nil, nil, "."); err == nil {
		t.Error("NewMigrator with nil DB: got nil error, want an error")
	}
}
