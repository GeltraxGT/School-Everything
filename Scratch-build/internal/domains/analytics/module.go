// Package analytics is the analytics domain module. It owns
// dashboard summaries, saved report definitions and their runs,
// scheduled reports, CSV exports, and the infrastructure metrics
// snapshot. It owns only the four analytics tables from migration
// 0018; dashboard summaries are derived read models computed from
// the domain tables at read time, and analytics never writes to
// another domain's tables.
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011). Cross-tenant ids are 404, never 403.
// Every report run and export completion that has a defined event
// schema persists its outbox event in the same transaction as
// the completion (ADR-006); report runs and exports execute
// synchronously in this phase because no background worker exists
// yet, and the queued state is still created first so polling
// observes the same lifecycle.
//
// Wiring: this module never opens a database connection. The server
// opens the single shared pool (internal/platform/database) and
// injects it with ModuleWithDB; ModuleWithService injects an
// explicit service for tests. Module() registers with no database,
// so every endpoint reports 503 analytics.database_unavailable
// instead of placeholder success (ADR-013).
package analytics

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the analytics domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the analytics domain over the shared pool
// db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, identity.NewService(db)))
}

// ModuleWithService registers the analytics domain over an explicit
// service. Tests use this to inject a test database.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "analytics",
		Prefix: "/api/v1/analytics",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/analytics/dashboard/enrollment", func(w http.ResponseWriter, r *http.Request) {
				h.dashboard(w, r, "enrollment")
			})
			mux.HandleFunc("GET /api/v1/analytics/dashboard/attendance", func(w http.ResponseWriter, r *http.Request) {
				h.dashboard(w, r, "attendance")
			})
			mux.HandleFunc("GET /api/v1/analytics/dashboard/academic", func(w http.ResponseWriter, r *http.Request) {
				h.dashboard(w, r, "academic")
			})
			mux.HandleFunc("GET /api/v1/analytics/dashboard/finance", func(w http.ResponseWriter, r *http.Request) {
				h.dashboard(w, r, "finance")
			})
			mux.HandleFunc("GET /api/v1/analytics/dashboard/hostel", func(w http.ResponseWriter, r *http.Request) {
				h.dashboard(w, r, "hostel")
			})
			mux.HandleFunc("GET /api/v1/analytics/reports", func(w http.ResponseWriter, r *http.Request) {
				h.listReports(w, r)
			})
			mux.HandleFunc("POST /api/v1/analytics/reports", func(w http.ResponseWriter, r *http.Request) {
				h.createReport(w, r)
			})
			mux.HandleFunc("GET /api/v1/analytics/reports/{reportId}", func(w http.ResponseWriter, r *http.Request) {
				h.getReport(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/analytics/reports/{reportId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateReport(w, r)
			})
			mux.HandleFunc("POST /api/v1/analytics/reports/{reportId}/run", func(w http.ResponseWriter, r *http.Request) {
				h.runReport(w, r)
			})
			mux.HandleFunc("GET /api/v1/analytics/reports/{reportId}/runs", func(w http.ResponseWriter, r *http.Request) {
				h.listReportRuns(w, r)
			})
			mux.HandleFunc("GET /api/v1/analytics/report-runs/{reportRunId}", func(w http.ResponseWriter, r *http.Request) {
				h.getReportRun(w, r)
			})
			mux.HandleFunc("GET /api/v1/analytics/scheduled-reports", func(w http.ResponseWriter, r *http.Request) {
				h.listScheduledReports(w, r)
			})
			mux.HandleFunc("POST /api/v1/analytics/scheduled-reports", func(w http.ResponseWriter, r *http.Request) {
				h.createScheduledReport(w, r)
			})
			mux.HandleFunc("GET /api/v1/analytics/scheduled-reports/{scheduledReportId}", func(w http.ResponseWriter, r *http.Request) {
				h.getScheduledReport(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/analytics/scheduled-reports/{scheduledReportId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateScheduledReport(w, r)
			})
			mux.HandleFunc("DELETE /api/v1/analytics/scheduled-reports/{scheduledReportId}", func(w http.ResponseWriter, r *http.Request) {
				h.deleteScheduledReport(w, r)
			})
			mux.HandleFunc("GET /api/v1/analytics/exports", func(w http.ResponseWriter, r *http.Request) {
				h.listExports(w, r)
			})
			mux.HandleFunc("POST /api/v1/analytics/exports", func(w http.ResponseWriter, r *http.Request) {
				h.createExport(w, r)
			})
			mux.HandleFunc("GET /api/v1/analytics/exports/{exportId}", func(w http.ResponseWriter, r *http.Request) {
				h.getExport(w, r)
			})
			mux.HandleFunc("GET /api/v1/analytics/exports/{exportId}/download", func(w http.ResponseWriter, r *http.Request) {
				h.downloadExport(w, r)
			})
			mux.HandleFunc("GET /api/v1/analytics/metrics", func(w http.ResponseWriter, r *http.Request) {
				h.getMetrics(w, r)
			})
		},
	}
}
