package store

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/syashin90/ai-for-developers-project-386/internal/api"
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

func TestCreateAndArchiveEventType(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `TRUNCATE event_types CASCADE`); err != nil {
		t.Fatalf("truncate event types: %v", err)
	}

	description := "Подробный разбор"
	s := New(pool)

	created, err := s.CreateEventType(ctx, api.EventTypeCreate{
		Title:       "45-минутный звонок",
		Description: &description,
		DurationMin: 45,
	})
	if err != nil {
		t.Fatalf("create event type: %v", err)
	}
	if created.Id == "" || created.Title != "45-минутный звонок" || created.DurationMin != 45 {
		t.Fatalf("unexpected created event type: %+v", created)
	}
	if created.CreatedAt.Location() != time.UTC {
		t.Fatalf("createdAt location = %v, want UTC", created.CreatedAt.Location())
	}

	active, err := s.ListEventTypes(ctx, false)
	if err != nil {
		t.Fatalf("list active event types: %v", err)
	}
	if len(active) != 1 {
		t.Fatalf("active event types = %d, want 1", len(active))
	}

	if err := s.ArchiveEventType(ctx, created.Id); err != nil {
		t.Fatalf("archive event type: %v", err)
	}

	active, err = s.ListEventTypes(ctx, false)
	if err != nil {
		t.Fatalf("list active event types after archive: %v", err)
	}
	if len(active) != 0 {
		t.Fatalf("active event types after archive = %d, want 0", len(active))
	}

	all, err := s.ListEventTypes(ctx, true)
	if err != nil {
		t.Fatalf("list all event types: %v", err)
	}
	if len(all) != 1 || all[0].ArchivedAt == nil {
		t.Fatalf("all event types after archive = %+v, want one archived", all)
	}

	if err := s.ArchiveEventType(ctx, created.Id); err != nil {
		t.Fatalf("second archive should be idempotent: %v", err)
	}
	if err := s.ArchiveEventType(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("archive missing id error = %v, want ErrNotFound", err)
	}
}

func TestGetEventTypeAndConfirmedIntervals(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `TRUNCATE event_types CASCADE`); err != nil {
		t.Fatalf("truncate event types: %v", err)
	}

	s := New(pool)
	eventType, err := s.CreateEventType(ctx, api.EventTypeCreate{
		Title:       "30-минутный звонок",
		DurationMin: 30,
	})
	if err != nil {
		t.Fatalf("create event type: %v", err)
	}

	eventTypeID := uuid.MustParse(eventType.Id)
	confirmedID := uuid.New()
	cancelledID := uuid.New()

	if _, err := pool.Exec(ctx, `
		INSERT INTO bookings (id, event_type_id, guest_name, guest_email, start_at, end_at, status)
		VALUES
			($1, $2, 'Иван', 'ivan@example.com', $3, $4, 'confirmed'),
			($5, $2, 'Пётр', 'petr@example.com', $6, $7, 'cancelled')`,
		confirmedID, eventTypeID,
		time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 3, 10, 30, 0, 0, time.UTC),
		cancelledID,
		time.Date(2026, 12, 3, 11, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 3, 11, 30, 0, 0, time.UTC),
	); err != nil {
		t.Fatalf("insert bookings: %v", err)
	}

	got, err := s.GetEventType(ctx, eventType.Id)
	if err != nil {
		t.Fatalf("get event type: %v", err)
	}
	if got.Title != "30-минутный звонок" || got.DurationMin != 30 {
		t.Fatalf("unexpected event type: %+v", got)
	}

	intervals, err := s.ListConfirmedIntervals(ctx,
		time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("list intervals: %v", err)
	}
	if len(intervals) != 1 {
		t.Fatalf("intervals = %d, want 1 confirmed", len(intervals))
	}
	if intervals[0].Start.Hour() != 10 || intervals[0].End.Minute() != 30 {
		t.Fatalf("unexpected interval: %+v", intervals[0])
	}

	if err := s.ArchiveEventType(ctx, eventType.Id); err != nil {
		t.Fatalf("archive event type: %v", err)
	}
	if _, err := s.GetEventType(ctx, eventType.Id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("archived event type error = %v, want ErrNotFound", err)
	}
}

