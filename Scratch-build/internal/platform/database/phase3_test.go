// Phase 3 schema tests against a real PostgreSQL. Skipped,
// never faked, when TEST_DATABASE_URL is unset (see testDB in
// repository_test.go). These tests prove the tables, constraints,
// and indexes the communication and notifications domains build
// on, and that the tenant-session helper sets the RLS setting
// inside its transaction and nowhere else.
package database

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

var phase3Tables = []string{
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

// TestPhase3TablesExist proves all fourteen Phase 3 tables exist
// and every one of them carries a tenant_id column.
func TestPhase3TablesExist(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	for _, table := range phase3Tables {
		var exists bool
		err := db.Pool().QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM information_schema.tables
			 WHERE table_schema = 'public' AND table_name = $1)`, table).Scan(&exists)
		if err != nil {
			t.Fatalf("check table %s: %v", table, err)
		}
		if !exists {
			t.Errorf("Phase 3 table %s does not exist", table)
		}
		var hasTenant bool
		err = db.Pool().QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM information_schema.columns
			 WHERE table_schema = 'public' AND table_name = $1
			 AND column_name = 'tenant_id')`, table).Scan(&hasTenant)
		if err != nil {
			t.Fatalf("check tenant_id on %s: %v", table, err)
		}
		if !hasTenant {
			t.Errorf("Phase 3 table %s has no tenant_id column", table)
		}
	}
}

// TestPhase3QueryIndexesExist proves the indexes the acceptance
// query patterns need are present: membership lookup, message
// list, unread counts, device lookup by user, inbox by user.
func TestPhase3QueryIndexesExist(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	for _, index := range []string{
		"idx_conversation_members_tenant_user",
		"idx_messages_tenant_conversation_created",
		"idx_message_reads_tenant_user",
		"idx_devices_tenant_user",
		"idx_notifications_tenant_user_created",
		"idx_notifications_unread",
		"idx_notifications_dedup",
		"idx_push_deliveries_retry",
	} {
		var exists bool
		err := db.Pool().QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM pg_indexes
			 WHERE schemaname = 'public' AND indexname = $1)`, index).Scan(&exists)
		if err != nil {
			t.Fatalf("check index %s: %v", index, err)
		}
		if !exists {
			t.Errorf("Phase 3 index %s does not exist", index)
		}
	}
}

func seedPhase3User(t *testing.T, ctx context.Context, db *DB, suffix string) string {
	t.Helper()
	var id string
	err := db.Pool().QueryRow(ctx,
		`INSERT INTO users (email, password_hash, display_name)
		 VALUES ($1, 'phase3-test-hash', 'Phase3 Test')
		 RETURNING id::text`,
		"phase3-"+suffix+"@example.test").Scan(&id)
	if err != nil {
		t.Fatalf("seed Phase 3 user: %v", err)
	}
	return id
}

func seedPhase3Conversation(t *testing.T, ctx context.Context, db *DB, tenant, userID string) string {
	t.Helper()
	var id string
	err := db.Pool().QueryRow(ctx,
		`INSERT INTO conversations (tenant_id, type, created_by_user_id)
		 VALUES ($1::uuid, 'group', $2::uuid) RETURNING id::text`,
		tenant, userID).Scan(&id)
	if err != nil {
		t.Fatalf("seed Phase 3 conversation: %v", err)
	}
	return id
}

// TestMessageIdempotencyKeyUnique proves a retried send stores
// one row: the same (tenant, conversation, sender, key) cannot
// insert twice, while a new key or a different sender can.
func TestMessageIdempotencyKeyUnique(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenant := "33333333-3333-3333-3333-333333333333"
	sender := seedPhase3User(t, ctx, db, "sender-"+suffix)
	other := seedPhase3User(t, ctx, db, "other-"+suffix)
	conv := seedPhase3Conversation(t, ctx, db, tenant, sender)
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM conversations WHERE id = $1::uuid`, conv)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM users WHERE id IN ($1::uuid, $2::uuid)`, sender, other)
	})

	insert := func(senderID, key string) error {
		_, err := db.Pool().Exec(ctx,
			`INSERT INTO messages
				(tenant_id, conversation_id, sender_user_id, body, idempotency_key)
			 VALUES ($1::uuid, $2::uuid, $3::uuid, 'hello', $4)`,
			tenant, conv, senderID, key)
		return err
	}
	if err := insert(sender, "key-1"); err != nil {
		t.Fatalf("first send: %v", err)
	}
	if err := insert(sender, "key-1"); err == nil {
		t.Error("retried send with the same idempotency key: got nil error, want a unique violation")
	} else if !strings.Contains(err.Error(), "duplicate key") {
		t.Errorf("retried send error = %v, want a duplicate key violation", err)
	}
	if err := insert(sender, "key-2"); err != nil {
		t.Errorf("send with a new key: %v, want nil", err)
	}
	if err := insert(other, "key-1"); err != nil {
		t.Errorf("same key from a different sender: %v, want nil", err)
	}
}

// TestNotificationDedupKeyUnique proves a retried notification
// stores one row per (tenant, user, category, dedup key), while
// rows with no dedup key never collide with each other.
func TestNotificationDedupKeyUnique(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenant := "44444444-4444-4444-4444-444444444444"
	userID := seedPhase3User(t, ctx, db, "notify-"+suffix)
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM notifications WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM users WHERE id = $1::uuid`, userID)
	})

	insert := func(dedup *string) error {
		_, err := db.Pool().Exec(ctx,
			`INSERT INTO notifications
				(tenant_id, user_id, category, title, body, dedup_key)
			 VALUES ($1::uuid, $2::uuid, 'message', 'Hi', 'Body', $3)`,
			tenant, userID, dedup)
		return err
	}
	key := "dedup-1"
	if err := insert(&key); err != nil {
		t.Fatalf("first notification: %v", err)
	}
	if err := insert(&key); err == nil {
		t.Error("retried notification with the same dedup key: got nil error, want a unique violation")
	} else if !strings.Contains(err.Error(), "duplicate key") {
		t.Errorf("retried notification error = %v, want a duplicate key violation", err)
	}
	if err := insert(nil); err != nil {
		t.Errorf("notification with no dedup key: %v, want nil", err)
	}
	if err := insert(nil); err != nil {
		t.Errorf("second notification with no dedup key: %v, want nil", err)
	}
}

