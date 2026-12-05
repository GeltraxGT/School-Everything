// Command worker runs bounded background processing: outbox relay,
// scheduled jobs, and notification delivery. Concurrency is bounded
// by design; the relay loop is a placeholder until the data-platform
// agent wires the PostgreSQL outbox.
package main

import (
	"log/slog"
	"os"
	"os/signal"
	"time"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	log.Info("worker.starting", "note", "outbox relay not yet wired to PostgreSQL; see TRACK.md")
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	for {
		select {
		case <-ticker.C:
			log.Info("worker.tick", "outbox_pending", 0)
		case <-stop:
			log.Info("worker.stopped")
			return
		}
	}
}
