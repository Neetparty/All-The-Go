package config

import (
	"errors"
	"os"
	"strings"
	"time"
)

// Database เก็บค่าที่ใช้เปิด PostgreSQL pool; ไม่ควรบันทึก URL ลง log เพราะมี password
type Database struct {
	URL            string
	StartupTimeout time.Duration
}

type Config struct {
	Database Database
}

// Load อ่าน environment โดยไม่ผูกการโหลด config กับการเชื่อมต่อฐานข้อมูล
func Load() (Config, error) {
	cfg := Config{Database: Database{
		URL:            strings.TrimSpace(os.Getenv("DATABASE_URL")),
		StartupTimeout: 5 * time.Second,
	}}
	if cfg.Database.URL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if value, ok := os.LookupEnv("DB_STARTUP_TIMEOUT"); ok {
		timeout, err := time.ParseDuration(value)
		if err != nil || timeout <= 0 {
			return Config{}, errors.New("DB_STARTUP_TIMEOUT must be a positive duration, e.g. 5s")
		}
		cfg.Database.StartupTimeout = timeout
	}
	return cfg, nil
}
