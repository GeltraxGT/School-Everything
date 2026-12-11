package platform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/edge"
)

// Compile-time proof that the platform domain satisfies the edge policy port.
var _ edge.Policy = (*Service)(nil)

const (
	// policyTTL bounds how long a loaded policy snapshot stays fresh.
	policyTTL = 30 * time.Second
	// sessionCacheTTL bounds how long a resolved session stays cached.
	sessionCacheTTL = 30 * time.Second
	// maxCachedSessions caps the session resolution cache.
	maxCachedSessions = 50000
	// blockedReason is the short public reason returned to blocked callers.
	blockedReason = "access is blocked by platform policy"
)

// policyClock reads the service clock, falling back to time.Now.
func (s *Service) policyClock() time.Time {
	if s == nil || s.now == nil {
		return time.Now()
	}
	return s.now()
}

// logger returns the service logger, falling back to the default one.
func (s *Service) logger() *slog.Logger {
	if s == nil || s.log == nil {
		return slog.Default()
	}
	return s.log
}

// moduleKey normalizes a module name for entitlement lookups.
func moduleKey(module string) string {
	return strings.ToLower(strings.TrimSpace(module))
}

// emptySnapshot is the fail-open policy view used before the first load
// and whenever the database is unavailable.
func emptySnapshot() *snapshot {
	return &snapshot{
		entitlements: make(map[string]map[string]bool),
		plans:        make(map[string]string),
	}
}

// policy returns the cached policy snapshot, reloading it when it is
// missing or older than policyTTL. On a load failure the previous view is
// kept and the error is logged, so the edge chain keeps failing open.
func (s *Service) policy(ctx context.Context) *snapshot {
	if s == nil {
		return emptySnapshot()
	}
	// Single-flight: the reload runs under the lock, so a TTL expiry under
	// load costs one set of queries, not one per in-flight request.
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.snap
	if cur != nil && s.policyClock().Sub(cur.loadedAt) < policyTTL {
		return cur
	}
	next, err := s.loadPolicySnapshot(ctx)
	if err != nil {
		s.logger().Warn("platform.policy_load_failed", "error", err)
		stale := emptySnapshot()
		if cur != nil {
			*stale = *cur
		}
		// Stamp the retry time so an outage does not hammer the database.
		stale.loadedAt = s.policyClock()
		s.snap = stale
		return stale
	}
	s.snap = next
	return next
}

// loadPolicySnapshot reads entitlements, plans and active blocks.
func (s *Service) loadPolicySnapshot(ctx context.Context) (*snapshot, error) {
	if s.db == nil || s.db.Pool() == nil {
		return nil, fmt.Errorf("platform: database is not open")
	}
	pool := s.db.Pool()
	snap := emptySnapshot()
	snap.loadedAt = s.policyClock()

	rows, err := pool.Query(ctx, `SELECT tenant_id::text, module, enabled FROM tenant_entitlements`)
	if err != nil {
		return nil, fmt.Errorf("platform: load entitlements: %w", err)
	}
	for rows.Next() {
		var tenantID, module string
		var enabled bool
		if err := rows.Scan(&tenantID, &module, &enabled); err != nil {
			rows.Close()
			return nil, fmt.Errorf("platform: scan entitlement: %w", err)
		}
		if snap.entitlements[tenantID] == nil {
			snap.entitlements[tenantID] = make(map[string]bool)
		}
		snap.entitlements[tenantID][moduleKey(module)] = enabled
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("platform: read entitlements: %w", err)
	}
	rows.Close()

	rows, err = pool.Query(ctx, `SELECT tenant_id::text, plan FROM tenant_plans`)
	if err != nil {
		return nil, fmt.Errorf("platform: load plans: %w", err)
	}
	for rows.Next() {
		var tenantID, plan string
		if err := rows.Scan(&tenantID, &plan); err != nil {
			rows.Close()
			return nil, fmt.Errorf("platform: scan plan: %w", err)
		}
		snap.plans[tenantID] = plan
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("platform: read plans: %w", err)
	}
	rows.Close()

	rows, err = pool.Query(ctx, `SELECT kind, value, expires_at FROM platform_blocks WHERE revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now())`)
	if err != nil {
		return nil, fmt.Errorf("platform: load blocks: %w", err)
	}
	for rows.Next() {
		var kind, value string
		var expiresAt pgtype.Timestamptz
		if err := rows.Scan(&kind, &value, &expiresAt); err != nil {
			rows.Close()
			return nil, fmt.Errorf("platform: scan block: %w", err)
		}
		rule := blockRule{kind: kind, value: value}
		if expiresAt.Valid {
			t := expiresAt.Time
			rule.expiresAt = &t
		}
		snap.blocks = append(snap.blocks, rule)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("platform: read blocks: %w", err)
	}
	rows.Close()

	return snap, nil
}

