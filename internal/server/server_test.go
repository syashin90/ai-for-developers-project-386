package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/syashin90/ai-for-developers-project-386/internal/api"
	"github.com/syashin90/ai-for-developers-project-386/internal/booking"
	"github.com/syashin90/ai-for-developers-project-386/internal/health"
	"github.com/syashin90/ai-for-developers-project-386/internal/store"
)

type okPinger struct{}

func (okPinger) Ping(context.Context) error {
	return nil
}

type fakeEventTypes struct {
	items           []api.EventType
	err             error
	includeArchived bool
	created         api.EventTypeCreate
	createErr       error
	archiveID       string
	archiveErr      error
	eventType       api.EventType
	eventTypeErr    error
	intervals       []booking.Interval
	intervalsErr    error
	bookingInput    api.BookingCreate
	bookingResult   api.Booking
	bookingErr      error
	upcoming        []api.Booking
	upcomingErr     error
	cancelID        string
	cancelErr       error
}

func (f *fakeEventTypes) ListEventTypes(_ context.Context, includeArchived bool) ([]api.EventType, error) {
	f.includeArchived = includeArchived
	return f.items, f.err
}

func (f *fakeEventTypes) CreateEventType(_ context.Context, input api.EventTypeCreate) (api.EventType, error) {
	f.created = input
	if f.createErr != nil {
		return api.EventType{}, f.createErr
	}
	description := ""
	if input.Description != nil {
		description = *input.Description
	}
	item := api.EventType{
		Id:          "33333333-3333-4333-8333-333333333333",
		Title:       input.Title,
		Description: description,
		DurationMin: input.DurationMin,
		CreatedAt:   time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC),
	}
	f.items = append(f.items, item)
	return item, nil
}

func (f *fakeEventTypes) ArchiveEventType(_ context.Context, id string) error {
	f.archiveID = id
	return f.archiveErr
}

func (f *fakeEventTypes) GetEventType(_ context.Context, _ string) (api.EventType, error) {
	if f.eventTypeErr != nil {
		return api.EventType{}, f.eventTypeErr
	}
	if f.eventType.Id == "" {
		return seededEventType(), nil
	}
	return f.eventType, nil
}

func (f *fakeEventTypes) ListConfirmedIntervals(_ context.Context, _, _ time.Time) ([]booking.Interval, error) {
	return f.intervals, f.intervalsErr
}

func (f *fakeEventTypes) CreateBooking(_ context.Context, input api.BookingCreate) (api.Booking, error) {
	f.bookingInput = input
	if f.bookingErr != nil {
		return api.Booking{}, f.bookingErr
	}
	if f.bookingResult.Id != "" {
		return f.bookingResult, nil
	}
	return api.Booking{
		Id:             "44444444-4444-4444-8444-444444444444",
		EventTypeId:    input.EventTypeId,
		EventTypeTitle: "30-минутный звонок",
		GuestName:      input.GuestName,
		GuestEmail:     input.GuestEmail,
		Comment:        input.Comment,
		StartAt:        input.StartAt,
		EndAt:          input.StartAt.Add(30 * time.Minute),
		Status:         "confirmed",
		CreatedAt:      time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC),
	}, nil
}

func (f *fakeEventTypes) ListUpcomingBookings(_ context.Context, _ time.Time) ([]api.Booking, error) {
	return f.upcoming, f.upcomingErr
}

func (f *fakeEventTypes) CancelBooking(_ context.Context, id string) error {
	f.cancelID = id
	return f.cancelErr
}

func seededEventType() api.EventType {
	return api.EventType{
		Id:          "11111111-1111-4111-8111-111111111111",
		Title:       "30-минутный звонок",
		Description: "Короткая встреча, чтобы обсудить задачу.",
		DurationMin: 30,
		CreatedAt:   time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC),
	}
}

func newTestServer(t *testing.T, eventTypes DataStore) *httptest.Server {
	t.Helper()

	if eventTypes == nil {
		eventTypes = &fakeEventTypes{items: []api.EventType{seededEventType()}}
	}

	app, err := New(health.New(okPinger{}, time.Second), eventTypes)
	if err != nil {
		t.Fatalf("create server: %v", err)
	}
	app.now = func() time.Time {
		return time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	}

	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	return srv
}

