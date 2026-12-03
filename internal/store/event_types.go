package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/syashin90/ai-for-developers-project-386/internal/api"
)

// Store provides persistence for the calendar domain.
type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// ListEventTypes returns event types ordered by creation time.
// Archived types are included only when includeArchived is true.
func (s *Store) ListEventTypes(ctx context.Context, includeArchived bool) ([]api.EventType, error) {
	query := `
		SELECT id, title, description, duration_min, archived_at, created_at
		FROM event_types`
	if !includeArchived {
		query += ` WHERE archived_at IS NULL`
	}
	query += ` ORDER BY created_at, title`

	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query event types: %w", err)
	}
	defer rows.Close()

	items := make([]api.EventType, 0)
	for rows.Next() {
		var (
			id          uuid.UUID
			title       string
			description string
			durationMin int32
			archivedAt  *time.Time
			createdAt   time.Time
		)
		if err := rows.Scan(&id, &title, &description, &durationMin, &archivedAt, &createdAt); err != nil {
			return nil, fmt.Errorf("scan event type: %w", err)
		}
		items = append(items, api.EventType{
			Id:          id.String(),
			Title:       title,
			Description: description,
			DurationMin: durationMin,
			ArchivedAt:  utcPtr(archivedAt),
			CreatedAt:   createdAt.UTC(),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate event types: %w", err)
	}
	return items, nil
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	utc := t.UTC()
	return &utc
}