// Resolve maps a raw session cookie value to the session's active tenant
// and user, caching the answer for sessionCacheTTL.
func (s *Service) Resolve(ctx context.Context, sessionToken string) (string, string) {
	if s == nil || s.auth == nil {
		return "", ""
	}
	token := strings.TrimSpace(sessionToken)
	if token == "" {
		return "", ""
	}
	key := sessionHash(token)
	now := s.policyClock()

	s.sessMu.Lock()
	if entry, ok := s.sessions[key]; ok {
		if now.Before(entry.until) {
			s.sessMu.Unlock()
			return entry.tenantID, entry.userID
		}
		delete(s.sessions, key)
	}
	s.sessMu.Unlock()

	auth, err := s.auth.LoadSession(ctx, token)
	if err != nil || auth == nil {
		return "", ""
	}
	entry := sessionEntry{
		tenantID: auth.ActiveTenantID(),
		userID:   auth.User.ID,
		until:    now.Add(sessionCacheTTL),
	}
	if entry.tenantID == "" && entry.userID == "" {
		return "", ""
	}
	s.cacheSession(key, entry)
	return entry.tenantID, entry.userID
}

// sessionHash is the cache key for a raw session token.
func sessionHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// cacheSession stores one resolution, clearing the cache when it is full.
func (s *Service) cacheSession(key string, entry sessionEntry) {
	s.sessMu.Lock()
	defer s.sessMu.Unlock()
	if s.sessions == nil {
		s.sessions = make(map[string]sessionEntry)
	}
	if len(s.sessions) >= maxCachedSessions {
		s.sessions = make(map[string]sessionEntry)
	}
	s.sessions[key] = entry
}

// Blocked reports whether the subject is blocked by an active block rule.
func (s *Service) Blocked(ctx context.Context, sub edge.Subject) (bool, string) {
	if s == nil {
		return false, ""
	}
	snap := s.policy(ctx)
	if snap == nil || len(snap.blocks) == 0 {
		return false, ""
	}
	now := s.policyClock()
	for _, rule := range snap.blocks {
		if rule.expiresAt != nil && !now.Before(*rule.expiresAt) {
			continue
		}
		if blockMatches(rule, sub) {
			return true, blockedReason
		}
	}
	return false, ""
}

// blockMatches reports whether one block rule applies to the subject.
func blockMatches(rule blockRule, sub edge.Subject) bool {
	value := strings.TrimSpace(rule.value)
	if value == "" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(rule.kind)) {
	case "ip":
		return sub.IP != "" && sub.IP == value
	case "user", "user_id":
		return sub.UserID != "" && sub.UserID == value
	case "tenant", "tenant_id":
		return sub.TenantID != "" && sub.TenantID == value
	}
	return false
}

// ModuleEnabled reports whether the tenant may use the module. A missing
// configuration row means the module is enabled.
func (s *Service) ModuleEnabled(ctx context.Context, tenantID, module string) bool {
	if s == nil || tenantID == "" {
		return true
	}
	snap := s.policy(ctx)
	if snap == nil || snap.entitlements == nil {
		return true
	}
	mods, ok := snap.entitlements[tenantID]
	if !ok {
		return true
	}
	enabled, ok := mods[moduleKey(module)]
	if !ok {
		return true
	}
	return enabled
}

// RateMultiplier scales this tenant's rate limits by its plan.
func (s *Service) RateMultiplier(ctx context.Context, tenantID string) float64 {
	if s == nil || tenantID == "" {
		return 1
	}
	snap := s.policy(ctx)
	if snap == nil || snap.plans == nil {
		return 1
	}
	plan := strings.ToLower(strings.TrimSpace(snap.plans[tenantID]))
	multiplier, ok := planMultipliers[plan]
	if !ok || multiplier <= 0 {
		return 1
	}
	return multiplier
}
