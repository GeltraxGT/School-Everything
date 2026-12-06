// Package library is the library domain module. It owns the
// catalogue, copies, loans, reservations, overdue notices, and
// fines (migration 0013). Other modules must not read its tables
// directly; they use its published interface.
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011). Cross-tenant ids are 404, never 403.
//
// Wiring: this module never opens a database connection. The server
// opens the single shared pool (internal/platform/database) and
// injects it with ModuleWithDB; ModuleWithService injects an
// explicit service for tests. Module() registers with no database,
// so every endpoint reports 503 library.database_unavailable
// instead of placeholder success (ADR-013).
package library

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the library domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the library domain over the shared pool
// db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, identity.NewService(db)))
}

// ModuleWithService registers the library domain over an explicit
// service. Tests use this to inject a test database.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "library",
		Prefix: "/api/v1/library",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/library/catalogue", func(w http.ResponseWriter, r *http.Request) {
				h.listCatalogueItems(w, r)
			})
			mux.HandleFunc("POST /api/v1/library/catalogue", func(w http.ResponseWriter, r *http.Request) {
				h.createCatalogueItem(w, r)
			})
			mux.HandleFunc("GET /api/v1/library/catalogue/{itemId}", func(w http.ResponseWriter, r *http.Request) {
				h.getCatalogueItem(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/library/catalogue/{itemId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateCatalogueItem(w, r)
			})
			mux.HandleFunc("GET /api/v1/library/copies", func(w http.ResponseWriter, r *http.Request) {
				h.listCopies(w, r)
			})
			mux.HandleFunc("POST /api/v1/library/copies", func(w http.ResponseWriter, r *http.Request) {
				h.createCopy(w, r)
			})
			mux.HandleFunc("GET /api/v1/library/copies/{copyId}", func(w http.ResponseWriter, r *http.Request) {
				h.getCopy(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/library/copies/{copyId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateCopy(w, r)
			})
			mux.HandleFunc("GET /api/v1/library/fines", func(w http.ResponseWriter, r *http.Request) {
				h.listFines(w, r)
			})
			mux.HandleFunc("GET /api/v1/library/fines/{fineId}", func(w http.ResponseWriter, r *http.Request) {
				h.getFine(w, r)
			})
			mux.HandleFunc("GET /api/v1/library/loans", func(w http.ResponseWriter, r *http.Request) {
				h.listLoans(w, r)
			})
			mux.HandleFunc("POST /api/v1/library/loans", func(w http.ResponseWriter, r *http.Request) {
				h.createLoan(w, r)
			})
			mux.HandleFunc("GET /api/v1/library/loans/{loanId}", func(w http.ResponseWriter, r *http.Request) {
				h.getLoan(w, r)
			})
			mux.HandleFunc("POST /api/v1/library/loans/{loanId}/renew", func(w http.ResponseWriter, r *http.Request) {
				h.renewLoan(w, r)
			})
			mux.HandleFunc("POST /api/v1/library/loans/{loanId}/return", func(w http.ResponseWriter, r *http.Request) {
				h.returnLoan(w, r)
			})
			mux.HandleFunc("GET /api/v1/library/overdue", func(w http.ResponseWriter, r *http.Request) {
				h.listOverdue(w, r)
			})
			mux.HandleFunc("GET /api/v1/library/reservations", func(w http.ResponseWriter, r *http.Request) {
				h.listReservations(w, r)
			})
			mux.HandleFunc("POST /api/v1/library/reservations", func(w http.ResponseWriter, r *http.Request) {
				h.createReservation(w, r)
			})
			mux.HandleFunc("GET /api/v1/library/reservations/{reservationId}", func(w http.ResponseWriter, r *http.Request) {
				h.getReservation(w, r)
			})
			mux.HandleFunc("POST /api/v1/library/reservations/{reservationId}/cancel", func(w http.ResponseWriter, r *http.Request) {
				h.cancelReservation(w, r)
			})
			mux.HandleFunc("POST /api/v1/library/reservations/{reservationId}/fulfil", func(w http.ResponseWriter, r *http.Request) {
				h.fulfilReservation(w, r)
			})
		},
	}
}
