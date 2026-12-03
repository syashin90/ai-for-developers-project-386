package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/syashin90/ai-for-developers-project-386/internal/api"
	"github.com/syashin90/ai-for-developers-project-386/internal/db"
	"github.com/syashin90/ai-for-developers-project-386/internal/health"
	"github.com/syashin90/ai-for-developers-project-386/internal/store"
)

func integrationServer(t *testing.T) (*httptest.Server, *pgxpool.Pool) {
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

	if _, err := pool.Exec(ctx, `TRUNCATE event_types CASCADE`); err != nil {
		t.Fatalf("truncate event types: %v", err)
	}

	app, err := New(health.New(pool, time.Second), store.New(pool))
	if err != nil {
		t.Fatalf("create server: %v", err)
	}
	app.now = func() time.Time {
		return time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	}

	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	return srv, pool
}

func postJSON(t *testing.T, url, body string) (int, []byte) {
	t.Helper()

	res, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	defer res.Body.Close()

	responseBody, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	return res.StatusCode, responseBody
}

func TestAPIBookingFlowWithPostgres(t *testing.T) {
	srv, _ := integrationServer(t)

	status, body := postJSON(t, srv.URL+"/api/event-types", `{"title":"30-минутный звонок","durationMin":30}`)
	if status != http.StatusCreated {
		t.Fatalf("create event type status = %d, want 201", status)
	}
	var eventType api.EventType
	if err := json.Unmarshal(body, &eventType); err != nil {
		t.Fatalf("decode event type: %v", err)
	}

	status, body = postJSON(t, srv.URL+"/api/bookings", `{
		"eventTypeId": "`+eventType.Id+`",
		"startAt": "2026-12-03T09:00:00Z",
		"guestName": "Иван",
		"guestEmail": "ivan@example.com"
	}`)
	if status != http.StatusCreated {
		t.Fatalf("create booking status = %d, want 201", status)
	}
	var booking api.Booking
	if err := json.Unmarshal(body, &booking); err != nil {
		t.Fatalf("decode booking: %v", err)
	}
	if booking.GuestName != "Иван" || booking.Status != api.Confirmed {
		t.Fatalf("unexpected booking: %+v", booking)
	}

	status, body = postJSON(t, srv.URL+"/api/bookings", `{
		"eventTypeId": "`+eventType.Id+`",
		"startAt": "2026-12-03T09:00:00Z",
		"guestName": "Пётр",
		"guestEmail": "petr@example.com"
	}`)
	if status != http.StatusConflict {
		t.Fatalf("duplicate booking status = %d, want 409", status)
	}
	if !bytes.Contains(body, []byte(`"slot_taken"`)) {
		t.Fatalf("duplicate booking body = %s", body)
	}

	status, bodyText := getPage(t, srv.URL+"/api/bookings")
	if status != http.StatusOK {
		t.Fatalf("list bookings status = %d, want 200", status)
	}
	var bookings []api.Booking
	if err := json.Unmarshal([]byte(bodyText), &bookings); err != nil {
		t.Fatalf("decode bookings: %v", err)
	}
	if len(bookings) != 1 || bookings[0].GuestName != "Иван" {
		t.Fatalf("bookings = %+v, want one booking", bookings)
	}

	req, err := http.NewRequest(http.MethodDelete, srv.URL+"/api/bookings/"+booking.Id, nil)
	if err != nil {
		t.Fatalf("create delete request: %v", err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("cancel booking: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("cancel status = %d, want 204", res.StatusCode)
	}

	status, availabilityText := getPage(t, srv.URL+"/api/event-types/"+eventType.Id+"/availability")
	if status != http.StatusOK {
		t.Fatalf("availability status = %d, want 200", status)
	}
	var availability api.Availability
	if err := json.Unmarshal([]byte(availabilityText), &availability); err != nil {
		t.Fatalf("decode availability: %v", err)
	}
	found := false
	for _, day := range availability.Days {
		for _, slot := range day.Slots {
			if slot.StartAt.Format(time.RFC3339) == "2026-12-03T09:00:00Z" {
				found = true
				if !slot.Available {
					t.Fatal("cancelled booking should free the slot")
				}
			}
		}
	}
	if !found {
		t.Fatal("expected the 09:00 slot in availability")
	}
}

func TestAPIConcurrentBookingWithPostgres(t *testing.T) {
	srv, pool := integrationServer(t)

	status, body := postJSON(t, srv.URL+"/api/event-types", `{"title":"30-минутный звонок","durationMin":30}`)
	if status != http.StatusCreated {
		t.Fatalf("create event type status = %d, want 201", status)
	}
	var eventType api.EventType
	if err := json.Unmarshal(body, &eventType); err != nil {
		t.Fatalf("decode event type: %v", err)
	}
	if _, err := pool.Exec(context.Background(), `TRUNCATE bookings`); err != nil {
		t.Fatalf("truncate bookings: %v", err)
	}

	bookingBody := `{
		"eventTypeId": "` + eventType.Id + `",
		"startAt": "2026-12-03T10:00:00Z",
		"guestName": "Гость",
		"guestEmail": "guest@example.com"
	}`

	statuses := make(chan int, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := http.Post(srv.URL+"/api/bookings", "application/json", strings.NewReader(bookingBody))
			if err != nil {
				statuses <- 0
				return
			}
			defer res.Body.Close()
			statuses <- res.StatusCode
		}()
	}
	wg.Wait()
	close(statuses)

	var created, conflicts int
	for status := range statuses {
		switch status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			conflicts++
		default:
			t.Fatalf("unexpected status: %d", status)
		}
	}
	if created != 1 || conflicts != 1 {
		t.Fatalf("concurrent results: created=%d conflicts=%d, want 1/1", created, conflicts)
	}
}

func TestAPIPartialOverlapDifferentDurations(t *testing.T) {
	srv, _ := integrationServer(t)

	createType := func(title string, duration int) api.EventType {
		t.Helper()
		status, body := postJSON(t, srv.URL+"/api/event-types", fmt.Sprintf(`{"title":%q,"durationMin":%d}`, title, duration))
		if status != http.StatusCreated {
			t.Fatalf("create event type %q status = %d, want 201", title, status)
		}
		var eventType api.EventType
		if err := json.Unmarshal(body, &eventType); err != nil {
			t.Fatalf("decode event type: %v", err)
		}
		return eventType
	}

	longType := createType("60 минут", 60)
	shortType := createType("30 минут", 30)

	book := func(eventTypeID, startAt string) int {
		t.Helper()
		status, _ := postJSON(t, srv.URL+"/api/bookings", fmt.Sprintf(`{
			"eventTypeId": %q,
			"startAt": %q,
			"guestName": "Гость",
			"guestEmail": "guest@example.com"
		}`, eventTypeID, startAt))
		return status
	}

	if status := book(longType.Id, "2026-12-03T10:00:00Z"); status != http.StatusCreated {
		t.Fatalf("60-minute booking status = %d, want 201", status)
	}
	if status := book(shortType.Id, "2026-12-03T10:30:00Z"); status != http.StatusConflict {
		t.Fatalf("partial overlap status = %d, want 409", status)
	}
	if status := book(shortType.Id, "2026-12-03T11:00:00Z"); status != http.StatusCreated {
		t.Fatalf("back-to-back booking status = %d, want 201", status)
	}
}
