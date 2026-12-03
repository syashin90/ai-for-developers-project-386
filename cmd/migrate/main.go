package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/syashin90/ai-for-developers-project-386/internal/config"
	"github.com/syashin90/ai-for-developers-project-386/internal/db"
)

func main() {
	cfg := config.Load()
	if err := db.Migrate(context.Background(), cfg.DatabaseURL); err != nil {
		slog.Error("migrations failed", "error", err)
		os.Exit(1)
	}
	slog.Info("migrations applied")
}
