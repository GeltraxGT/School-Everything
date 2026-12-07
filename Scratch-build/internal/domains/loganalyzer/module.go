// Package loganalyzer is the audit and log-analyzer domain
// module. It owns the read surface over the append-only audit
// events and application log entries (migration 0019), the
// derived error groups, saved searches, correlation traces, and
// safe CSV exports. Other modules must not read its tables
// directly; they record audit events through
// Service.RecordAuditEvent.
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011). Cross-tenant ids are 404, never 403.
// Logs are written by the platform, never by clients: there is
// no public log-ingestion write endpoint.
//
// Wiring: this module never opens a database connection. The server
// opens the single shared pool (internal/platform/database) and
// injects it with ModuleWithDB; ModuleWithService injects an
// explicit service for tests. Module() registers with no database,
// so every endpoint reports 503 audit.database_unavailable
// instead of placeholder success (ADR-013).
//
// Coordinator wiring (one line):
//
//	reg.Register(loganalyzer.ModuleWithService(loganalyzer.NewService(db, identitySvc)))
package loganalyzer

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the audit domain with no database. Use it only
// when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the audit domain over the shared pool
// db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, identity.NewService(db)))
}

// ModuleWithService registers the audit domain over an explicit
// service. Tests use this to inject a test database.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "audit",
		Prefix: "/api/v1/audit",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/audit/events", func(w http.ResponseWriter, r *http.Request) {
				h.listAuditEvents(w, r)
			})
			mux.HandleFunc("GET /api/v1/audit/events/{auditEventId}", func(w http.ResponseWriter, r *http.Request) {
				h.getAuditEvent(w, r)
			})
			mux.HandleFunc("GET /api/v1/audit/logs", func(w http.ResponseWriter, r *http.Request) {
				h.searchLogs(w, r)
			})
			mux.HandleFunc("GET /api/v1/audit/logs/{logId}", func(w http.ResponseWriter, r *http.Request) {
				h.getLogEntry(w, r)
			})
			mux.HandleFunc("GET /api/v1/audit/correlation/{correlationId}", func(w http.ResponseWriter, r *http.Request) {
				h.getCorrelationTrace(w, r)
			})
			mux.HandleFunc("GET /api/v1/audit/error-groups", func(w http.ResponseWriter, r *http.Request) {
				h.listErrorGroups(w, r)
			})
			mux.HandleFunc("GET /api/v1/audit/error-groups/{errorGroupId}", func(w http.ResponseWriter, r *http.Request) {
				h.getErrorGroup(w, r)
			})
			mux.HandleFunc("GET /api/v1/audit/saved-searches", func(w http.ResponseWriter, r *http.Request) {
				h.listSavedSearches(w, r)
			})
			mux.HandleFunc("POST /api/v1/audit/saved-searches", func(w http.ResponseWriter, r *http.Request) {
				h.createSavedSearch(w, r)
			})
			mux.HandleFunc("GET /api/v1/audit/saved-searches/{savedSearchId}", func(w http.ResponseWriter, r *http.Request) {
				h.getSavedSearch(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/audit/saved-searches/{savedSearchId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateSavedSearch(w, r)
			})
			mux.HandleFunc("DELETE /api/v1/audit/saved-searches/{savedSearchId}", func(w http.ResponseWriter, r *http.Request) {
				h.deleteSavedSearch(w, r)
			})
			mux.HandleFunc("POST /api/v1/audit/exports", func(w http.ResponseWriter, r *http.Request) {
				h.createExport(w, r)
			})
			mux.HandleFunc("GET /api/v1/audit/exports/{exportId}", func(w http.ResponseWriter, r *http.Request) {
				h.getExport(w, r)
			})
			mux.HandleFunc("GET /api/v1/audit/exports/{exportId}/download", func(w http.ResponseWriter, r *http.Request) {
				h.downloadExport(w, r)
			})
		},
	}
}
