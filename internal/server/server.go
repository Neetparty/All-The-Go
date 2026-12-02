package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Neetparty/All-The-Go/internal/config"
	"github.com/Neetparty/All-The-Go/internal/database"
	"github.com/Neetparty/All-The-Go/internal/router"
)

// Run กำหนด lifecycle และ timeouts ของ API server ไว้ในจุดเดียว
func Run(addr string, dbConfig config.Database) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := database.Open(ctx, dbConfig)
	if err != nil {
		return err
	}
	defer pool.Close()
	log.Print("PostgreSQL connection pool ready")
	server := &http.Server{
		Addr:              addr,
		Handler:           router.New(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	done := make(chan error, 1)
	go func() {
		log.Printf("All-The-Go API: http://%s", addr)
		done <- server.ListenAndServe()
	}()
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		// สัญญาณครั้งถัดไปหยุดโปรแกรมได้ หาก graceful shutdown ใช้เวลานาน
		stop()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			return errors.Join(err, server.Close())
		}
		return nil
	}
}
