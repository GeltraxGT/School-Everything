// RLS tests against a real PostgreSQL. Skipped, never faked,
// when TEST_DATABASE_URL is unset (see testDB in
// repository_test.go).
//
// These tests prove the policy logic enforces tenant scope when
// enforcement is on. They do not claim the policies currently
// constrain the application: the app connects as the table owner,
// and an owner bypasses RLS unless FORCE is set. See
// docs/database/RLS.md for the owner caveat and what must change
// before the policies bite the application.
package database

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

var rlsTables = []string{
	"users",
	"user_tenant_memberships",
	"sessions",
	"refresh_tokens",
	"invitations",
	"outbox_events",
	"conversations",
	"conversation_members",
	"messages",
	"message_reactions",
	"message_reads",
	"message_attachments",
	"blocks",
	"moderation_reports",
	"message_edits",
	"notifications",
	"notification_preferences",
	"notification_templates",
	"devices",
	"push_deliveries",
}

var rlsPolicies = map[string]string{
	"users":                    "users_global",
	"user_tenant_memberships":  "memberships_tenant_isolation",
	"sessions":                 "sessions_tenant_isolation",
	"refresh_tokens":           "refresh_tokens_tenant_isolation",
	"invitations":              "invitations_tenant_isolation",
	"outbox_events":            "outbox_tenant_isolation",
	"conversations":            "conversations_tenant_isolation",
	"conversation_members":     "conversation_members_tenant_isolation",
	"messages":                 "messages_tenant_isolation",
	"message_reactions":        "message_reactions_tenant_isolation",
	"message_reads":            "message_reads_tenant_isolation",
	"message_attachments":      "message_attachments_tenant_isolation",
	"blocks":                   "blocks_tenant_isolation",
	"moderation_reports":       "moderation_reports_tenant_isolation",
	"message_edits":            "message_edits_tenant_isolation",
	"notifications":            "notifications_tenant_isolation",
	"notification_preferences": "notification_preferences_tenant_isolation",
	"notification_templates":   "notification_templates_tenant_isolation",
	"devices":                  "devices_tenant_isolation",
	"push_deliveries":          "push_deliveries_tenant_isolation",
}

// TestRLSEnabledAndPoliciesExist reads the catalogs: every table
// in scope must have RLS enabled, and its policy must exist with a
// definition that references the tenant session setting (except
// users_global, which is permissive by design).
func TestRLSEnabledAndPoliciesExist(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	for _, table := range rlsTables {
		var enabled bool
		err := db.Pool().QueryRow(ctx,
			`SELECT relrowsecurity FROM pg_class
			 WHERE relname = $1 AND relnamespace = 'public'::regnamespace`, table).Scan(&enabled)
		if err != nil {
			t.Fatalf("read relrowsecurity for %s: %v", table, err)
		}
		if !enabled {
			t.Errorf("RLS is not enabled on %s", table)
		}
	}
	for table, policy := range rlsPolicies {
		var def string
		err := db.Pool().QueryRow(ctx,
			`SELECT pg_get_expr(polqual, polrelid) || ' / ' ||
				coalesce(pg_get_expr(polwithcheck, polrelid), '')
			 FROM pg_policy WHERE polname = $1
			 AND polrelid = to_regclass($2)`, policy, "public."+table).Scan(&def)
		if err != nil {
			t.Fatalf("read policy %s on %s: %v", policy, table, err)
		}
		if table != "users" && !strings.Contains(def, "app.current_tenant_id") {
			t.Errorf("policy %s on %s does not reference app.current_tenant_id: %q", policy, table, def)
		}
	}
}

