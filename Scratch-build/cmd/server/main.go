// Command server runs the education platform API. One Go process,
// modular monolith: domain modules register with the registry and
// are wired by the HTTP server. When DATABASE_URL is set, the
// server opens the database pool, runs embedded migrations, and
// fails fast if either step fails; without it, the server still
// starts and /health/ready reports degraded.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/academics"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/admissions"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/analytics"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/assessment"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/attendance"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/communication"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/facilities"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/finance"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/hostel"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/institution"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/library"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/loganalyzer"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/notifications"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/timetable"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/transport"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/httpserver"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/websocket"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	// One pool for the whole process: the server opens it here and
	// injects it into the identity module and the health check.
	// No module opens its own pool.
	var db *database.DB
	var dbHealth httpserver.HealthCheck
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		var err error
		db, err = openAndMigrate(log, dsn)
		if err != nil {
			// Never log the DSN: it carries the database password.
			log.Error("server.database_unavailable", "error", err)
			os.Exit(1)
		}
		defer db.Close()
		dbHealth = db.Health
	} else {
		log.Info("server.starting_without_database", "note", "/health/ready reports degraded until DATABASE_URL is set")
	}

	reg := &registry.Registry{}
	if db != nil {
		// One shared identity service: it is both the identity
		// module and the session authenticator for other domains.
		// Every domain is wired through ModuleWithService so no
		// module builds a second identity service or pool.
		identitySvc := identity.NewService(db)
		reg.Register(identity.ModuleWithService(identitySvc))
		reg.Register(institution.ModuleWithService(institution.NewService(db, identitySvc)))
		studentsSvc := students.NewService(db)
		reg.Register(students.ModuleWithService(studentsSvc, identitySvc))
		reg.Register(admissions.ModuleWithService(admissions.NewService(db), identitySvc))
		reg.Register(academics.ModuleWithService(academics.NewService(db.Pool(), identitySvc)))
		reg.Register(timetable.ModuleWithService(timetable.NewService(db.Pool()), identitySvc))
		reg.Register(attendance.ModuleWithService(attendance.NewService(db.Pool()).WithSlotReader(timetable.NewService(db.Pool())).WithStudentScope(studentsSvc), identitySvc))
		reg.Register(assessment.ModuleWithService(assessment.NewService(db, identitySvc).WithStudentScope(studentsSvc)))
		reg.Register(hostel.ModuleWithService(hostel.NewService(db, identitySvc)))
		reg.Register(library.ModuleWithService(library.NewService(db, identitySvc)))
		reg.Register(transport.ModuleWithService(transport.NewService(db, identitySvc)))
		reg.Register(facilities.ModuleWithService(facilities.NewService(db, identitySvc)))
		// Phase 5: finance (fake payment adapter only — no real
		// gateway credentials), analytics, and the audit/log
		// analyzer product domain.
		reg.Register(finance.ModuleWithService(finance.NewService(db, identitySvc).WithStudentScope(studentsSvc)))
		reg.Register(analytics.ModuleWithService(analytics.NewService(db, identitySvc)))
		reg.Register(loganalyzer.ModuleWithService(loganalyzer.NewService(db, identitySvc)))
		commSvc := communication.NewService(db, identitySvc)
		reg.Register(communication.ModuleWithService(commSvc))
		notifSvc := notifications.NewService(db, identitySvc)
		// Device revoke blocks refresh: identity asks the
		// notifications registry whether the session's device
		// is revoked before rotating a refresh token.
		identitySvc.WithDeviceRegistry(notifSvc)
		reg.Register(notifications.ModuleWithService(notifSvc))
		reg.Register(websocket.ModuleWithGateway(websocket.NewGateway(db, commSvc, identitySvc)))
	} else {
		reg.Register(identity.Module())
		reg.Register(institution.Module())
		reg.Register(students.Module())
		reg.Register(admissions.Module())
		reg.Register(academics.Module())
		reg.Register(timetable.Module())
		reg.Register(attendance.Module())
		reg.Register(assessment.Module())
		reg.Register(hostel.Module())
		reg.Register(library.Module())
		reg.Register(transport.Module())
		reg.Register(facilities.Module())
		reg.Register(finance.Module())
		reg.Register(analytics.Module())
		reg.Register(loganalyzer.Module())
		reg.Register(communication.Module())
		reg.Register(notifications.Module())
		reg.Register(websocket.Module())
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      httpserver.New(log, reg, dbHealth),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	go func() {
		log.Info("server.starting", "addr", addr, "db_configured", db != nil, "modules", reg.Names())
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

// openAndMigrate opens the pool (database.New pings once, so an
// unreachable database fails fast here) and applies every pending
// migration before the server listens.
func openAndMigrate(log *slog.Logger, dsn string) (*database.DB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := database.NewFromDSN(ctx, dsn)
	if err != nil {
		return nil, err
	}
	migFS, err := migrationsFS()
	if err != nil {
		db.Close()
		return nil, err
	}
	mig, err := database.NewMigrator(db, migFS, "migrations")
	if err != nil {
		db.Close()
		return nil, err
	}
	applied, err := mig.Migrate(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}
	log.Info("server.migrations_applied", "applied", applied)
	return db, nil
}

// migrationsFS locates the checked-in migrations directory. The
// database package cannot embed ../../migrations itself, and
// go:embed in this package cannot reach it either (embed patterns
// reject ".."), so the server reads the directory from disk: it
// walks up from the working directory to the module root, the
// directory holding go.mod and migrations/. A future root package
// owning a go:embed of migrations/ can replace this lookup without
// changing the runner call. The SQL files stay the single source of
// truth; nothing is duplicated into this binary.
func migrationsFS() (fs.FS, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("server: locate migrations: %w", err)
	}
	dir := cwd
	for {
		if fileExists(filepath.Join(dir, "go.mod")) && dirExists(filepath.Join(dir, "migrations")) {
			return os.DirFS(dir), nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, errors.New("server: migrations directory not found; run the server from the Scratch-build module root or a subdirectory of it")
		}
		dir = parent
	}
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func dirExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}