func getPage(t *testing.T, url string) (int, string) {
	t.Helper()

	res, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body %s: %v", url, err)
	}
	return res.StatusCode, string(body)
}

// TestAppStartsAndServesPages is the startup smoke test: the router boots and
// serves the landing page, event types API, booking/events placeholders,
// static assets and the health check.
func TestAppStartsAndServesPages(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, nil)

	tests := []struct {
		path        string
		contentType string
		wantBody    string
	}{
		{path: "/", contentType: "text/html", wantBody: "30-минутный звонок"},
		{path: "/api/event-types", contentType: "application/json", wantBody: `"title":"30-минутный звонок"`},
		{path: "/book", contentType: "text/html", wantBody: "Запись на встречу"},
		{path: "/book/11111111-1111-4111-8111-111111111111", contentType: "text/html", wantBody: "30-минутный звонок"},
		{path: "/events", contentType: "text/html", wantBody: "Предстоящие встречи"},
		{path: "/healthz", contentType: "application/json", wantBody: `"status":"ok"`},
		{path: "/static/app.css", contentType: "text/css", wantBody: "color-scheme"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.path, func(t *testing.T) {
			res, err := http.Get(srv.URL + tt.path)
			if err != nil {
				t.Fatalf("GET %s: %v", tt.path, err)
			}
			defer res.Body.Close()

			if res.StatusCode != http.StatusOK {
				t.Fatalf("GET %s status = %d, want %d", tt.path, res.StatusCode, http.StatusOK)
			}
			if got := res.Header.Get("Content-Type"); !strings.Contains(got, tt.contentType) {
				t.Fatalf("GET %s content-type = %q, want %q", tt.path, got, tt.contentType)
			}

			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatalf("read body: %v", err)
			}
			if !strings.Contains(string(body), tt.wantBody) {
				t.Fatalf("GET %s body does not contain %q", tt.path, tt.wantBody)
			}
		})
	}
}

// TestHomeLinksToBookingAndEvents checks that the landing page advertises the
// seeded type and both sections, and that the links resolve.
func TestHomeLinksToBookingAndEvents(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, nil)

	status, body := getPage(t, srv.URL+"/")
	if status != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", status, http.StatusOK)
	}
	for _, link := range []string{
		`href="/book"`,
		`href="/book/11111111-1111-4111-8111-111111111111"`,
		`href="/events"`,
	} {
		if !strings.Contains(body, link) {
			t.Fatalf("home page does not contain %s", link)
		}
	}

	for _, path := range []string{"/book", "/book/11111111-1111-4111-8111-111111111111", "/events"} {
		status, body := getPage(t, srv.URL+path)
		if status != http.StatusOK {
			t.Fatalf("GET %s status = %d, want %d", path, status, http.StatusOK)
		}
		if !strings.Contains(body, `href="/"`) {
			t.Fatalf("GET %s does not link back to the landing page", path)
		}
	}
}

func TestListEventTypesAPI(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{items: []api.EventType{seededEventType()}}
	srv := newTestServer(t, lister)

	status, body := getPage(t, srv.URL+"/api/event-types")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if lister.includeArchived {
		t.Fatal("includeArchived should default to false")
	}

	var items []api.EventType
	if err := json.Unmarshal([]byte(body), &items); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(items) != 1 || items[0].Title != "30-минутный звонок" {
		t.Fatalf("unexpected items: %+v", items)
	}
}

func TestListEventTypesAPIPassesIncludeArchived(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{items: []api.EventType{}}
	srv := newTestServer(t, lister)

	status, body := getPage(t, srv.URL+"/api/event-types?includeArchived=true")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if !lister.includeArchived {
		t.Fatal("includeArchived should be true")
	}
	if strings.TrimSpace(body) != "[]" {
		t.Fatalf("empty list should encode as [], got %q", body)
	}
}

func TestListAPIsReportInternalErrors(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{
		err:         errors.New("database failure"),
		upcomingErr: errors.New("database failure"),
	})

	for _, path := range []string{"/api/event-types", "/api/bookings"} {
		status, body := getPage(t, srv.URL+path)
		if status != http.StatusInternalServerError {
			t.Fatalf("GET %s status = %d, want %d", path, status, http.StatusInternalServerError)
		}
		if strings.TrimSpace(body) != `{"error":"internal"}` {
			t.Fatalf("GET %s body = %q, want internal error", path, body)
		}
	}
}

