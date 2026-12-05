// Package events defines the domain-event envelope and the
// transactional outbox contract. Events are written in the same
// transaction as the business change, then relayed by a bounded
// worker. The PostgreSQL implementation lives with the data-platform
// agent; this package holds only the contract and an in-memory fake
// for tests.
package events

import "time"

// Event is the versioned envelope every domain event uses.
type Event struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	EventVersion  int       `json:"event_version"`
	TenantID      string    `json:"tenant_id"`
	OccurredAt    time.Time `json:"occurred_at"`
	CorrelationID string    `json:"correlation_id"`
	Data          any       `json:"data"`
}

// Outbox is the contract a domain module uses to publish events
// durably. Implementations must write the record atomically with
// the business change.
type Outbox interface {
	// Append records an event for later relay. It must be called
	// inside the same transaction as the change it describes.
	Append(e Event) error
	// Pending returns the number of unrelayed events (observability).
	Pending() int
}

// MemoryOutbox is an in-memory Outbox for tests and local runs only.
type MemoryOutbox struct {
	events []Event
}

func (m *MemoryOutbox) Append(e Event) error {
	m.events = append(m.events, e)
	return nil
}

func (m *MemoryOutbox) Pending() int { return len(m.events) }
