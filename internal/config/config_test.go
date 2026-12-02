package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Neetparty/All-The-Go/internal/config"
)

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		name    string
		url     string
		timeout string
		want    time.Duration
		wantErr string
	}{
		{"valid", "postgres://user:secret@localhost/app", "5s", 5 * time.Second, ""},
		{"custom timeout", "postgres://user:secret@localhost/app", "250ms", 250 * time.Millisecond, ""},
		{"missing URL", "  ", "5s", 0, "DATABASE_URL"},
		{"invalid duration", "postgres://user:secret@localhost/app", "bad", 0, "DB_STARTUP_TIMEOUT"},
		{"empty duration", "postgres://user:secret@localhost/app", "", 0, "DB_STARTUP_TIMEOUT"},
		{"zero duration", "postgres://user:secret@localhost/app", "0s", 0, "DB_STARTUP_TIMEOUT"},
		{"negative duration", "postgres://user:secret@localhost/app", "-1s", 0, "DB_STARTUP_TIMEOUT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", tc.url)
			t.Setenv("DB_STARTUP_TIMEOUT", tc.timeout)
			cfg, err := config.Load()
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) || strings.Contains(err.Error(), "secret") {
					t.Fatalf("unexpected config error: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Database.URL != tc.url || cfg.Database.StartupTimeout != tc.want {
				t.Fatal("loaded config does not match environment")
			}
		})
	}
}
