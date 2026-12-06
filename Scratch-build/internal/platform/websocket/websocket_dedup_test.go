// Regression test for Phase 3 Finding 2: the WebSocket gateway
// delivered a message twice with the identical event_id when a
// client subscribed with after_message_id within one relay poll
// interval of the message's creation (explicit replay plus the
// relay's live broadcast). The gateway must dedup at the source:
// one event_id reaches a connection at most once.
package websocket

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

// TestWSReplayLiveDedup subscribes with after_message_id
// immediately after each new message is created, 20 attempts
// with a fresh message each time, and asserts each message is
// delivered exactly once (same event_id counted once). The
// relay polls every 50 ms in tests, so the subscribe lands
// inside the poll window on nearly every attempt; on unpatched
// code most attempts see the message twice.
func TestWSReplayLiveDedup(t *testing.T) {
	env := newWSTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	group := env.mustGroup(t, teacher, "parent-a@example.test", "parent2-a@example.test")

	a := env.dial(t, teacher, "")
	a.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	// Anchor message: wait for its live delivery so the relay
	// cursor has passed it before the attempts start.
	anchor := env.mustMessage(t, teacher, group.ID, "anchor", "dedup-anchor")
	a.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "communication.message.created" && eventMessageID(ev) == anchor.ID
	})

	// B dials before the loop so each subscribe is one frame
	// send, not a handshake, after the message is created.
	b := env.dial(t, parent, "")
	lastMsgID := anchor.ID
	dups := 0
	for i := 0; i < 20; i++ {
		m := env.mustMessage(t, teacher, group.ID, "attempt", fmt.Sprintf("dedup-attempt-%d", i))
		b.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID, AfterMessageID: lastMsgID})
		lastMsgID = m.ID
		// Several relay poll ticks: the live copy, if any,
		// arrives within one tick of the subscribe.
		deadline := time.Now().Add(400 * time.Millisecond)
		seen := map[string]int{}
		for time.Now().Before(deadline) {
			select {
			case raw := <-b.recv:
				var ev WebSocketEvent
				if err := json.Unmarshal(raw, &ev); err != nil {
					continue
				}
				if ev.Type == "communication.message.created" && eventMessageID(ev) == m.ID {
					seen[ev.EventID]++
				}
			case <-time.After(50 * time.Millisecond):
			}
		}
		for eventID, n := range seen {
			if n != 1 {
				t.Errorf("attempt %d: message %s event %s delivered %d times, want 1", i, m.ID, eventID, n)
				dups++
			}
		}
		if len(seen) == 0 {
			t.Errorf("attempt %d: message %s never delivered", i, m.ID)
		}
	}
	if dups > 0 {
		t.Fatalf("duplicate deliveries in %d of 20 attempts", dups)
	}
}
