// Command server runs the education platform API. One Go process,
// modular monolith: domain modules register with the registry and
// are wired by the HTTP server. No database is required to start;
// /health/ready reports degraded until one is configured.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/httpserver"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	reg := &registry.Registry{}
	reg.Register(identity.Module())

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	dbReady := os.Getenv("DATABASE_URL") != ""

	srv := &http.Server{
		Addr:         addr,
		Handler:      httpserver.New(log, reg, dbReady),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	go func() {
		log.Info("server.starting", "addr", addr, "db_ready", dbReady, "modules", reg.Names())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server.failed", "error", err)
			os.Exit(1)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Info("server.stopped")
}