func TestHomeShowsEmptyState(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{items: []api.EventType{}})

	status, body := getPage(t, srv.URL+"/")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if !strings.Contains(body, "Пока нет доступных типов встреч") {
		t.Fatal("home page should render the empty state")
	}
}

func TestHomeFailsWhenEventTypesFail(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{err: errors.New("database down")})

	status, _ := getPage(t, srv.URL+"/")
	if status != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", status, http.StatusInternalServerError)
	}
}

func TestCreateEventTypeAPI(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{items: []api.EventType{}}
	srv := newTestServer(t, lister)

	res, err := http.Post(
		srv.URL+"/api/event-types",
		"application/json",
		strings.NewReader(`{"title":"60-минутный звонок","description":"Подробный разбор","durationMin":60}`),
	)
	if err != nil {
		t.Fatalf("POST /api/event-types: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusCreated)
	}

	var created api.EventType
	if err := json.NewDecoder(res.Body).Decode(&created); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if created.Title != "60-минутный звонок" || created.DurationMin != 60 {
		t.Fatalf("unexpected response: %+v", created)
	}
	if lister.created.Title != "60-минутный звонок" {
		t.Fatalf("store received %+v", lister.created)
	}
}

func TestCreateEventTypeAPIRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		body   string
		status int
	}{
		{name: "invalid json", body: `{`, status: http.StatusBadRequest},
		{name: "empty title", body: `{"title":"  ","durationMin":30}`, status: http.StatusUnprocessableEntity},
		{name: "short duration", body: `{"title":"Звонок","durationMin":1}`, status: http.StatusUnprocessableEntity},
		{name: "long duration", body: `{"title":"Звонок","durationMin":481}`, status: http.StatusUnprocessableEntity},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServer(t, &fakeEventTypes{})

			res, err := http.Post(srv.URL+"/api/event-types", "application/json", strings.NewReader(tt.body))
			if err != nil {
				t.Fatalf("POST /api/event-types: %v", err)
			}
			defer res.Body.Close()

			if res.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", res.StatusCode, tt.status)
			}
		})
	}
}

func TestArchiveEventTypeAPI(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{}
	srv := newTestServer(t, lister)

	req, err := http.NewRequest(http.MethodDelete, srv.URL+"/api/event-types/abc", nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE /api/event-types/abc: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusNoContent)
	}
	if lister.archiveID != "abc" {
		t.Fatalf("archive id = %q, want abc", lister.archiveID)
	}
}

func TestArchiveEventTypeAPINotFound(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{archiveErr: store.ErrNotFound}
	srv := newTestServer(t, lister)

	req, err := http.NewRequest(http.MethodDelete, srv.URL+"/api/event-types/missing", nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE /api/event-types/missing: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusNotFound)
	}
}

func TestAdminPage(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, nil)

	status, body := getPage(t, srv.URL+"/admin")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if !strings.Contains(body, "Новый тип") || !strings.Contains(body, "30-минутный звонок") {
		t.Fatal("admin page should show the create form and existing types")
	}
}

func TestAdminCreateEventType(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{}
	srv := newTestServer(t, lister)

	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	res, err := client.PostForm(srv.URL+"/admin/event-types", url.Values{
		"title":       {"45-минутный звонок"},
		"description": {"Разбор"},
		"durationMin": {"45"},
	})
	if err != nil {
		t.Fatalf("POST /admin/event-types: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusSeeOther)
	}
	if lister.created.Title != "45-минутный звонок" || lister.created.DurationMin != 45 {
		t.Fatalf("store received %+v", lister.created)
	}
}

func TestAdminArchiveEventType(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{}
	srv := newTestServer(t, lister)

	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	res, err := client.PostForm(srv.URL+"/admin/event-types/abc/archive", nil)
	if err != nil {
		t.Fatalf("POST archive: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusSeeOther)
	}
	if lister.archiveID != "abc" {
		t.Fatalf("archive id = %q, want abc", lister.archiveID)
	}
}

func TestAvailabilityAPI(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, nil)

	status, body := getPage(t, srv.URL+"/api/event-types/11111111-1111-4111-8111-111111111111/availability")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}

	var availability api.Availability
	if err := json.Unmarshal([]byte(body), &availability); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if availability.EventTypeId != "11111111-1111-4111-8111-111111111111" {
		t.Fatalf("eventTypeId = %q", availability.EventTypeId)
	}
	if len(availability.Days) != 14 {
		t.Fatalf("days = %d, want 14", len(availability.Days))
	}
	first := availability.Days[0]
	if first.Date != "2026-12-03" || first.FreeCount != 18 || len(first.Slots) != 18 {
		t.Fatalf("first day = %+v", first)
	}
	if got := first.Slots[0].StartAt.Format("15:04"); got != "09:00" {
		t.Fatalf("first slot = %s, want 09:00", got)
	}
	if got := first.Slots[17].StartAt.Format("15:04"); got != "17:30" {
		t.Fatalf("last slot = %s, want 17:30", got)
	}
}