// TestRLSPoliciesEnforceTenantScope forces RLS inside one
// transaction (rolled back, so the database is unchanged) and
// proves the tenant policies hide the other tenant's rows and
// reject a cross-tenant insert, while the current tenant's rows
// stay visible.
func TestRLSPoliciesEnforceTenantScope(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	// Tenant IDs must be valid UUIDs for the invitations table.
	tenantA := "11111111-1111-1111-1111-111111111111"
	tenantB := "22222222-2222-2222-2222-222222222222"
	eventA := "rls-proof-a-" + suffix
	eventB := "rls-proof-b-" + suffix

	// Seed one row per tenant in each tenant-scoped table before
	// enforcement is switched on. The owner bypasses RLS, so the
	// seeds land regardless of the session setting.
	seedOutboxRow(t, ctx, db, tenantA, eventA)
	seedOutboxRow(t, ctx, db, tenantB, eventB)
	for _, tenant := range []string{tenantA, tenantB} {
		_, err := db.Pool().Exec(ctx,
			`INSERT INTO invitations
				(tenant_id, email, token_hash, expires_at)
			 VALUES ($1, $2, $3, now() + interval '1 day')`,
			tenant, "rls-"+suffix+"@example.test", "rls-hash-"+suffix+"-"+tenant[:8])
		if err != nil {
			t.Fatalf("seed invitation for %s: %v", tenant, err)
		}
	}
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM outbox_events WHERE event_id IN ($1, $2)`, eventA, eventB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM invitations WHERE token_hash IN ($1, $2)`,
			"rls-hash-"+suffix+"-"+tenantA[:8], "rls-hash-"+suffix+"-"+tenantB[:8])
	})

	tx, err := db.Pool().Begin(ctx)
	if err != nil {
		t.Fatalf("begin RLS proof tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// FORCE makes the policies bite even for the owner, inside
	// this transaction only. The rollback removes it.
	for _, table := range []string{"outbox_events", "invitations"} {
		if _, err := tx.Exec(ctx, fmt.Sprintf(
			`ALTER TABLE %s FORCE ROW LEVEL SECURITY`, table)); err != nil {
			t.Fatalf("force RLS on %s: %v", table, err)
		}
	}
	if _, err := tx.Exec(ctx,
		`SELECT set_config('app.current_tenant_id', $1, true)`, tenantA); err != nil {
		t.Fatalf("set tenant setting: %v", err)
	}

	var visibleA, visibleB int
	err = tx.QueryRow(ctx,
		`SELECT count(*) FROM outbox_events WHERE event_id = $1`, eventA).Scan(&visibleA)
	if err != nil {
		t.Fatalf("count tenant-a outbox rows: %v", err)
	}
	err = tx.QueryRow(ctx,
		`SELECT count(*) FROM outbox_events WHERE event_id = $1`, eventB).Scan(&visibleB)
	if err != nil {
		t.Fatalf("count tenant-b outbox rows: %v", err)
	}
	if visibleA != 1 {
		t.Errorf("tenant-a outbox rows visible = %d, want 1", visibleA)
	}
	if visibleB != 0 {
		t.Errorf("tenant-b outbox rows visible = %d, want 0 under tenant-a context", visibleB)
	}

	err = tx.QueryRow(ctx,
		`SELECT count(*) FROM invitations WHERE tenant_id = $1`, tenantA).Scan(&visibleA)
	if err != nil {
		t.Fatalf("count tenant-a invitations: %v", err)
	}
	err = tx.QueryRow(ctx,
		`SELECT count(*) FROM invitations WHERE tenant_id = $1`, tenantB).Scan(&visibleB)
	if err != nil {
		t.Fatalf("count tenant-b invitations: %v", err)
	}
	if visibleA != 1 {
		t.Errorf("tenant-a invitations visible = %d, want 1", visibleA)
	}
	if visibleB != 0 {
		t.Errorf("tenant-b invitations visible = %d, want 0 under tenant-a context", visibleB)
	}

	// A cross-tenant insert must be rejected by the WITH CHECK clause.
	// The failed statement aborts the transaction, so it runs
	// inside a savepoint that is rolled back right after.
	if _, err := tx.Exec(ctx, `SAVEPOINT rls_probe`); err != nil {
		t.Fatalf("savepoint: %v", err)
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO outbox_events
			(event_id, event_type, tenant_id, payload)
		 VALUES ($1, 'test.rls', $2, '{}'::jsonb)`, "rls-proof-cross-"+suffix, tenantB)
	if err == nil {
		t.Error("cross-tenant outbox insert under tenant-a context: got nil error, want a row-level security violation")
	} else if !strings.Contains(err.Error(), "row-level security") {
		t.Errorf("cross-tenant insert error = %v, want a row-level security violation", err)
	}
	if _, err := tx.Exec(ctx, `ROLLBACK TO SAVEPOINT rls_probe`); err != nil {
		t.Fatalf("rollback to savepoint: %v", err)
	}
	if _, err := tx.Exec(ctx, `RELEASE SAVEPOINT rls_probe`); err != nil {
		t.Fatalf("release savepoint: %v", err)
	}

	// With no tenant set, no tenant row is visible at all.
	if _, err := tx.Exec(ctx,
		`SELECT set_config('app.current_tenant_id', '', true)`); err != nil {
		t.Fatalf("clear tenant setting: %v", err)
	}
	var visible int
	err = tx.QueryRow(ctx,
		`SELECT count(*) FROM outbox_events WHERE event_id IN ($1, $2)`, eventA, eventB).Scan(&visible)
	if err != nil {
		t.Fatalf("count outbox rows with no tenant set: %v", err)
	}
	if visible != 0 {
		t.Errorf("outbox rows visible with no tenant set = %d, want 0", visible)
	}
}
