// Package admissions is the admissions domain module. It owns
// enquiries, applications, review and admission decisions, and
// enrollment. Enrollment creates the student record through the
// students domain interface; this module never writes to students
// or guardians tables. Other modules must not read its tables
// directly; they use its published interface (DOMAIN_MAP
// section 3.3).
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011).
//
// Wiring: this module never opens a database connection. The server
// opens the single shared pool (internal/platform/database) and
// injects it with ModuleWithDB; ModuleWithService injects explicit
// services for tests. Module() registers with no database, so every
// endpoint reports 503 instead of placeholder success (ADR-013).
package admissions

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the admissions domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil, auth: nil})
}

// ModuleWithDB registers the admissions domain over the shared pool
// db. A nil db is the same as Module: no database, handlers return
// 503. The module never opens its own pool.
//
// Note on the brief: it names ModuleWithDB(db *pgxpool.Pool), but
// the identity module this follows takes *database.DB, the single
// pool handle the server opens. This module follows identity; the
// coordinator wires the same *database.DB it passes to identity.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db), identity.NewService(db))
}

// ModuleWithService registers the admissions domain over explicit
// services. Tests use this to inject a test database.
func ModuleWithService(svc *Service, auth *identity.Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc, auth: auth})
}

// StudentsService exposes the students service an admissions
// Service enrolls through, for test seeding.
func StudentsService(svc *Service) *students.Service { return svc.Students() }

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "admissions",
		Prefix: "/api/v1/admissions",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/admissions/applications", func(w http.ResponseWriter, r *http.Request) {
				h.listApplications(w, r)
			})
			mux.HandleFunc("POST /api/v1/admissions/applications", func(w http.ResponseWriter, r *http.Request) {
				h.createApplication(w, r)
			})
			mux.HandleFunc("GET /api/v1/admissions/applications/{applicationId}", func(w http.ResponseWriter, r *http.Request) {
				h.getApplication(w, r)
			})
			mux.HandleFunc("POST /api/v1/admissions/applications/{applicationId}/review", func(w http.ResponseWriter, r *http.Request) {
				h.reviewApplication(w, r)
			})
			mux.HandleFunc("POST /api/v1/admissions/applications/{applicationId}/decide", func(w http.ResponseWriter, r *http.Request) {
				h.decideApplication(w, r)
			})
			mux.HandleFunc("POST /api/v1/admissions/applications/{applicationId}/enroll", func(w http.ResponseWriter, r *http.Request) {
				h.enrollApplication(w, r)
			})
			mux.HandleFunc("GET /api/v1/admissions/enquiries", func(w http.ResponseWriter, r *http.Request) {
				h.listEnquiries(w, r)
			})
			mux.HandleFunc("POST /api/v1/admissions/enquiries", func(w http.ResponseWriter, r *http.Request) {
				h.createEnquiry(w, r)
			})
			mux.HandleFunc("GET /api/v1/admissions/enquiries/{enquiryId}", func(w http.ResponseWriter, r *http.Request) {
				h.getEnquiry(w, r)
			})
		},
	}
}
