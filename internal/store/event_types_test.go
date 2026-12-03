package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/syashin90/ai-for-developers-project-386/internal/db"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	if err := db.Migrate(ctx, databaseURL); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	pool, err := db.Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestListEventTypes(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `TRUNCATE event_types CASCADE`); err != nil {
		t.Fatalf("truncate event types: %v", err)
	}

	activeID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	archivedID := uuid.MustParse("22222222-2222-4222-8222-222222222222")

	if _, err := pool.Exec(ctx, `
		INSERT INTO event_types (id, title, description, duration_min)
		VALUES ($1, $2, $3, $4)`,
		activeID, "Активный тип", "Описание", 30,
	); err != nil {
		t.Fatalf("insert active event type: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO event_types (id, title, description, duration_min, archived_at)
		VALUES ($1, $2, $3, $4, now())`,
		archivedID, "Архивный тип", "Описание", 60,
	); err != nil {
		t.Fatalf("insert archived event type: %v", err)
	}

	s := New(pool)

	active, err := s.ListEventTypes(ctx, false)
	if err != nil {
		t.Fatalf("list active event types: %v", err)
	}
	if len(active) != 1 || active[0].Title != "Активный тип" {
		t.Fatalf("active event types = %+v, want only the active type", active)
	}
	if active[0].CreatedAt.Location() != time.UTC {
		t.Fatalf("createdAt location = %v, want UTC", active[0].CreatedAt.Location())
	}

	all, err := s.ListEventTypes(ctx, true)
	if err != nil {
		t.Fatalf("list all event types: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("all event types = %d, want 2", len(all))
	}
}
