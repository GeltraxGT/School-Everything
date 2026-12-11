package platform

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/edge"
)

// TenantDirectory lists tenants for the console.
type TenantDirectory interface {
	ListTenants(ctx context.Context) ([]TenantInfo, error)
}

// UsageSource exposes the traffic counters the edge chain collects.
type UsageSource interface {
	Usage() (since time.Time, rows []edge.Usage)
}

// blockRule is one active platform-level block.
type blockRule struct {
	kind      string
	value     string
	expiresAt *time.Time
}

// snapshot is the cached policy view of the platform tables.
type snapshot struct {
	entitlements map[string]map[string]bool
	plans        map[string]string
	blocks       []blockRule
	loadedAt     time.Time
}

// sessionEntry is one cached session resolution.
type sessionEntry struct {
	tenantID string
	userID   string
	until    time.Time
}

// Service is the platform domain: tenant console reads plus the
// high-volume policy lookups the edge chain performs per request.
type Service struct {
	db      *database.DB
	auth    *identity.Service
	tenants TenantDirectory
	usage   UsageSource
	now     func() time.Time
	log     *slog.Logger

	mu   sync.Mutex
	snap *snapshot

	sessMu   sync.Mutex
	sessions map[string]sessionEntry
}

// NewService builds the platform service. Callers attach the tenant
// directory and usage source with the With* options.
func NewService(db *database.DB, auth *identity.Service) *Service {
	return &Service{
		db:       db,
		auth:     auth,
		now:      time.Now,
		log:      slog.Default(),
		sessions: make(map[string]sessionEntry),
	}
}

// WithTenants attaches the tenant list source.
func (s *Service) WithTenants(d TenantDirectory) *Service {
	if s != nil {
		s.tenants = d
	}
	return s
}

// WithUsage attaches the traffic counter source.
func (s *Service) WithUsage(u UsageSource) *Service {
	if s != nil {
		s.usage = u
	}
	return s
}

// WithClock replaces the clock; tests inject a fake one.
func (s *Service) WithClock(now func() time.Time) *Service {
	if s != nil && now != nil {
		s.now = now
	}
	return s
}

// Auth exposes the identity service the console validates sessions with.
func (s *Service) Auth() *identity.Service {
	if s == nil {
		return nil
	}
	return s.auth
}

// normalizeRole lowercases a role name and folds spaces and dashes into
// underscores.
func normalizeRole(r string) string {
	r = strings.ToLower(strings.TrimSpace(r))
	r = strings.NewReplacer(" ", "_", "-", "_").Replace(r)
	return r
}

// operatorRanks orders the operator roles from strongest to weakest.
var operatorRanks = map[string]int{
	"platform_owner":     3,
	"platform_developer": 2,
	"platform_support":   1,
}

// operatorRole returns the highest operator role over the caller's active
// memberships, or "" when the caller is not an operator.
func operatorRole(auth *identity.AuthContext) string {
	if auth == nil {
		return ""
	}
	best, bestRank := "", 0
	for _, m := range auth.Memberships {
		if !strings.EqualFold(strings.TrimSpace(m.Status), "active") {
			continue
		}
		for _, ra := range m.Roles {
			role := normalizeRole(ra.Role)
			rank, ok := operatorRanks[role]
			if !ok || rank <= bestRank {
				continue
			}
			best, bestRank = role, rank
		}
	}
	return best
}

// requireOperator returns the caller's operator role, or a 403 when it has
// none or when a read-only support operator attempts a write.
func (s *Service) requireOperator(auth *identity.AuthContext, write bool) (string, error) {
	role := operatorRole(auth)
	if role == "" {
		return "", errIdentity("identity.forbidden", 403, "operator access is required")
	}
	if write && role == "platform_support" {
		return role, errIdentity("identity.forbidden", 403, "support operators have read-only access")
	}
	return role, nil
}

// invalidate drops the cached policy snapshot so the next read reloads it.
func (s *Service) invalidate() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.snap = nil
	s.mu.Unlock()
}
