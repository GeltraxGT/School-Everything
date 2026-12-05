// Package tenancy resolves and carries tenant context. The tenant is
// the institution boundary. Every tenant-owned record and query must
// carry the tenant ID resolved here, never a client-supplied ID that
// was not authorized first.
//
// Foundation note: tenant resolution here is header-based for local
// development only (X-Tenant-ID). Production resolution must come from
// the authenticated session issued by the identity module; the
// identity agent replaces Resolve with that source. No handler may
// read a tenant ID from a query param or body and trust it.
package tenancy

import (
	"context"
	"net/http"

	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

type ctxKey struct{}

// Tenant is the resolved institution context for one request.
type Tenant struct {
	ID   string
	Name string
}

// WithTenant stores the tenant in the request context.
func WithTenant(ctx context.Context, t Tenant) context.Context {
	return context.WithValue(ctx, ctxKey{}, t)
}

// FromContext returns the tenant for this request, if any.
func FromContext(ctx context.Context) (Tenant, bool) {
	t, ok := ctx.Value(ctxKey{}).(Tenant)
	return t, ok
}

// Resolve reads the tenant for a request. Development-only source:
// the X-Tenant-ID header. Returns identity.tenant_missing when absent.
func Resolve(r *http.Request) (Tenant, error) {
	id := r.Header.Get("X-Tenant-ID")
	if id == "" {
		return Tenant{}, apperrors.New("identity", "identity.tenant_missing", http.StatusBadRequest, "tenant is required")
	}
	return Tenant{ID: id}, nil
}

// Require is middleware that resolves the tenant and stores it in
// context, rejecting requests without one.
func Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t, err := Resolve(r)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":"identity.tenant_missing","module":"identity","message":"tenant is required"}}`))
			return
		}
		next.ServeHTTP(w, r.WithContext(WithTenant(r.Context(), t)))
	})
}