func TestCreateBookingConflictAndConcurrency(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `TRUNCATE event_types CASCADE`); err != nil {
		t.Fatalf("truncate event types: %v", err)
	}

	s := New(pool)
	eventType, err := s.CreateEventType(ctx, api.EventTypeCreate{
		Title:       "30-минутный звонок",
		DurationMin: 30,
	})
	if err != nil {
		t.Fatalf("create event type: %v", err)
	}

	firstStart := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	input := api.BookingCreate{
		EventTypeId: eventType.Id,
		StartAt:     firstStart,
		GuestName:   "Иван",
		GuestEmail:  "ivan@example.com",
	}

	created, err := s.CreateBooking(ctx, input)
	if err != nil {
		t.Fatalf("create first booking: %v", err)
	}
	if created.Status != "confirmed" || created.EventTypeTitle != "30-минутный звонок" {
		t.Fatalf("unexpected booking: %+v", created)
	}

	if _, err := s.CreateBooking(ctx, input); !errors.Is(err, ErrSlotTaken) {
		t.Fatalf("second booking error = %v, want ErrSlotTaken", err)
	}

	backToBack := input
	backToBack.StartAt = firstStart.Add(30 * time.Minute)
	if _, err := s.CreateBooking(ctx, backToBack); err != nil {
		t.Fatalf("back-to-back booking should succeed: %v", err)
	}

	if _, err := pool.Exec(ctx, `TRUNCATE bookings`); err != nil {
		t.Fatalf("truncate bookings: %v", err)
	}

	concurrentStart := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.CreateBooking(ctx, api.BookingCreate{
				EventTypeId: eventType.Id,
				StartAt:     concurrentStart,
				GuestName:   "Гость",
				GuestEmail:  "guest@example.com",
			})
			results <- err
		}()
	}
	wg.Wait()
	close(results)

	var successes, conflicts int
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrSlotTaken):
			conflicts++
		default:
			t.Fatalf("unexpected concurrent error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("concurrent results: successes=%d conflicts=%d, want 1/1", successes, conflicts)
	}

	if err := s.ArchiveEventType(ctx, eventType.Id); err != nil {
		t.Fatalf("archive event type: %v", err)
	}
	if _, err := s.CreateBooking(ctx, api.BookingCreate{
		EventTypeId: eventType.Id,
		StartAt:     time.Date(2026, 12, 3, 11, 0, 0, 0, time.UTC),
		GuestName:   "Гость",
		GuestEmail:  "guest@example.com",
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("archived event type booking error = %v, want ErrNotFound", err)
	}
}

func TestListUpcomingAndCancelBooking(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `TRUNCATE event_types CASCADE`); err != nil {
		t.Fatalf("truncate event types: %v", err)
	}

	s := New(pool)
	eventType, err := s.CreateEventType(ctx, api.EventTypeCreate{
		Title:       "30-минутный звонок",
		DurationMin: 30,
	})
	if err != nil {
		t.Fatalf("create event type: %v", err)
	}
	eventTypeID := uuid.MustParse(eventType.Id)

	firstID := uuid.New()
	secondID := uuid.New()
	cancelledID := uuid.New()
	pastID := uuid.New()

	if _, err := pool.Exec(ctx, `
		INSERT INTO bookings (id, event_type_id, guest_name, guest_email, start_at, end_at, status)
		VALUES
			($1, $2, 'Первый', 'first@example.com', '2026-12-04 09:00+00', '2026-12-04 09:30+00', 'confirmed'),
			($3, $2, 'Второй', 'second@example.com', '2026-12-04 10:00+00', '2026-12-04 10:30+00', 'confirmed'),
			($4, $2, 'Отменённый', 'cancelled@example.com', '2026-12-04 11:00+00', '2026-12-04 11:30+00', 'cancelled'),
			($5, $2, 'Прошлый', 'past@example.com', '2026-12-02 09:00+00', '2026-12-02 09:30+00', 'confirmed')`,
		firstID, eventTypeID, secondID, cancelledID, pastID,
	); err != nil {
		t.Fatalf("insert bookings: %v", err)
	}

	now := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	bookings, err := s.ListUpcomingBookings(ctx, now)
	if err != nil {
		t.Fatalf("list upcoming: %v", err)
	}
	if len(bookings) != 2 {
		t.Fatalf("upcoming bookings = %d, want 2", len(bookings))
	}
	if bookings[0].GuestName != "Первый" || bookings[1].GuestName != "Второй" {
		t.Fatalf("unexpected order: %+v", bookings)
	}

	intervals, err := s.ListConfirmedIntervals(ctx,
		time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 4, 9, 15, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("list intervals before cancel: %v", err)
	}
	if len(intervals) != 1 {
		t.Fatalf("intervals before cancel = %d, want 1", len(intervals))
	}

	if err := s.CancelBooking(ctx, firstID.String()); err != nil {
		t.Fatalf("cancel booking: %v", err)
	}
	if err := s.CancelBooking(ctx, firstID.String()); err != nil {
		t.Fatalf("second cancel should be idempotent: %v", err)
	}
	if err := s.CancelBooking(ctx, uuid.NewString()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cancel unknown error = %v, want ErrNotFound", err)
	}

	bookings, err = s.ListUpcomingBookings(ctx, now)
	if err != nil {
		t.Fatalf("list upcoming after cancel: %v", err)
	}
	if len(bookings) != 1 || bookings[0].GuestName != "Второй" {
		t.Fatalf("upcoming after cancel = %+v, want only Второй", bookings)
	}

	intervals, err = s.ListConfirmedIntervals(ctx,
		time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 4, 9, 15, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("list intervals after cancel: %v", err)
	}
	if len(intervals) != 0 {
		t.Fatalf("intervals after cancel = %d, want 0", len(intervals))
	}
}
