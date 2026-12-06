// Command worker runs bounded background processing: the outbox
// relay (and, later, scheduled jobs and notification delivery).
// It opens its own pool — it is a separate process from the server,
// so the one-pool-per-process rule still holds — and runs a bounded
// number of relay workers over the shared PostgreSQL outbox
// (internal/platform/database.Relay). No Redis, no Kafka, no new
// infrastructure.
//
// The worker does not run migrations: the server owns them. Start
// the server once (or apply migrations by hand) before starting
// the worker; until the outbox table exists, relay passes fail,
// are logged, and are retried on the next poll.
//
// Delivery seam: the relay hands each claimed row to a Dispatcher.
// No event consumer exists yet, so the worker wires LogDispatcher,
// which logs the event and reports it delivered. That is the
// interim sink, stated plainly: events are delivered to the log
// only. The first real consumer replaces LogDispatcher with its
// own implementation of database.Dispatcher; the relay, its
// retry budget, and its dead-lettering do not change.
//
// Configuration (all optional except DATABASE_URL):
//
//	OUTBOX_WORKERS       relay goroutines, default 1, capped at 8.
//	OUTBOX_POLL_INTERVAL pause between relay passes, default 5s.
//	OUTBOX_BATCH_SIZE    rows claimed per pass, default 100.
//	OUTBOX_MAX_ATTEMPTS  delivery attempts before dead-letter, default 5.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
)

// maxWorkers caps OUTBOX_WORKERS. The relay is bounded by design:
// more workers than this against one small pool buys nothing and
// risks starving the server's pool.
const maxWorkers = 8

// LogDispatcher is the interim event sink: it logs the event and
// reports it delivered. Replace it with a real consumer (see the
// package doc) when the first subscriber lands.
type LogDispatcher struct {
	log *slog.Logger
}

// Dispatch logs the event. It never fails: the log is the delivery.
func (d LogDispatcher) Dispatch(_ context.Context, row database.OutboxRow) error {
	d.log.Info("worker.event_delivered",
		"event_id", row.EventID,
		"event_type", row.EventType,
		"tenant_id", row.TenantID,
		"correlation_id", row.CorrelationID)
	return nil
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("worker.failed", "error", err)
		os.Exit(1)
	}
	log.Info("worker.stopped")
}

func run(log *slog.Logger) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("worker: DATABASE_URL is not set; the worker relays the PostgreSQL outbox and cannot run without it")
	}
	cfg, err := relayConfigFromEnv()
	if err != nil {
		return err
	}
	workers, err := workersFromEnv()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := database.NewFromDSN(ctx, dsn)
	if err != nil {
		// Never log the DSN: it carries the database password.
		return fmt.Errorf("worker: open pool: %w", err)
	}
	defer db.Close()

	relay, err := database.NewRelay(db, LogDispatcher{log: log}, cfg)
	if err != nil {
		return fmt.Errorf("worker: relay: %w", err)
	}
	log.Info("worker.starting",
		"workers", workers,
		"batch_size", cfg.BatchSize,
		"max_attempts", cfg.MaxAttempts,
		"poll_interval", cfg.PollInterval)

	runCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			relay.Run(runCtx, log)
		}()
	}
	<-runCtx.Done()
	wg.Wait()
	return nil
}

// relayConfigFromEnv reads OUTBOX_POLL_INTERVAL, OUTBOX_BATCH_SIZE
// and OUTBOX_MAX_ATTEMPTS. Unset means the relay default; a bad
// value fails startup instead of silently running unbounded.
func relayConfigFromEnv() (database.RelayConfig, error) {
	cfg := database.DefaultRelayConfig()
	if v := os.Getenv("OUTBOX_POLL_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return cfg, fmt.Errorf("worker: bad OUTBOX_POLL_INTERVAL %q: %w", v, err)
		}
		if d <= 0 {
			return cfg, fmt.Errorf("worker: OUTBOX_POLL_INTERVAL %q must be positive", v)
		}
		cfg.PollInterval = d
	}
	if v := os.Getenv("OUTBOX_BATCH_SIZE"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("worker: bad OUTBOX_BATCH_SIZE %q: %w", v, err)
		}
		cfg.BatchSize = n
	}
	if v := os.Getenv("OUTBOX_MAX_ATTEMPTS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("worker: bad OUTBOX_MAX_ATTEMPTS %q: %w", v, err)
		}
		cfg.MaxAttempts = n
	}
	return cfg, nil
}

// workersFromEnv reads OUTBOX_WORKERS: default 1, capped at
// maxWorkers, minimum 1. A bad value fails startup.
func workersFromEnv() (int, error) {
	v := os.Getenv("OUTBOX_WORKERS")
	if v == "" {
		return 1, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("worker: bad OUTBOX_WORKERS %q: %w", v, err)
	}
	if n < 1 {
		return 0, fmt.Errorf("worker: OUTBOX_WORKERS %q must be at least 1", v)
	}
	if n > maxWorkers {
		log := slog.Default()
		log.Warn("worker.workers_capped", "requested", n, "cap", maxWorkers)
		return maxWorkers, nil
	}
	return n, nil
}
