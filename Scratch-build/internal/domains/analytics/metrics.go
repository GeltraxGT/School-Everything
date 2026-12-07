// Infrastructure metrics. Every number is read from the running
// process or the database at call time; nothing here is invented.
// CPU percent comes from /proc/self/stat (user plus system time
// over process wall time since start); memory and goroutines come
// from the Go runtime; HTTP totals and WebSocket connections come
// from the platform observability counters; pool numbers come from
// the pgx pool; outbox depth and oldest age come from the outbox
// table for the session tenant.
package analytics

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/observability"
)

// InfraMetrics reads the live infrastructure snapshot for the session tenant.
func (s *Service) InfraMetrics(ctx context.Context, auth *identity.AuthContext) (*InfraMetrics, error) {
	tenant, err := requirePermission(auth, permMetricsRead)
	if err != nil {
		return nil, err
	}
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	stats := s.db.Stats()
	idle, inUse := 0, 0
	if stats != nil {
		idle = int(stats.IdleConns())
		inUse = int(stats.AcquiredConns())
	}
	requests := observability.Default.Requests.Load()
	errs := observability.Default.Errors.Load()
	errorRate := 0.0
	if requests > 0 {
		errorRate = float64(errs) / float64(requests)
	}
	depth, oldestAge, err := s.outboxDepth(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("analytics: outbox depth: %w", err)
	}
	return &InfraMetrics{
		AsOf: time.Now().UTC(), CPUPercent: processCPUPercent(),
		DBPoolIdle: idle, DBPoolInUse: inUse, Goroutines: runtime.NumGoroutine(),
		HTTPErrorRate: errorRate, HTTPRequestsTotal: requests,
		MemoryBytes: int64(mem.Alloc), OutboxDepth: depth,
		OutboxOldestAgeSeconds: oldestAge, TenantID: tenant,
		WebSocketConnections: observability.Default.WSConnections.Load(),
	}, nil
}

// outboxDepth counts pending outbox events for the tenant and the
// age in seconds of the oldest one.
func (s *Service) outboxDepth(ctx context.Context, tenant string) (int, int64, error) {
	var depth int
	var oldest *time.Time
	err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*), min(created_at) FROM outbox_events
		 WHERE tenant_id = $1 AND status = 'pending'`, tenant).Scan(&depth, &oldest)
	if err != nil {
		return 0, 0, err
	}
	var age int64
	if oldest != nil {
		age = int64(time.Since(oldest.UTC()).Seconds())
		if age < 0 {
			age = 0
		}
	}
	return depth, age, nil
}

// processCPUPercent reads /proc/self/stat: utime plus stime in
// clock ticks over wall time since the process started. It returns
// 0 when /proc is unavailable (for example on a non-Linux host)
// rather than inventing a number.
func processCPUPercent() float64 {
	stat, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(stat))
	if len(fields) < 22 {
		return 0
	}
	utime, err1 := strconv.ParseFloat(fields[13], 64)
	stime, err2 := strconv.ParseFloat(fields[14], 64)
	startTicks, err3 := strconv.ParseFloat(fields[21], 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0
	}
	uptime, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	upFields := strings.Fields(string(uptime))
	if len(upFields) < 1 {
		return 0
	}
	upSeconds, err := strconv.ParseFloat(upFields[0], 64)
	if err != nil {
		return 0
	}
	const ticksPerSecond = 100.0
	cpuSeconds := (utime + stime) / ticksPerSecond
	wallSeconds := upSeconds - startTicks/ticksPerSecond
	if wallSeconds <= 0 {
		return 0
	}
	return cpuSeconds / wallSeconds * 100
}