// TestDevicesStoreHashNotRawToken proves the devices table has a
// token_hash column and no column that could hold a raw token.
func TestDevicesStoreHashNotRawToken(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	var hasHash bool
	err := db.Pool().QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM information_schema.columns
		 WHERE table_schema = 'public' AND table_name = 'devices'
		 AND column_name = 'token_hash')`).Scan(&hasHash)
	if err != nil {
		t.Fatalf("check token_hash column: %v", err)
	}
	if !hasHash {
		t.Error("devices has no token_hash column")
	}
	for _, col := range []string{"device_token", "token", "push_token", "raw_token"} {
		var exists bool
		err := db.Pool().QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM information_schema.columns
			 WHERE table_schema = 'public' AND table_name = 'devices'
			 AND column_name = $1)`, col).Scan(&exists)
		if err != nil {
			t.Fatalf("check column %s: %v", col, err)
		}
		if exists {
			t.Errorf("devices has a %s column; only token_hash may hold token material", col)
		}
	}
}

// TestSetTenantContextRefusesEmptyTenant proves the setting
// helper refuses an empty tenant before touching the database.
func TestSetTenantContextRefusesEmptyTenant(t *testing.T) {
	if err := SetTenantContext(context.Background(), nil, ""); err == nil {
		t.Error("SetTenantContext with empty tenant: got nil error, want ErrEmptyTenant")
	} else if !strings.Contains(err.Error(), "tenant_id is empty") {
		t.Errorf("SetTenantContext error = %v, want it to mention the empty tenant", err)
	}
	if err := SetTenantContext(context.Background(), nil, "   "); err == nil {
		t.Error("SetTenantContext with blank tenant: got nil error, want ErrEmptyTenant")
	}
}

