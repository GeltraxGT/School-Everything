// Relay tests against a real PostgreSQL. Skipped, never faked,
// when TEST_DATABASE_URL is unset (see testDB in
// repository_test.go). Other packages share this test database and
// also append outbox rows, so these tests never assume an empty
// outbox: they track their own event IDs and assert on those rows.
package database

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
)

// fakeDispatcher records what it was asked to deliver and fails
// when fail is true. It is the relay test's stand-in for a real
// consumer.
type fakeDispatcher struct {
	mu        sync.Mutex
	delivered []string
	fail      bool
}

func (f *fakeDispatcher) Dispatch(_ context.Context, row OutboxRow) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delivered = append(f.delivered, row.EventID)
	if f.fail {
		return fmt.Errorf("fake dispatcher: delivery refused for %s", row.EventID)
	}
	return nil
}

func (f *fakeDispatcher) saw(eventID string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, id := range f.delivered {
		if id == eventID {
			return true
		}
	}
	return false
}

// seedOutboxRow appends one pending row for tenant with a unique
// event ID and returns it.
func seedOutboxRow(t *testing.T, ctx context.Context, db *DB, tenant, eventID string) {
	t.Helper()
	outbox := NewPostgresOutbox(db)
	if err := outbox.Append(ctx, events.Event{
		EventID:      eventID,
		EventType:    "test.relay",
		EventVersion: 1,
		TenantID:     tenant,
		OccurredAt:   time.Now().UTC(),
		Data:         map[string]string{"probe": eventID},
	}); err != nil {
		t.Fatalf("seed outbox row %s: %v", eventID, err)
	}
}

// outboxStatus reads one row's status and attempts by event_id.
func outboxStatus(t *testing.T, ctx context.Context, db *DB, eventID string) (status string, attempts int) {
	t.Helper()
	err := db.Pool().QueryRow(ctx,
		`SELECT status, attempts FROM outbox_events WHERE event_id = $1`, eventID).Scan(&status, &attempts)
	if err != nil {
		t.Fatalf("read outbox row %s: %v", eventID, err)
	}
	return status, attempts
}

func TestRelayBackoffMath(t *testing.T) {
	db := testDB(t)
	r, err := NewRelay(db, &fakeDispatcher{}, DefaultRelayConfig())
	if err != nil {
		t.Fatalf("NewRelay: %v", err)
	}
	if got := r.Backoff(1); got != 0 {
		t.Errorf("Backoff(1) = %v, want 0 (first attempt has no delay)", got)
	}
	if got := r.Backoff(2); got != time.Second {
		t.Errorf("Backoff(2) = %v, want 1s", got)
	}
	if got := r.Backoff(3); got != 2*time.Second {
		t.Errorf("Backoff(3) = %v, want 2s", got)
	}
	if got := r.Backoff(4); got != 4*time.Second {
		t.Errorf("Backoff(4) = %v, want 4s", got)
	}
	if got := r.Backoff(100); got != 5*time.Minute {
		t.Errorf("Backoff(100) = %v, want the 5m cap", got)
	}
}

func TestRelayDeliversPending(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	tenant := fmt.Sprintf("relay-deliver-%d", time.Now().UnixNano())
	ids := []string{tenant + "-a", tenant + "-b"}
	for _, id := range ids {
		seedOutboxRow(t, ctx, db, tenant, id)
	}
	d := &fakeDispatcher{}
	r, err := NewRelay(db, d, DefaultRelayConfig())
	if err != nil {
		t.Fatalf("NewRelay: %v", err)
	}
	// Other packages may have older pending rows, so loop until
	// both of ours are delivered (or the loop runs out).
	for i := 0; i < 10; i++ {
		if _, err := r.RunOnce(ctx); err != nil {
			t.Fatalf("RunOnce: %v", err)
		}
		if d.saw(ids[0]) && d.saw(ids[1]) {
			break
		}
	}
	for _, id := range ids {
		if !d.saw(id) {
			t.Errorf("dispatcher never saw %s", id)
		}
		if status, _ := outboxStatus(t, ctx, db, id); status != OutboxDone {
			t.Errorf("row %s status = %q, want done", id, status)
		}
	}
}