func TestAvailabilityAPINotFound(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{eventTypeErr: store.ErrNotFound})

	status, _ := getPage(t, srv.URL+"/api/event-types/missing/availability")
	if status != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", status, http.StatusNotFound)
	}
}

func TestBookPage(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, nil)

	status, body := getPage(t, srv.URL+"/book/11111111-1111-4111-8111-111111111111")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	for _, want := range []string{"30-минутный звонок", "Ближайшие 14 дней", "Слоты на 2026-12-03", "09:00–09:30"} {
		if !strings.Contains(body, want) {
			t.Fatalf("booking page does not contain %q", want)
		}
	}
}

func TestBookPageSelectsSlot(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, nil)

	status, body := getPage(t, srv.URL+"/book/11111111-1111-4111-8111-111111111111?date=2026-12-03&start=2026-12-03T09%3A00%3A00Z")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if !strings.Contains(body, "Выбран слот 09:00–09:30") {
		t.Fatal("selected slot panel should be rendered")
	}
	if !strings.Contains(body, "Подтвердить запись") {
		t.Fatal("booking form should be rendered")
	}
}

func TestBookPageShowsOccupiedSlot(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{
		intervals: []booking.Interval{{
			Start: time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC),
			End:   time.Date(2026, 12, 3, 9, 30, 0, 0, time.UTC),
		}},
	}
	srv := newTestServer(t, lister)

	status, body := getPage(t, srv.URL+"/book/11111111-1111-4111-8111-111111111111?date=2026-12-03")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if !strings.Contains(body, "09:00–09:30 · занято") {
		t.Fatal("occupied slot should be rendered as unavailable")
	}
}

func TestBookPageNotFound(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{eventTypeErr: store.ErrNotFound})

	status, _ := getPage(t, srv.URL+"/book/missing")
	if status != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", status, http.StatusNotFound)
	}
}

func TestCreateBookingAPI(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{}
	srv := newTestServer(t, lister)

	res, err := http.Post(
		srv.URL+"/api/bookings",
		"application/json",
		strings.NewReader(`{"eventTypeId":"11111111-1111-4111-8111-111111111111","startAt":"2026-12-03T09:00:00Z","guestName":"Иван","guestEmail":"ivan@example.com","comment":"Обсудим API"}`),
	)
	if err != nil {
		t.Fatalf("POST /api/bookings: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusCreated)
	}

	var created api.Booking
	if err := json.NewDecoder(res.Body).Decode(&created); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if created.EventTypeTitle != "30-минутный звонок" || created.GuestName != "Иван" {
		t.Fatalf("unexpected booking: %+v", created)
	}
	if lister.bookingInput.StartAt.Format(time.RFC3339) != "2026-12-03T09:00:00Z" {
		t.Fatalf("store received startAt = %s", lister.bookingInput.StartAt.Format(time.RFC3339))
	}
}

func TestCreateBookingAPIRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		body   string
		status int
	}{
		{
			name:   "invalid email",
			body:   `{"eventTypeId":"11111111-1111-4111-8111-111111111111","startAt":"2026-12-03T09:00:00Z","guestName":"Иван","guestEmail":"not-an-email"}`,
			status: http.StatusUnprocessableEntity,
		},
		{
			name:   "empty name",
			body:   `{"eventTypeId":"11111111-1111-4111-8111-111111111111","startAt":"2026-12-03T09:00:00Z","guestName":"  ","guestEmail":"ivan@example.com"}`,
			status: http.StatusUnprocessableEntity,
		},
		{
			name:   "off grid",
			body:   `{"eventTypeId":"11111111-1111-4111-8111-111111111111","startAt":"2026-12-03T09:15:00Z","guestName":"Иван","guestEmail":"ivan@example.com"}`,
			status: http.StatusUnprocessableEntity,
		},
		{
			name:   "past",
			body:   `{"eventTypeId":"11111111-1111-4111-8111-111111111111","startAt":"2026-12-03T07:00:00Z","guestName":"Иван","guestEmail":"ivan@example.com"}`,
			status: http.StatusUnprocessableEntity,
		},
		{
			name:   "invalid startAt",
			body:   `{"eventTypeId":"11111111-1111-4111-8111-111111111111","startAt":"2026-13-99T09:00:00Z","guestName":"Иван","guestEmail":"ivan@example.com"}`,
			status: http.StatusUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServer(t, &fakeEventTypes{})

			res, err := http.Post(srv.URL+"/api/bookings", "application/json", strings.NewReader(tt.body))
			if err != nil {
				t.Fatalf("POST /api/bookings: %v", err)
			}
			defer res.Body.Close()

			if res.StatusCode != tt.status {
				t.Fatalf("status = %d, want %d", res.StatusCode, tt.status)
			}
		})
	}
}