// TestTenantTxWithSettingRefusesEmptyTenant proves the helper
// refuses an empty tenant without a database.
func TestTenantTxWithSettingRefusesEmptyTenant(t *testing.T) {
	db := &DB{}
	err := db.TenantTxWithSetting(context.Background(), "", func(tx pgx.Tx) error { return nil })
	if err == nil {
		t.Fatal("TenantTxWithSetting with empty tenant: got nil error, want ErrEmptyTenant")
	}
	if !strings.Contains(err.Error(), "tenant_id is empty") {
		t.Errorf("TenantTxWithSetting error = %v, want it to mention the empty tenant", err)
	}
}

// TestTenantTxWithSettingSetsRLSContext proves the helper sets
// app.current_tenant_id inside its transaction and that the
// setting does not leak past the transaction: a fresh query on
// the pool afterwards sees an empty setting.
func TestTenantTxWithSettingSetsRLSContext(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	tenant := "55555555-5555-5555-5555-555555555555"
	var seen string
	err := db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`SELECT current_setting('app.current_tenant_id', true)`).Scan(&seen)
	})
	if err != nil {
		t.Fatalf("TenantTxWithSetting: %v", err)
	}
	if seen != tenant {
		t.Errorf("setting inside tenant tx = %q, want %q", seen, tenant)
	}
	var after string
	err = db.Pool().QueryRow(ctx,
		`SELECT current_setting('app.current_tenant_id', true)`).Scan(&after)
	if err != nil {
		t.Fatalf("read setting after tx: %v", err)
	}
	if after != "" {
		t.Errorf("setting after tenant tx = %q, want empty (SET LOCAL must not leak)", after)
	}
}

// TestRLSPhase3TablesEnforceTenantScope forces RLS on one
// communication and one notifications table inside a transaction
// (rolled back, so the database is unchanged) and proves the
// tenant policies hide the other tenant's rows while the current
// tenant's rows stay visible.
func TestRLSPhase3TablesEnforceTenantScope(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenantA := "66666666-6666-6666-6666-666666666666"
	tenantB := "77777777-7777-7777-7777-777777777777"
	userA := seedPhase3User(t, ctx, db, "rls-a-"+suffix)
	userB := seedPhase3User(t, ctx, db, "rls-b-"+suffix)
	convA := seedPhase3Conversation(t, ctx, db, tenantA, userA)
	convB := seedPhase3Conversation(t, ctx, db, tenantB, userB)
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM conversations WHERE id IN ($1::uuid, $2::uuid)`, convA, convB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM notifications WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM users WHERE id IN ($1::uuid, $2::uuid)`, userA, userB)
	})
	for _, tc := range []struct{ tenant, user, conv string }{
		{tenantA, userA, convA},
		{tenantB, userB, convB},
	} {
		if _, err := db.Pool().Exec(ctx,
			`INSERT INTO notifications (tenant_id, user_id, category, title, body)
			 VALUES ($1::uuid, $2::uuid, 'message', 'Hi', 'Body')`,
			tc.tenant, tc.user); err != nil {
			t.Fatalf("seed notification for %s: %v", tc.tenant, err)
		}
	}

	tx, err := db.Pool().Begin(ctx)
	if err != nil {
		t.Fatalf("begin RLS proof tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, table := range []string{"conversations", "notifications"} {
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
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM conversations WHERE id = $1::uuid`, convA).Scan(&visibleA); err != nil {
		t.Fatalf("count tenant-a conversations: %v", err)
	}
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM conversations WHERE id = $1::uuid`, convB).Scan(&visibleB); err != nil {
		t.Fatalf("count tenant-b conversations: %v", err)
	}
	if visibleA != 1 {
		t.Errorf("tenant-a conversations visible = %d, want 1", visibleA)
	}
	if visibleB != 0 {
		t.Errorf("tenant-b conversations visible = %d, want 0 under tenant-a context", visibleB)
	}
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM notifications WHERE tenant_id = $1::uuid`, tenantA).Scan(&visibleA); err != nil {
		t.Fatalf("count tenant-a notifications: %v", err)
	}
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM notifications WHERE tenant_id = $1::uuid`, tenantB).Scan(&visibleB); err != nil {
		t.Fatalf("count tenant-b notifications: %v", err)
	}
	if visibleA != 1 {
		t.Errorf("tenant-a notifications visible = %d, want 1", visibleA)
	}
	if visibleB != 0 {
		t.Errorf("tenant-b notifications visible = %d, want 0 under tenant-a context", visibleB)
	}
}
