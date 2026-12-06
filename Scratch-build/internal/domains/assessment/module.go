// Package assessment is the assessment domain module. It owns
// grading schemes, assessments (teacher-created tests and formal
// exams on one marks model, ADR-012), marks entries, moderation
// records, approvals, publication state, correction history,
// grade calculations, transcripts, and report cards. Other
// modules must not read its tables directly; they use its
// published interface (DOMAIN_MAP section 3.9).
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011). Publication freezes marks: once an
// assessment is approved or published, marks change only through
// the correction path, which keeps history.
//
// Wiring: this module never opens a database connection. The server
// opens the single shared pool (internal/platform/database) and
// injects it with ModuleWithDB; ModuleWithService injects an
// explicit service for tests. Module() registers with no database,
// so every endpoint reports 503 assessment.database_unavailable
// instead of placeholder success (ADR-013).
package assessment

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the assessment domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the assessment domain over the shared pool
// db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool. This follows
// the identity module's ModuleWithDB shape exactly
// (db *database.DB); the *pgxpool.Pool spelling in the Phase 2
// brief is the same shared pool seen through the platform
// database handle, which the server owns.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, identity.NewService(db)))
}

// ModuleWithService registers the assessment domain over an explicit
// service. Tests use this to inject a test database.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "assessment",
		Prefix: "/api/v1/assessment",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/assessment/assessments", func(w http.ResponseWriter, r *http.Request) {
				h.listAssessments(w, r)
			})
			mux.HandleFunc("POST /api/v1/assessment/assessments", func(w http.ResponseWriter, r *http.Request) {
				h.createAssessment(w, r)
			})
			mux.HandleFunc("GET /api/v1/assessment/assessments/{assessmentId}", func(w http.ResponseWriter, r *http.Request) {
				h.getAssessment(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/assessment/assessments/{assessmentId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateAssessment(w, r)
			})
			mux.HandleFunc("GET /api/v1/assessment/assessments/{assessmentId}/marks", func(w http.ResponseWriter, r *http.Request) {
				h.listMarks(w, r)
			})
			mux.HandleFunc("POST /api/v1/assessment/assessments/{assessmentId}/marks", func(w http.ResponseWriter, r *http.Request) {
				h.enterMarks(w, r)
			})
			mux.HandleFunc("POST /api/v1/assessment/assessments/{assessmentId}/moderate", func(w http.ResponseWriter, r *http.Request) {
				h.moderate(w, r)
			})
			mux.HandleFunc("POST /api/v1/assessment/assessments/{assessmentId}/approve", func(w http.ResponseWriter, r *http.Request) {
				h.approve(w, r)
			})
			mux.HandleFunc("POST /api/v1/assessment/assessments/{assessmentId}/publish", func(w http.ResponseWriter, r *http.Request) {
				h.publish(w, r)
			})
			mux.HandleFunc("GET /api/v1/assessment/grading-schemes", func(w http.ResponseWriter, r *http.Request) {
				h.listSchemes(w, r)
			})
			mux.HandleFunc("POST /api/v1/assessment/grading-schemes", func(w http.ResponseWriter, r *http.Request) {
				h.createScheme(w, r)
			})
			mux.HandleFunc("GET /api/v1/assessment/grading-schemes/{schemeId}", func(w http.ResponseWriter, r *http.Request) {
				h.getScheme(w, r)
			})
			mux.HandleFunc("POST /api/v1/assessment/marks/{markId}/correct", func(w http.ResponseWriter, r *http.Request) {
				h.correctMark(w, r)
			})
			mux.HandleFunc("GET /api/v1/assessment/report-cards", func(w http.ResponseWriter, r *http.Request) {
				h.reportCards(w, r)
			})
			mux.HandleFunc("GET /api/v1/assessment/transcripts/{studentId}", func(w http.ResponseWriter, r *http.Request) {
				h.transcript(w, r)
			})
		},
	}
}