func TestCreateBookingAPIConflict(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{bookingErr: store.ErrSlotTaken})

	res, err := http.Post(
		srv.URL+"/api/bookings",
		"application/json",
		strings.NewReader(`{"eventTypeId":"11111111-1111-4111-8111-111111111111","startAt":"2026-12-03T09:00:00Z","guestName":"Иван","guestEmail":"ivan@example.com"}`),
	)
	if err != nil {
		t.Fatalf("POST /api/bookings: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusConflict)
	}
}

func TestCreateBookingAPINotFound(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{eventTypeErr: store.ErrNotFound})

	res, err := http.Post(
		srv.URL+"/api/bookings",
		"application/json",
		strings.NewReader(`{"eventTypeId":"missing","startAt":"2026-12-03T09:00:00Z","guestName":"Иван","guestEmail":"ivan@example.com"}`),
	)
	if err != nil {
		t.Fatalf("POST /api/bookings: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusNotFound)
	}
}

func TestBookSlotForm(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{}
	srv := newTestServer(t, lister)

	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	res, err := client.PostForm(srv.URL+"/book/11111111-1111-4111-8111-111111111111", url.Values{
		"start":      {"2026-12-03T09:00:00Z"},
		"date":       {"2026-12-03"},
		"guestName":  {"Иван"},
		"guestEmail": {"ivan@example.com"},
		"comment":    {"Обсудим API"},
	})
	if err != nil {
		t.Fatalf("POST booking form: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusSeeOther)
	}
	if location := res.Header.Get("Location"); !strings.Contains(location, "booked=1") {
		t.Fatalf("redirect = %q, want booked=1", location)
	}
	if lister.bookingInput.GuestName != "Иван" {
		t.Fatalf("store received %+v", lister.bookingInput)
	}
}

func TestBookSlotFormConflict(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{bookingErr: store.ErrSlotTaken})

	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	res, err := client.PostForm(srv.URL+"/book/11111111-1111-4111-8111-111111111111", url.Values{
		"start":      {"2026-12-03T09:00:00Z"},
		"date":       {"2026-12-03"},
		"guestName":  {"Иван"},
		"guestEmail": {"ivan@example.com"},
	})
	if err != nil {
		t.Fatalf("POST booking form: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusSeeOther)
	}
	if location := res.Header.Get("Location"); !strings.Contains(location, "error=slot_taken") {
		t.Fatalf("redirect = %q, want error=slot_taken", location)
	}
}

func TestBookPageShowsBookingBanners(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, nil)

	status, body := getPage(t, srv.URL+"/book/11111111-1111-4111-8111-111111111111?date=2026-12-03&booked=1")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if !strings.Contains(body, "Встреча создана") {
		t.Fatal("success banner should be rendered")
	}

	status, body = getPage(t, srv.URL+"/book/11111111-1111-4111-8111-111111111111?date=2026-12-03&error=slot_taken")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if !strings.Contains(body, "Этот слот уже занят") {
		t.Fatal("conflict banner should be rendered")
	}
}

