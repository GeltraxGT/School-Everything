// Package communication is the communication domain module. It
// owns conversations (direct, group, class, department, hostel,
// teacher-parent, announcement), memberships, messages (persisted
// in PostgreSQL before any live delivery, ADR-006), reactions,
// read states, mute and archive views, moderation reports and
// restrictions, blocks, and attachment metadata. Other modules
// must not read its tables directly; they use its published
// interface (DOMAIN_MAP section 3.11).
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011). Membership gates every read and
// write: non-members get 404, never 403.
//
// Wiring: this module never opens a database connection. The server
// opens the single shared pool (internal/platform/database) and
// injects it with ModuleWithDB; ModuleWithService injects an
// explicit service for tests. Module() registers with no database,
// so every endpoint reports 503 communication.database_unavailable
// instead of placeholder success (ADR-013).
package communication

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the communication domain with no database. Use
// it only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the communication domain over the shared
// pool db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, identity.NewService(db)))
}

// ModuleWithService registers the communication domain over an
// explicit service. Tests use this to inject a test database.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "communication",
		Prefix: "/api/v1/communication",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/communication/conversations", func(w http.ResponseWriter, r *http.Request) {
				h.listConversations(w, r)
			})
			mux.HandleFunc("POST /api/v1/communication/conversations", func(w http.ResponseWriter, r *http.Request) {
				h.createConversation(w, r)
			})
			mux.HandleFunc("GET /api/v1/communication/conversations/{conversationId}", func(w http.ResponseWriter, r *http.Request) {
				h.getConversation(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/communication/conversations/{conversationId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateConversation(w, r)
			})
			mux.HandleFunc("GET /api/v1/communication/conversations/{conversationId}/members", func(w http.ResponseWriter, r *http.Request) {
				h.listMembers(w, r)
			})
			mux.HandleFunc("POST /api/v1/communication/conversations/{conversationId}/members", func(w http.ResponseWriter, r *http.Request) {
				h.addMember(w, r)
			})
			mux.HandleFunc("DELETE /api/v1/communication/conversations/{conversationId}/members/{userId}", func(w http.ResponseWriter, r *http.Request) {
				h.removeMember(w, r)
			})
			mux.HandleFunc("POST /api/v1/communication/conversations/{conversationId}/members/{userId}/restrict", func(w http.ResponseWriter, r *http.Request) {
				h.restrictMember(w, r)
			})
			mux.HandleFunc("DELETE /api/v1/communication/conversations/{conversationId}/members/{userId}/restrict", func(w http.ResponseWriter, r *http.Request) {
				h.liftRestriction(w, r)
			})
			mux.HandleFunc("GET /api/v1/communication/conversations/{conversationId}/messages", func(w http.ResponseWriter, r *http.Request) {
				h.listMessages(w, r)
			})
			mux.HandleFunc("POST /api/v1/communication/conversations/{conversationId}/messages", func(w http.ResponseWriter, r *http.Request) {
				h.sendMessage(w, r)
			})
			mux.HandleFunc("GET /api/v1/communication/conversations/{conversationId}/messages/{messageId}", func(w http.ResponseWriter, r *http.Request) {
				h.getMessage(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/communication/conversations/{conversationId}/messages/{messageId}", func(w http.ResponseWriter, r *http.Request) {
				h.editMessage(w, r)
			})
			mux.HandleFunc("DELETE /api/v1/communication/conversations/{conversationId}/messages/{messageId}", func(w http.ResponseWriter, r *http.Request) {
				h.deleteMessage(w, r)
			})
			mux.HandleFunc("GET /api/v1/communication/conversations/{conversationId}/messages/{messageId}/replies", func(w http.ResponseWriter, r *http.Request) {
				h.listReplies(w, r)
			})
			mux.HandleFunc("POST /api/v1/communication/conversations/{conversationId}/messages/{messageId}/reactions", func(w http.ResponseWriter, r *http.Request) {
				h.addReaction(w, r)
			})
			mux.HandleFunc("DELETE /api/v1/communication/conversations/{conversationId}/messages/{messageId}/reactions", func(w http.ResponseWriter, r *http.Request) {
				h.removeReaction(w, r)
			})
			mux.HandleFunc("POST /api/v1/communication/conversations/{conversationId}/messages/{messageId}/pin", func(w http.ResponseWriter, r *http.Request) {
				h.pinMessage(w, r)
			})
			mux.HandleFunc("POST /api/v1/communication/conversations/{conversationId}/messages/{messageId}/unpin", func(w http.ResponseWriter, r *http.Request) {
				h.unpinMessage(w, r)
			})
			mux.HandleFunc("POST /api/v1/communication/conversations/{conversationId}/messages/{messageId}/report", func(w http.ResponseWriter, r *http.Request) {
				h.reportMessage(w, r)
			})
			mux.HandleFunc("GET /api/v1/communication/conversations/{conversationId}/messages/{messageId}/attachments", func(w http.ResponseWriter, r *http.Request) {
				h.listAttachments(w, r)
			})
			mux.HandleFunc("POST /api/v1/communication/conversations/{conversationId}/messages/{messageId}/attachments", func(w http.ResponseWriter, r *http.Request) {
				h.createAttachment(w, r)
			})
			mux.HandleFunc("POST /api/v1/communication/conversations/{conversationId}/read", func(w http.ResponseWriter, r *http.Request) {
				h.markRead(w, r)
			})
			mux.HandleFunc("GET /api/v1/communication/search", func(w http.ResponseWriter, r *http.Request) {
				h.searchMessages(w, r)
			})
			mux.HandleFunc("GET /api/v1/communication/unread", func(w http.ResponseWriter, r *http.Request) {
				h.unreadCounts(w, r)
			})
			mux.HandleFunc("GET /api/v1/communication/attachments/{attachmentId}", func(w http.ResponseWriter, r *http.Request) {
				h.getAttachment(w, r)
			})
			mux.HandleFunc("GET /api/v1/communication/blocks", func(w http.ResponseWriter, r *http.Request) {
				h.listBlocks(w, r)
			})
			mux.HandleFunc("POST /api/v1/communication/blocks", func(w http.ResponseWriter, r *http.Request) {
				h.blockUser(w, r)
			})
			mux.HandleFunc("DELETE /api/v1/communication/blocks/{blockedUserId}", func(w http.ResponseWriter, r *http.Request) {
				h.unblockUser(w, r)
			})
		},
	}
}
