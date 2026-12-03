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

// ErrSlotTaken is returned when a confirmed booking overlaps the requested slot.
var ErrSlotTaken = errors.New("slot taken")

const bookingLockKey int64 = 42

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

// CreateBooking inserts a confirmed booking under a global advisory lock.
// It returns ErrSlotTaken when another confirmed booking overlaps the slot.
func (s *Store) CreateBooking(ctx context.Context, input api.BookingCreate) (api.Booking, error) {
	eventTypeID, err := uuid.Parse(input.EventTypeId)
	if err != nil {
		return api.Booking{}, ErrNotFound
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return api.Booking{}, fmt.Errorf("begin booking transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, bookingLockKey); err != nil {
		return api.Booking{}, fmt.Errorf("acquire booking lock: %w", err)
	}

	var (
		eventTypeTitle string
		durationMin    int32
	)
	err = tx.QueryRow(ctx, `
		SELECT title, duration_min
		FROM event_types
		WHERE id = $1 AND archived_at IS NULL`, eventTypeID,
	).Scan(&eventTypeTitle, &durationMin)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Booking{}, ErrNotFound
	}
	if err != nil {
		return api.Booking{}, fmt.Errorf("get event type for booking: %w", err)
	}

	startAt := input.StartAt.UTC()
	endAt := startAt.Add(time.Duration(durationMin) * time.Minute)

	var overlaps bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM bookings
			WHERE status = 'confirmed'
			  AND start_at < $2
			  AND end_at > $1
		)`, startAt, endAt,
	).Scan(&overlaps)
	if err != nil {
		return api.Booking{}, fmt.Errorf("check booking overlap: %w", err)
	}
	if overlaps {
		return api.Booking{}, ErrSlotTaken
	}

	bookingID := uuid.New()
	var createdAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO bookings (id, event_type_id, guest_name, guest_email, comment, start_at, end_at, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'confirmed')
		RETURNING created_at`,
		bookingID, eventTypeID, input.GuestName, input.GuestEmail, input.Comment, startAt, endAt,
	).Scan(&createdAt)
	if err != nil {
		return api.Booking{}, fmt.Errorf("insert booking: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return api.Booking{}, fmt.Errorf("commit booking: %w", err)
	}

	return api.Booking{
		Id:             bookingID.String(),
		EventTypeId:    eventTypeID.String(),
		EventTypeTitle: eventTypeTitle,
		GuestName:      input.GuestName,
		GuestEmail:     input.GuestEmail,
		Comment:        input.Comment,
		StartAt:        startAt,
		EndAt:          endAt,
		Status:         "confirmed",
		CreatedAt:      createdAt.UTC(),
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

// ListUpcomingBookings returns confirmed bookings starting at or after now.
func (s *Store) ListUpcomingBookings(ctx context.Context, now time.Time) ([]api.Booking, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT b.id, b.event_type_id, et.title, b.guest_name, b.guest_email,
		       b.comment, b.start_at, b.end_at, b.status, b.created_at
		FROM bookings b
		JOIN event_types et ON et.id = b.event_type_id
		WHERE b.status = 'confirmed'
		  AND b.start_at >= $1
		ORDER BY b.start_at, b.created_at`, now.UTC())
	if err != nil {
		return nil, fmt.Errorf("query upcoming bookings: %w", err)
	}
	defer rows.Close()

	bookings := make([]api.Booking, 0)
	for rows.Next() {
		var (
			id          uuid.UUID
			eventTypeID uuid.UUID
			eventTitle  string
			guestName   string
			guestEmail  string
			comment     *string
			startAt     time.Time
			endAt       time.Time
			status      string
			createdAt   time.Time
		)
		if err := rows.Scan(&id, &eventTypeID, &eventTitle, &guestName, &guestEmail, &comment, &startAt, &endAt, &status, &createdAt); err != nil {
			return nil, fmt.Errorf("scan upcoming booking: %w", err)
		}
		bookings = append(bookings, api.Booking{
			Id:             id.String(),
			EventTypeId:    eventTypeID.String(),
			EventTypeTitle: eventTitle,
			GuestName:      guestName,
			GuestEmail:     guestEmail,
			Comment:        comment,
			StartAt:        startAt.UTC(),
			EndAt:          endAt.UTC(),
			Status:         status,
			CreatedAt:      createdAt.UTC(),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate upcoming bookings: %w", err)
	}
	return bookings, nil
}

// CancelBooking marks a booking as cancelled. It is idempotent.
func (s *Store) CancelBooking(ctx context.Context, id string) error {
	bookingID, err := uuid.Parse(id)
	if err != nil {
		return ErrNotFound
	}

	commandTag, err := s.pool.Exec(ctx, `
		UPDATE bookings
		SET status = 'cancelled'
		WHERE id = $1`, bookingID)
	if err != nil {
		return fmt.Errorf("cancel booking: %w", err)
	}
	if commandTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
