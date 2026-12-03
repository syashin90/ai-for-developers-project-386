package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/syashin90/ai-for-developers-project-386/internal/api"
	"github.com/syashin90/ai-for-developers-project-386/internal/health"
)

type okPinger struct{}

func (okPinger) Ping(context.Context) error {
	return nil
}

type fakeEventTypes struct {
	items           []api.EventType
	err             error
	includeArchived bool
}

func (f *fakeEventTypes) ListEventTypes(_ context.Context, includeArchived bool) ([]api.EventType, error) {
	f.includeArchived = includeArchived
	return f.items, f.err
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

func newTestServer(t *testing.T, eventTypes EventTypeLister) *httptest.Server {
	t.Helper()

	if eventTypes == nil {
		eventTypes = &fakeEventTypes{items: []api.EventType{seededEventType()}}
	}

	app, err := New(health.New(okPinger{}, time.Second), eventTypes)
	if err != nil {
		t.Fatalf("create server: %v", err)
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
		{path: "/book/11111111-1111-4111-8111-111111111111", contentType: "text/html", wantBody: "Запись на встречу"},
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