func TestRelayRetriesWithBackoffThenDeadLetters(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	tenant := fmt.Sprintf("relay-dead-%d", time.Now().UnixNano())
	id := tenant + "-only"
	seedOutboxRow(t, ctx, db, tenant, id)
	d := &fakeDispatcher{fail: true}
	cfg := DefaultRelayConfig()
	cfg.MaxAttempts = 3
	// Near-zero backoff, so the row is reclaimable at once. A zero
	// BackoffBase would mean "use the default" (NewRelay fills
	// zero fields), so 1ms is the smallest honest value.
	cfg.BackoffBase = time.Millisecond
	r, err := NewRelay(db, d, cfg)
	if err != nil {
		t.Fatalf("NewRelay: %v", err)
	}
	// Loop passes until the row is dead; each pass is one attempt.
	dead := false
	for i := 0; i < 30 && !dead; i++ {
		stats, err := r.RunOnce(ctx)
		if err != nil {
			t.Fatalf("RunOnce: %v", err)
		}
		_ = stats
		status, _ := outboxStatus(t, ctx, db, id)
		dead = status == OutboxDead
		if !dead {
			time.Sleep(50 * time.Millisecond)
		}
	}
	if !dead {
		status, attempts := outboxStatus(t, ctx, db, id)
		t.Fatalf("row %s never dead-lettered: status %q, attempts %d", id, status, attempts)
	}
	if _, attempts := outboxStatus(t, ctx, db, id); attempts != 3 {
		t.Errorf("dead row attempts = %d, want 3 (MaxAttempts)", attempts)
	}
	// A dead row is never claimed again.
	before := len(d.delivered)
	if _, err := r.RunOnce(ctx); err != nil {
		t.Fatalf("RunOnce after dead: %v", err)
	}
	if len(d.delivered) != before {
		t.Errorf("dead row was dispatched again")
	}
}

func TestRelaySchedulesRetryInFuture(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	tenant := fmt.Sprintf("relay-retry-%d", time.Now().UnixNano())
	id := tenant + "-only"
	seedOutboxRow(t, ctx, db, tenant, id)
	d := &fakeDispatcher{fail: true}
	cfg := DefaultRelayConfig()
	cfg.MaxAttempts = 5
	cfg.BackoffBase = time.Hour // next attempt far in the future
	r, err := NewRelay(db, d, cfg)
	if err != nil {
		t.Fatalf("NewRelay: %v", err)
	}
	if _, err := r.RunOnce(ctx); err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	// The row failed once, so it must still be pending with
	// attempts 1 and a future next_attempt_at.
	status, attempts := outboxStatus(t, ctx, db, id)
	if status != OutboxPending {
		t.Errorf("row status = %q, want pending after one failed attempt", status)
	}
	if attempts != 1 {
		t.Errorf("row attempts = %d, want 1", attempts)
	}
	var next *time.Time
	err = db.Pool().QueryRow(ctx,
		`SELECT next_attempt_at FROM outbox_events WHERE event_id = $1`, id).Scan(&next)
	if err != nil {
		t.Fatalf("read next_attempt_at: %v", err)
	}
	if next == nil || !next.After(time.Now().UTC()) {
		t.Errorf("next_attempt_at = %v, want a future time", next)
	}
	// A second pass must not reclaim it while it is in backoff.
	count := len(d.delivered)
	if _, err := r.RunOnce(ctx); err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	if len(d.delivered) != count {
		t.Errorf("row in backoff was dispatched again")
	}
}

func TestRelayRefusesNilDispatcher(t *testing.T) {
	db := testDB(t)
	if _, err := NewRelay(db, nil, DefaultRelayConfig()); err == nil {
		t.Error("NewRelay with nil dispatcher: got nil error, want an error")
	}
}

func TestRelayRefusesBadConfig(t *testing.T) {
	db := testDB(t)
	cfg := DefaultRelayConfig()
	cfg.BatchSize = 0
	cfg.MaxAttempts = 0
	// Zero fields take defaults, so this must succeed.
	if _, err := NewRelay(db, &fakeDispatcher{}, cfg); err != nil {
		t.Errorf("NewRelay with zero batch/attempts: %v, want defaults applied", err)
	}
	cfg = DefaultRelayConfig()
	cfg.BatchSize = -1
	if _, err := NewRelay(db, &fakeDispatcher{}, cfg); err == nil {
		t.Error("NewRelay with batch -1: got nil error, want an error")
	}
	cfg = DefaultRelayConfig()
	cfg.MaxAttempts = -1
	if _, err := NewRelay(db, &fakeDispatcher{}, cfg); err == nil {
		t.Error("NewRelay with max attempts -1: got nil error, want an error")
	}
}
