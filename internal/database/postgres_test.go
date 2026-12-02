package database_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Neetparty/All-The-Go/internal/config"
	"github.com/Neetparty/All-The-Go/internal/database"
)

func TestOpenRejectsInvalidConfig(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  config.Database
	}{
		{"missing URL", config.Database{StartupTimeout: time.Second}},
		{"missing timeout", config.Database{URL: "postgres://localhost/app"}},
		{"invalid URL", config.Database{URL: "postgres://user:private-password@localhost:bad/app", StartupTimeout: time.Second}},
		{"invalid pool", config.Database{URL: "postgres://localhost/app?pool_max_conns=2&pool_min_conns=3", StartupTimeout: time.Second}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pool, err := database.Open(context.Background(), tc.cfg)
			if pool != nil {
				pool.Close()
				t.Fatal("invalid config returned a pool")
			}
			if err == nil || strings.Contains(err.Error(), "private-password") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestOpenHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	pool, err := database.Open(ctx, config.Database{
		URL:            "postgres://postgres:placeholder@127.0.0.1:1/test?sslmode=disable",
		StartupTimeout: time.Second,
	})
	if pool != nil {
		pool.Close()
		t.Fatal("canceled startup returned a pool")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled connection, got %v", err)
	}
}

// TestOpenPostgreSQL ตรวจ connection จริงเมื่อระบุฐานทดสอบ โดยไม่สร้างหรือแก้ไข schema
func TestOpenPostgreSQL(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run the PostgreSQL integration test")
	}
	pool, err := database.Open(context.Background(), config.Database{URL: url, StartupTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var result int
	if err := pool.QueryRow(ctx, "SELECT 1").Scan(&result); err != nil || result != 1 {
		t.Fatalf("SELECT 1 result=%d error=%v", result, err)
	}
}
