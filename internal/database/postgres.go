package database

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Neetparty/All-The-Go/internal/config"
)

// Open สร้าง pool เดียวต่อ process และตรวจ connection จริงก่อนให้ server เริ่มรับงาน
func Open(ctx context.Context, cfg config.Database) (*pgxpool.Pool, error) {
	if strings.TrimSpace(cfg.URL) == "" || cfg.StartupTimeout <= 0 {
		return nil, errors.New("PostgreSQL URL and positive startup timeout are required")
	}
	poolConfig, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		// ParseConfig error อาจมี connection string จึงไม่ส่ง error ต้นทางไปยัง log
		return nil, errors.New("invalid DATABASE_URL or pgx pool settings")
	}
	if poolConfig.MaxConns < 1 || poolConfig.MinConns < 0 || poolConfig.MinConns > poolConfig.MaxConns || poolConfig.MaxConnLifetime <= 0 || poolConfig.MaxConnIdleTime <= 0 {
		return nil, errors.New("invalid PostgreSQL pool limits or connection lifetimes")
	}
	startup, cancel := context.WithTimeout(ctx, cfg.StartupTimeout)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(startup, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	// pgxpool สร้าง pool แบบ lazy จึงต้อง Ping เพื่อยืนยันว่าเชื่อมต่อได้จริง
	if err := pool.Ping(startup); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect PostgreSQL: %w", err)
	}
	return pool, nil
}
