// Command server starts the Kalaha HTTP and WebSocket backend.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kalaha/backend/internal/api"
	"github.com/kalaha/backend/internal/config"
	"github.com/kalaha/backend/internal/store"
)

func main() {
	cfg := config.Load()

	st := newStore(cfg.DatabaseURL)
	defer st.Close()

	srv := api.NewServer(st, cfg.CORSOrigins)
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("kalaha backend listening on :%s", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

// newStore connects to Postgres when DATABASE_URL is set, otherwise falls back
// to an in-memory store so the service runs with zero configuration.
func newStore(databaseURL string) store.Store {
	if databaseURL == "" {
		log.Println("DATABASE_URL not set; using in-memory store")
		return store.NewMemory()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pg, err := store.NewPostgres(ctx, databaseURL)
	if err != nil {
		log.Printf("postgres unavailable (%v); using in-memory store", err)
		return store.NewMemory()
	}
	log.Println("connected to postgres")
	return pg
}
