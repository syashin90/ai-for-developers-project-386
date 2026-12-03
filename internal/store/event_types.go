package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/syashin90/ai-for-developers-project-386/internal/api"
	"github.com/syashin90/ai-for-developers-project-386/internal/booking"
)

// ErrNotFound is returned when a requested entity does not exist.
var ErrNotFound = errors.New("not found")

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

// CreateEventType inserts a new event type and returns the stored record.
func (s *Store) CreateEventType(ctx context.Context, input api.EventTypeCreate) (api.EventType, error) {
	description := ""
	if input.Description != nil {
		description = *input.Description
	}

	var (
		id          uuid.UUID
		title       string
		storedDesc  string
		durationMin int32
		archivedAt  *time.Time
		createdAt   time.Time
	)
	err := s.pool.QueryRow(ctx, `
		INSERT INTO event_types (id, title, description, duration_min)
		VALUES ($1, $2, $3, $4)
		RETURNING id, title, description, duration_min, archived_at, created_at`,
		uuid.New(), input.Title, description, input.DurationMin,
	).Scan(&id, &title, &storedDesc, &durationMin, &archivedAt, &createdAt)
	if err != nil {
		return api.EventType{}, fmt.Errorf("insert event type: %w", err)
	}

	return api.EventType{
		Id:          id.String(),
		Title:       title,
		Description: storedDesc,
		DurationMin: durationMin,
		ArchivedAt:  utcPtr(archivedAt),
		CreatedAt:   createdAt.UTC(),
	}, nil
}

// ArchiveEventType hides an event type from guests. It is idempotent.
func (s *Store) ArchiveEventType(ctx context.Context, id string) error {
	eventTypeID, err := uuid.Parse(id)
	if err != nil {
		return ErrNotFound
	}

	commandTag, err := s.pool.Exec(ctx, `
		UPDATE event_types
		SET archived_at = COALESCE(archived_at, now())
		WHERE id = $1`, eventTypeID)
	if err != nil {
		return fmt.Errorf("archive event type: %w", err)
	}
	if commandTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetEventType returns an active event type by id.
func (s *Store) GetEventType(ctx context.Context, id string) (api.EventType, error) {
	eventTypeID, err := uuid.Parse(id)
	if err != nil {
		return api.EventType{}, ErrNotFound
	}

	var (
		storedID    uuid.UUID
		title       string
		description string
		durationMin int32
		archivedAt  *time.Time
		createdAt   time.Time
	)
	err = s.pool.QueryRow(ctx, `
		SELECT id, title, description, duration_min, archived_at, created_at
		FROM event_types
		WHERE id = $1 AND archived_at IS NULL`, eventTypeID,
	).Scan(&storedID, &title, &description, &durationMin, &archivedAt, &createdAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.EventType{}, ErrNotFound
	}
	if err != nil {
		return api.EventType{}, fmt.Errorf("get event type: %w", err)
	}

	return api.EventType{
		Id:          storedID.String(),
		Title:       title,
		Description: description,
		DurationMin: durationMin,
		ArchivedAt:  utcPtr(archivedAt),
		CreatedAt:   createdAt.UTC(),
	}, nil
}

// ListConfirmedIntervals returns confirmed bookings overlapping [from, to).
func (s *Store) ListConfirmedIntervals(ctx context.Context, from, to time.Time) ([]booking.Interval, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT start_at, end_at
		FROM bookings
		WHERE status = 'confirmed'
		  AND start_at < $2
		  AND end_at > $1
		ORDER BY start_at`, from.UTC(), to.UTC())
	if err != nil {
		return nil, fmt.Errorf("query confirmed intervals: %w", err)
	}
	defer rows.Close()

	intervals := make([]booking.Interval, 0)
	for rows.Next() {
		var start, end time.Time
		if err := rows.Scan(&start, &end); err != nil {
			return nil, fmt.Errorf("scan confirmed interval: %w", err)
		}
		intervals = append(intervals, booking.Interval{Start: start.UTC(), End: end.UTC()})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate confirmed intervals: %w", err)
	}
	return intervals, nil
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	utc := t.UTC()
	return &utc
}
