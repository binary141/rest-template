package db

import (
	"context"
	"embed"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/binary141/rest-template/logger"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// Connection pool defaults, used when the matching env var is unset.
const (
	defaultMaxOpenConns    = 25
	defaultMaxIdleConns    = 5
	defaultConnMaxLifetime = 30 * time.Minute
)

// migrationLockKey is the pg_advisory_lock key that serializes migrations across API
// instances. Any fixed value works, as long as every instance uses the same one.
const migrationLockKey int64 = 7261704

// DB is the shared connection pool. Connect sets it.
var DB *sqlx.DB

//go:embed migrations/*.sql
var migrations embed.FS

// poolSettings reads DB_MAX_OPEN_CONNS, DB_MAX_IDLE_CONNS, and DB_CONN_MAX_LIFETIME.
// Each API instance holds at most maxOpen connections.
func poolSettings() (int, int, time.Duration, error) {
	maxOpen := defaultMaxOpenConns
	if v := os.Getenv("DB_MAX_OPEN_CONNS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return 0, 0, 0, fmt.Errorf("DB_MAX_OPEN_CONNS must be an integer >= 1, got %q", v)
		}
		maxOpen = n
	}

	maxIdle := defaultMaxIdleConns
	if v := os.Getenv("DB_MAX_IDLE_CONNS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return 0, 0, 0, fmt.Errorf("DB_MAX_IDLE_CONNS must be an integer >= 0, got %q", v)
		}
		maxIdle = n
	}

	maxLifetime := defaultConnMaxLifetime
	if v := os.Getenv("DB_CONN_MAX_LIFETIME"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 {
			return 0, 0, 0, fmt.Errorf("DB_CONN_MAX_LIFETIME must be a duration >= 0 such as 30m, got %q", v)
		}
		maxLifetime = d
	}
	return maxOpen, maxIdle, maxLifetime, nil
}

func Connect() error {
	maxOpen, maxIdle, maxLifetime, err := poolSettings()
	if err != nil {
		return err
	}

	host := getEnv("POSTGRES_HOST", "db")
	port := getEnv("POSTGRES_PORT", "5432")
	user := getEnv("POSTGRES_USER", "dev")
	password := getEnv("POSTGRES_PASSWORD", "secret")
	dbname := getEnv("POSTGRES_DB", "app")
	sslmode := getEnv("POSTGRES_SSLMODE", "disable")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode,
	)

	DB, err = sqlx.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("db: open: %w", err)
	}

	DB.SetMaxOpenConns(maxOpen)
	DB.SetMaxIdleConns(maxIdle)
	DB.SetConnMaxLifetime(maxLifetime)

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("db: ping: %w", err)
	}

	logger.Info("connected to database")
	return nil
}

// RunMigrations applies, in filename order, each embedded migration not yet recorded in
// schema_migrations. An advisory lock makes instances that start together take turns, so
// each migration runs once.
func RunMigrations(ctx context.Context) error {
	// The advisory lock belongs to one session, so every statement runs on this connection.
	// Using the pool here would deadlock when DB_MAX_OPEN_CONNS is 1.
	conn, err := DB.Connx(ctx)
	if err != nil {
		return fmt.Errorf("get migration connection: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			logger.Warnf("release migration connection: %v", err)
		}
	}()

	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, migrationLockKey); err != nil {
		return fmt.Errorf("acquire migration lock: %w", err)
	}
	defer func() {
		if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_unlock($1)`, migrationLockKey); err != nil {
			logger.Warnf("release migration lock: %v", err)
		}
	}()

	if _, err := conn.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	files := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, file := range files {
		applied, err := migrationApplied(ctx, conn, file)
		if err != nil {
			return err
		}
		if applied {
			continue
		}
		if err := applyMigration(ctx, conn, file); err != nil {
			return err
		}
		logger.Infof("applied migration: %s", file)
	}

	return nil
}

func migrationApplied(ctx context.Context, conn *sqlx.Conn, file string) (bool, error) {
	var count int
	if err := conn.GetContext(ctx, &count, "SELECT COUNT(*) FROM schema_migrations WHERE version = $1", file); err != nil {
		return false, fmt.Errorf("check migration %s: %w", file, err)
	}
	return count > 0, nil
}

// applyMigration runs one migration and records it in the same transaction, so a failed
// migration leaves no record and runs again on the next start.
func applyMigration(ctx context.Context, conn *sqlx.Conn, file string) error {
	content, err := migrations.ReadFile("migrations/" + file)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", file, err)
	}

	tx, err := conn.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx for %s: %w", file, err)
	}
	if _, err := tx.ExecContext(ctx, string(content)); err != nil {
		return rollback(tx, fmt.Errorf("exec migration %s: %w", file, err))
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", file); err != nil {
		return rollback(tx, fmt.Errorf("record migration %s: %w", file, err))
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %s: %w", file, err)
	}
	return nil
}

// rollback undoes tx and returns cause. If the rollback fails too, that error is added.
func rollback(tx *sqlx.Tx, cause error) error {
	if err := tx.Rollback(); err != nil {
		return fmt.Errorf("%w. rollback: %w", cause, err)
	}
	return cause
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
