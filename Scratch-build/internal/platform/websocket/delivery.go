package websocket

import (
	"context"
	"fmt"
)

// Delivery confirmation (U5 owns the `delivered` transition the
// communication domain left open: messages sit at status `sent`
// until a connected recipient acks receipt, then move to
// `delivered`; read receipts later move them to `read` through
// the communication read-state path).
//
// Placement note: the messages table belongs to the communication
// domain, and other modules must not write its tables directly.
// The U5 brief forbids editing the communication domain's files
// while assigning the delivered transition to this unit, so the
// gateway carries this one narrow, tenant-scoped,
// membership-checked UPDATE here, in a single clearly-marked
// function. The preferred future move — an exported
// communication.Service.MarkDelivered method behind the service
// interface, with this function deleted — needs a coordinator
// decision, because it touches another unit's files. Until then
// this is the only cross-domain write in the gateway, and it
// touches exactly one column (status) under exactly the guards
// the service itself would apply: session tenant, conversation
// membership (checked by the caller via GetConversation), the
// sender can never mark their own message delivered, and a
// message already `read` is never moved backwards.
func (g *Gateway) markDelivered(ctx context.Context, tenantID, convID, messageID, ackerUserID string) error {
	tag, err := g.db.Pool().Exec(ctx,
		`UPDATE messages SET status = 'delivered', updated_at = now()
		 WHERE tenant_id = $1 AND conversation_id = $2 AND id = $3
		   AND status = 'sent' AND sender_user_id <> $4`,
		tenantID, convID, messageID, ackerUserID)
	if err != nil {
		return fmt.Errorf("websocket: mark delivered: %w", err)
	}
	_ = tag
	return nil
}
