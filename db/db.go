package db

import (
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

//go:embed migrations/*.sql
var migrations embed.FS

var DB *sqlx.DB

// poolSettings reads DB_MAX_OPEN_CONNS, DB_MAX_IDLE_CONNS, and DB_CONN_MAX_LIFETIME.
// Each API instance holds at most maxOpen connections.
func poolSettings() (maxOpen, maxIdle int, maxLifetime time.Duration, err error) {
	maxOpen = defaultMaxOpenConns
	if v := os.Getenv("DB_MAX_OPEN_CONNS"); v != "" {
		if maxOpen, err = strconv.Atoi(v); err != nil || maxOpen < 1 {
			return 0, 0, 0, fmt.Errorf("DB_MAX_OPEN_CONNS must be an integer >= 1, got %q", v)
		}
	}

	maxIdle = defaultMaxIdleConns
	if v := os.Getenv("DB_MAX_IDLE_CONNS"); v != "" {
		if maxIdle, err = strconv.Atoi(v); err != nil || maxIdle < 0 {
			return 0, 0, 0, fmt.Errorf("DB_MAX_IDLE_CONNS must be an integer >= 0, got %q", v)
		}
	}

	maxLifetime = defaultConnMaxLifetime
	if v := os.Getenv("DB_CONN_MAX_LIFETIME"); v != "" {
		if maxLifetime, err = time.ParseDuration(v); err != nil || maxLifetime < 0 {
			return 0, 0, 0, fmt.Errorf("DB_CONN_MAX_LIFETIME must be a duration >= 0 such as 30m, got %q", v)
		}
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

func RunMigrations() error {
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, file := range files {
		var count int
		if err := DB.Get(&count, "SELECT COUNT(*) FROM schema_migrations WHERE version = $1", file); err != nil {
			return fmt.Errorf("check migration %s: %w", file, err)
		}
		if count > 0 {
			continue
		}

		content, err := migrations.ReadFile("migrations/" + file)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", file, err)
		}

		tx, err := DB.Beginx()
		if err != nil {
			return fmt.Errorf("begin tx for %s: %w", file, err)
		}
		if _, err := tx.Exec(string(content)); err != nil {
			if rollErr := tx.Rollback(); rollErr != nil {
				return fmt.Errorf("exec migration %s: %w. rollback migration: %w", file, err, rollErr)
			}
			return fmt.Errorf("exec migration %s: %w", file, err)
		}
		if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", file); err != nil {
			if rollErr := tx.Rollback(); rollErr != nil {
				return fmt.Errorf("record migration %s: %w. rollback migration: %w", file, err, rollErr)
			}
			return fmt.Errorf("record migration %s: %w", file, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", file, err)
		}

		logger.Infof("applied migration: %s", file)
	}

	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
