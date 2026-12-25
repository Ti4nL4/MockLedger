// Package testdb starts a throwaway PostgreSQL container for a package's tests and
// applies migration 000001 to it. It is imported only from _test.go files.
package testdb

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

const image = "postgres:18-alpine"

// Run starts the container, applies 000001, stores a pool in *pool, runs the package's
// tests and returns their exit code. Call it from TestMain: os.Exit(testdb.Run(m, &pool)).
func Run(m *testing.M, pool **pgxpool.Pool) int {
	ctx := context.Background()

	container, err := tcpostgres.Run(ctx, image,
		tcpostgres.WithDatabase("mockledger"),
		tcpostgres.WithUsername("mockledger"),
		tcpostgres.WithPassword("mockledger"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "start postgres container: %v\n", err)
		return 1
	}
	defer func() { _ = testcontainers.TerminateContainer(container) }()

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Fprintf(os.Stderr, "connection string: %v\n", err)
		return 1
	}

	// golang-migrate sends each file as one multi-statement Exec, so plpgsql bodies stay intact.
	mig, err := migrate.New("file://"+migrationsDir(), "pgx5://"+strings.TrimPrefix(dsn, "postgres://"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "init migrate: %v\n", err)
		return 1
	}
	if err := mig.Migrate(1); err != nil {
		fmt.Fprintf(os.Stderr, "apply 000001: %v\n", err)
		return 1
	}
	_, _ = mig.Close()

	p, err := pgxpool.New(ctx, dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open pool: %v\n", err)
		return 1
	}
	defer p.Close()
	*pool = p

	return m.Run()
}

func migrationsDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "migrations")
}
