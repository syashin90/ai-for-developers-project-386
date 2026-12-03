package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/google/uuid"

	"github.com/syashin90/ai-for-developers-project-386/internal/config"
	"github.com/syashin90/ai-for-developers-project-386/internal/db"
)

func main() {
	if err := run(); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()
	ctx := context.Background()

	if cfg.AutoMigrate {
		if err := db.Migrate(ctx, cfg.DatabaseURL); err != nil {
			return err
		}
	}

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	id := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	_, err = pool.Exec(ctx, `
		INSERT INTO event_types (id, title, description, duration_min)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO NOTHING`,
		id,
		"30-минутный звонок",
		"Короткая встреча, чтобы обсудить задачу.",
		int32(30),
	)
	if err != nil {
		return fmt.Errorf("insert demo event type: %w", err)
	}

	slog.Info("seed complete", "event_type_id", id)
	return nil
}
