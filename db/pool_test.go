package db

import (
	"testing"
	"time"
)

func TestPoolSettingsDefaults(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "")
	t.Setenv("DB_MAX_IDLE_CONNS", "")
	t.Setenv("DB_CONN_MAX_LIFETIME", "")

	open, idle, life, err := poolSettings()
	if err != nil {
		t.Fatal(err)
	}
	if open != defaultMaxOpenConns || idle != defaultMaxIdleConns || life != defaultConnMaxLifetime {
		t.Fatalf("defaults = %d, %d, %v", open, idle, life)
	}
}

func TestPoolSettingsFromEnv(t *testing.T) {
	t.Setenv("DB_MAX_OPEN_CONNS", "50")
	t.Setenv("DB_MAX_IDLE_CONNS", "0")
	t.Setenv("DB_CONN_MAX_LIFETIME", "1h")

	open, idle, life, err := poolSettings()
	if err != nil {
		t.Fatal(err)
	}
	if open != 50 || idle != 0 || life != time.Hour {
		t.Fatalf("got %d, %d, %v", open, idle, life)
	}
}

func TestPoolSettingsRejectsInvalid(t *testing.T) {
	cases := map[string][2]string{
		"DB_MAX_OPEN_CONNS":    {"DB_MAX_OPEN_CONNS", "0"},
		"DB_MAX_IDLE_CONNS":    {"DB_MAX_IDLE_CONNS", "-1"},
		"DB_CONN_MAX_LIFETIME": {"DB_CONN_MAX_LIFETIME", "soon"},
	}
	for name, kv := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv("DB_MAX_OPEN_CONNS", "")
			t.Setenv("DB_MAX_IDLE_CONNS", "")
			t.Setenv("DB_CONN_MAX_LIFETIME", "")
			t.Setenv(kv[0], kv[1])

			if _, _, _, err := poolSettings(); err == nil {
				t.Fatalf("%s=%s accepted, want error", kv[0], kv[1])
			}
		})
	}
}
