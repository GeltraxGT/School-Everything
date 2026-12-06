// Package notifications is the notifications domain module. It
// owns the in-app inbox, per-user preferences (channels, quiet
// hours, per-category opt-outs), versioned notification templates
// with localization, device registrations per user/installation/
// platform, push delivery attempts with bounded retries, and the
// dead-letter surface for exhausted deliveries. Other modules
// must not read its tables directly; they send notifications
// through Service.CreateNotification, never by direct SQL.
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011). Device tokens are write-only: only a
// SHA-256 hash is stored, never the plaintext token, and no
// endpoint returns one. Delivery is never guaranteed; the inbox
// is the source of truth and clients reconcile with the backend.
//
// Wiring: this module never opens a database connection. The
// server opens the single shared pool (internal/platform/database)
// and injects it with ModuleWithDB; ModuleWithService injects an
// explicit service for tests. Module() registers with no database,
// so every endpoint reports 503 notifications.database_unavailable
// instead of placeholder success (ADR-013).
package notifications

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the notifications domain with no database.
// Use it only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the notifications domain over the shared
// pool db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool. This follows
// the assessment module's ModuleWithDB shape exactly
// (db *database.DB).
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, identity.NewService(db)))
}

// ModuleWithService registers the notifications domain over an
// explicit service. Tests use this to inject a test database and
// a fake push adapter.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "notifications",
		Prefix: "/api/v1/notifications",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/notifications/inbox", func(w http.ResponseWriter, r *http.Request) {
				h.listInbox(w, r)
			})
			mux.HandleFunc("POST /api/v1/notifications/inbox/mark-all-read", func(w http.ResponseWriter, r *http.Request) {
				h.markAllRead(w, r)
			})
			mux.HandleFunc("GET /api/v1/notifications/inbox/{notificationId}", func(w http.ResponseWriter, r *http.Request) {
				h.getNotification(w, r)
			})
			mux.HandleFunc("POST /api/v1/notifications/inbox/{notificationId}/read", func(w http.ResponseWriter, r *http.Request) {
				h.markRead(w, r)
			})
			mux.HandleFunc("GET /api/v1/notifications/preferences", func(w http.ResponseWriter, r *http.Request) {
				h.getPreferences(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/notifications/preferences", func(w http.ResponseWriter, r *http.Request) {
				h.updatePreferences(w, r)
			})
			mux.HandleFunc("GET /api/v1/notifications/templates", func(w http.ResponseWriter, r *http.Request) {
				h.listTemplates(w, r)
			})
			mux.HandleFunc("GET /api/v1/notifications/templates/{templateId}", func(w http.ResponseWriter, r *http.Request) {
				h.getTemplate(w, r)
			})
			mux.HandleFunc("GET /api/v1/notifications/devices", func(w http.ResponseWriter, r *http.Request) {
				h.listDevices(w, r)
			})
			mux.HandleFunc("POST /api/v1/notifications/devices", func(w http.ResponseWriter, r *http.Request) {
				h.registerDevice(w, r)
			})
			mux.HandleFunc("POST /api/v1/notifications/devices/{deviceId}/revoke", func(w http.ResponseWriter, r *http.Request) {
				h.revokeDevice(w, r)
			})
		},
	}
}
