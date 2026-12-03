package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/syashin90/ai-for-developers-project-386/internal/config"
	"github.com/syashin90/ai-for-developers-project-386/internal/db"
	"github.com/syashin90/ai-for-developers-project-386/internal/health"
	"github.com/syashin90/ai-for-developers-project-386/internal/server"
	"github.com/syashin90/ai-for-developers-project-386/internal/store"
)

type unavailablePinger struct{}

func (unavailablePinger) Ping(context.Context) error {
	return errors.New("database unavailable")
}

func main() {
	if err := run(); err != nil {
		slog.Error("application stopped with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()

	var (
		pool *pgxpool.Pool
		err  error
	)
	if cfg.AutoMigrate {
		if err := db.Migrate(ctx, cfg.DatabaseURL); err != nil {
			slog.Warn("database migration failed; starting without database", "error", err)
		} else {
			pool, err = db.Open(ctx, cfg.DatabaseURL)
			if err != nil {
				slog.Warn("database unavailable; starting without database", "error", err)
			}
		}
	} else {
		pool, err = db.Open(ctx, cfg.DatabaseURL)
		if err != nil {
			slog.Warn("database unavailable; starting without database", "error", err)
		}
	}
	if pool != nil {
		defer pool.Close()
	}

	var pinger health.Pinger = unavailablePinger{}
	if pool != nil {
		pinger = pool
	}

	app, err := server.New(health.New(pinger, cfg.HealthTimeout), store.New(pool))
	if err != nil {
		return err
	}

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server started", "port", cfg.Port)
		errCh <- httpServer.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
