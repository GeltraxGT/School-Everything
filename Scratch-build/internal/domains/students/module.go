// Package students is the students + guardians domain module. It
// owns student profiles, enrollment lifecycle, consent records,
// guardian profiles, and parent-child relationships. Other modules
// must not read its tables directly; they use its published
// interface (DOMAIN_MAP sections 3.4 and 3.5).
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011).
//
// Wiring: this module never opens a database connection. The server
// opens the single shared pool (internal/platform/database) and
// injects it with ModuleWithDB; ModuleWithService injects explicit
// services for tests. Module() registers with no database, so every
// endpoint reports 503 instead of placeholder success (ADR-013).
// The guardians routes live here because the brief gives this unit
// the students and admissions paths only; guardians are the
// students module's linked profiles in this slice.
package students

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the students domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil, auth: nil})
}

// ModuleWithDB registers the students domain over the shared pool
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

// ModuleWithService registers the students domain over explicit
// services. Tests use this to inject a test database.
func ModuleWithService(svc *Service, auth *identity.Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc, auth: auth})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "students",
		Prefix: "/api/v1/students",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/students", func(w http.ResponseWriter, r *http.Request) {
				h.listStudents(w, r)
			})
			mux.HandleFunc("POST /api/v1/students", func(w http.ResponseWriter, r *http.Request) {
				h.createStudent(w, r)
			})
			mux.HandleFunc("GET /api/v1/students/{studentId}", func(w http.ResponseWriter, r *http.Request) {
				h.getStudent(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/students/{studentId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateStudent(w, r)
			})
			mux.HandleFunc("GET /api/v1/students/{studentId}/guardians", func(w http.ResponseWriter, r *http.Request) {
				h.listStudentGuardians(w, r)
			})
			mux.HandleFunc("GET /api/v1/students/{studentId}/consent", func(w http.ResponseWriter, r *http.Request) {
				h.listConsent(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/students/{studentId}/consent", func(w http.ResponseWriter, r *http.Request) {
				h.updateConsent(w, r)
			})
			mux.HandleFunc("POST /api/v1/students/{studentId}/promote", func(w http.ResponseWriter, r *http.Request) {
				h.promoteStudent(w, r)
			})
			mux.HandleFunc("POST /api/v1/students/{studentId}/transfer", func(w http.ResponseWriter, r *http.Request) {
				h.transferStudent(w, r)
			})
			mux.HandleFunc("POST /api/v1/students/{studentId}/withdraw", func(w http.ResponseWriter, r *http.Request) {
				h.withdrawStudent(w, r)
			})
			mux.HandleFunc("GET /api/v1/guardians", func(w http.ResponseWriter, r *http.Request) {
				h.listGuardians(w, r)
			})
			mux.HandleFunc("POST /api/v1/guardians", func(w http.ResponseWriter, r *http.Request) {
				h.createGuardian(w, r)
			})
			mux.HandleFunc("GET /api/v1/guardians/{guardianId}", func(w http.ResponseWriter, r *http.Request) {
				h.getGuardian(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/guardians/{guardianId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateGuardian(w, r)
			})
			mux.HandleFunc("POST /api/v1/guardians/{guardianId}/relationships", func(w http.ResponseWriter, r *http.Request) {
				h.createRelationship(w, r)
			})
			mux.HandleFunc("POST /api/v1/guardians/relationships/{relationshipId}/verify", func(w http.ResponseWriter, r *http.Request) {
				h.verifyRelationship(w, r)
			})
		},
	}
}
