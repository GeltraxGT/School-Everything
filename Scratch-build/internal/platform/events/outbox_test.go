package events

import (
	"testing"
	"time"
)

func TestMemoryOutboxAppendAndPending(t *testing.T) {
	var outbox Outbox = &MemoryOutbox{}
	if outbox.Pending() != 0 {
		t.Fatalf("pending = %d, want 0", outbox.Pending())
	}
	err := outbox.Append(Event{
		EventID: "evt-1", EventType: "identity.tenant.created", EventVersion: 1,
		TenantID: "tenant-a", OccurredAt: time.Now(), CorrelationID: "corr-1",
		Data: map[string]any{"tenant_id": "tenant-a"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if outbox.Pending() != 1 {
		t.Fatalf("pending = %d, want 1", outbox.Pending())
	}
}