func sampleBooking() api.Booking {
	comment := "Обсудим API"
	return api.Booking{
		Id:             "55555555-5555-4555-8555-555555555555",
		EventTypeId:    "11111111-1111-4111-8111-111111111111",
		EventTypeTitle: "30-минутный звонок",
		GuestName:      "Иван",
		GuestEmail:     "ivan@example.com",
		Comment:        &comment,
		StartAt:        time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC),
		EndAt:          time.Date(2026, 12, 4, 9, 30, 0, 0, time.UTC),
		Status:         "confirmed",
		CreatedAt:      time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC),
	}
}

func TestListBookingsAPI(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{upcoming: []api.Booking{sampleBooking()}})

	status, body := getPage(t, srv.URL+"/api/bookings")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}

	var bookings []api.Booking
	if err := json.Unmarshal([]byte(body), &bookings); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(bookings) != 1 || bookings[0].GuestName != "Иван" {
		t.Fatalf("unexpected bookings: %+v", bookings)
	}
}

func TestCancelBookingAPI(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{}
	srv := newTestServer(t, lister)

	req, err := http.NewRequest(http.MethodDelete, srv.URL+"/api/bookings/abc", nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE /api/bookings/abc: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusNoContent)
	}
	if lister.cancelID != "abc" {
		t.Fatalf("cancel id = %q, want abc", lister.cancelID)
	}
}

func TestCancelBookingAPINotFound(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{cancelErr: store.ErrNotFound})

	req, err := http.NewRequest(http.MethodDelete, srv.URL+"/api/bookings/missing", nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE /api/bookings/missing: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusNotFound)
	}
}

func TestEventsPage(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{upcoming: []api.Booking{sampleBooking()}})

	status, body := getPage(t, srv.URL+"/events")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	for _, want := range []string{"Предстоящие встречи", "Иван", "ivan@example.com", "30-минутный звонок", "Отменить"} {
		if !strings.Contains(body, want) {
			t.Fatalf("events page does not contain %q", want)
		}
	}
}

func TestEventsPageEmpty(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t, &fakeEventTypes{})

	status, body := getPage(t, srv.URL+"/events")
	if status != http.StatusOK {
		t.Fatalf("status = %d, want %d", status, http.StatusOK)
	}
	if !strings.Contains(body, "Предстоящих встреч пока нет") {
		t.Fatal("empty state should be rendered")
	}
}

func TestEventsCancelForm(t *testing.T) {
	t.Parallel()

	lister := &fakeEventTypes{}
	srv := newTestServer(t, lister)

	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	res, err := client.PostForm(srv.URL+"/events/abc/cancel", nil)
	if err != nil {
		t.Fatalf("POST cancel: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusSeeOther)
	}
	if location := res.Header.Get("Location"); location != "/events" {
		t.Fatalf("redirect = %q, want /events", location)
	}
	if lister.cancelID != "abc" {
		t.Fatalf("cancel id = %q, want abc", lister.cancelID)
	}
}

type failingPinger struct{}

func (failingPinger) Ping(context.Context) error {
	return errors.New("database unavailable")
}

func TestAppStartsWithoutDatabase(t *testing.T) {
	t.Parallel()

	app, err := New(health.New(failingPinger{}, time.Second), store.New(nil))
	if err != nil {
		t.Fatalf("create server: %v", err)
	}
	app.now = func() time.Time {
		return time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	}
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)

	status, body := getPage(t, srv.URL+"/")
	if status != http.StatusOK {
		t.Fatalf("home status = %d, want 200", status)
	}
	if !strings.Contains(body, "База данных недоступна") {
		t.Fatal("home should show the degraded mode banner")
	}

	status, _ = getPage(t, srv.URL+"/api/event-types")
	if status != http.StatusServiceUnavailable {
		t.Fatalf("api status = %d, want 503", status)
	}

	status, _ = getPage(t, srv.URL+"/api/bookings")
	if status != http.StatusServiceUnavailable {
		t.Fatalf("bookings api status = %d, want 503", status)
	}

	status, _ = getPage(t, srv.URL+"/healthz")
	if status != http.StatusServiceUnavailable {
		t.Fatalf("health status = %d, want 503", status)
	}
}
