package edge

// Token-bucket limiter keyed by class+subject (APP.md §4.2). Per process:
// a second API instance needs a shared store (Postgres/Redis) — recorded ceiling.

import (
	"math"
	"sort"
	"sync"
	"time"
)

const (
	limiterBucketIdleTTL = 10 * time.Minute
	limiterSweepInterval = time.Minute
)

type tokenBucket struct {
	tokens float64
	last   time.Time
}

type limiter struct {
	mu        sync.Mutex
	now       func() time.Time
	max       int
	buckets   map[string]*tokenBucket
	lastSweep time.Time
}

func newLimiter(now func() time.Time, max int) *limiter {
	if now == nil {
		now = time.Now
	}
	if max < 1 {
		max = 1
	}
	return &limiter{
		now:       now,
		max:       max,
		buckets:   make(map[string]*tokenBucket),
		lastSweep: now(),
	}
}

func (l *limiter) allow(key string, rate, burst float64) (ok bool, remaining int, retryAfter time.Duration) {
	if rate < 0 {
		rate = 0
	}
	if burst < 0 {
		burst = 0
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweepLocked(now)

	b, exists := l.buckets[key]
	if !exists {
		if len(l.buckets) >= l.max {
			l.evictLocked()
		}
		b = &tokenBucket{tokens: burst, last: now}
		l.buckets[key] = b
	} else {
		if rate > 0 && now.After(b.last) {
			b.tokens += now.Sub(b.last).Seconds() * rate
		}
		if b.tokens > burst {
			b.tokens = burst
		}
		b.last = now
	}

	if b.tokens >= 1 {
		b.tokens--
		return true, int(math.Floor(b.tokens)), 0
	}

	remaining = int(math.Floor(b.tokens))
	if remaining < 0 {
		remaining = 0
	}
	if rate > 0 {
		wait := (1 - b.tokens) / rate
		if wait > 0 {
			retryAfter = time.Duration(wait * float64(time.Second))
			if retryAfter <= 0 {
				retryAfter = time.Nanosecond
			}
		}
	}
	return false, remaining, retryAfter
}

func (l *limiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}

func (l *limiter) sweepLocked(now time.Time) {
	if now.Sub(l.lastSweep) < limiterSweepInterval {
		return
	}
	for key, b := range l.buckets {
		if now.Sub(b.last) > limiterBucketIdleTTL {
			delete(l.buckets, key)
		}
	}
	l.lastSweep = now
}

// evictLocked drops the least-recently-used ~1% of buckets.
// ponytail: full sort under the lock (~10-20ms at 100k keys, once per ~1k new
// keys when full); switch to a container/list LRU if that shows up in latency.
func (l *limiter) evictLocked() {
	if len(l.buckets) == 0 {
		return
	}
	n := len(l.buckets) / 100
	if n < 1 {
		n = 1
	}
	keys := make([]string, 0, len(l.buckets))
	for key := range l.buckets {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		return l.buckets[keys[i]].last.Before(l.buckets[keys[j]].last)
	})
	for _, key := range keys[:n] {
		delete(l.buckets, key)
	}
}
