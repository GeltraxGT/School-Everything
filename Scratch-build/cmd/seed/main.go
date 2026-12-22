// Command seed loads a small, fictional demo school into a local
// database through the domain services, for the one-command dev stack
// (see docs/CHANGES-devstack.md). It is idempotent: a second run adds
// nothing. LOCAL DEVELOPMENT ONLY: every account shares one test-only
// password (default "smoke-test-only", override with SEED_PASSWORD).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/academics"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/attendance"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/communication"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/finance"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/institution"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/timetable"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
)

func main() {
	reset := flag.Bool("reset", false, "delete the seed tenant's rows, then seed again (local databases only)")
	dsn := flag.String("database-url", os.Getenv("DATABASE_URL"), "Postgres DSN (default $DATABASE_URL)")
	flag.Parse()
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if *dsn == "" {
		fmt.Fprintln(os.Stderr, "seed: DATABASE_URL or --database-url is required")
		os.Exit(2)
	}
	if *reset {
		if err := checkLocalDSN(*dsn); err != nil {
			fmt.Fprintln(os.Stderr, "seed: --reset refused:", err)
			os.Exit(2)
		}
	}
	password := os.Getenv("SEED_PASSWORD")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	db, err := openAndMigrate(ctx, log, *dsn)
	if err != nil {
		// Never log the DSN: it carries the database password.
		log.Error("seed.database_unavailable", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	sum, err := Run(ctx, newDeps(db), Options{Reset: *reset, Password: password, Log: log})
	if err != nil {
		log.Error("seed.failed", "error", err)
		os.Exit(1)
	}
	log.Info("seed.done", "summary", fmt.Sprintf("%+v", sum))
}

// newDeps wires the services the same way cmd/server/main.go does.
func newDeps(db *database.DB) Deps {
	ident := identity.NewService(db)
	stu := students.NewService(db)
	tt := timetable.NewService(db.Pool())
	return Deps{
		DB: db, Identity: ident,
		Institution: institution.NewService(db, ident),
		Academics:   academics.NewService(db.Pool(), ident),
		Students:    stu,
		Timetable:   tt,
		Attendance:  attendance.NewService(db.Pool()).WithSlotReader(tt).WithStudentScope(stu),
		Finance:     finance.NewService(db, ident).WithStudentScope(stu),
		Comm:        communication.NewService(db, ident),
	}
}

// checkLocalDSN allows --reset only against localhost, 127.0.0.1, ::1 or the
// compose service host "postgres".
func checkLocalDSN(dsn string) error {
	u, err := url.Parse(dsn)
	if err != nil {
		return errors.New("DATABASE_URL is not a URL")
	}
	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1", "postgres":
		return nil
	}
	return fmt.Errorf("host %q is not localhost, 127.0.0.1 or postgres", u.Hostname())
}

// openAndMigrate opens the pool and applies pending migrations when the
// migrations directory is reachable (a source checkout). Inside the runtime
// image it is absent: the backend applies them on start, so skip with a log.
func openAndMigrate(ctx context.Context, log *slog.Logger, dsn string) (*database.DB, error) {
	db, err := database.NewFromDSN(ctx, dsn)
	if err != nil {
		return nil, err
	}
	migFS, err := migrationsFS()
	if err != nil {
		log.Warn("seed.migrations_skipped", "reason", err.Error())
		return db, nil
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
	log.Info("seed.migrations_applied", "applied", applied)
	return db, nil
}

// migrationsFS walks up from the working directory to the module root
// (go.mod + migrations/), as cmd/server does.
func migrationsFS() (fs.FS, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	for {
		if st, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil && !st.IsDir() {
			if st, err := os.Stat(filepath.Join(dir, "migrations")); err == nil && st.IsDir() {
				return os.DirFS(dir), nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil, errors.New("migrations directory not found")
		}
		dir = parent
	}
}
