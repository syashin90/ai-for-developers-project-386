package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/syashin90/ai-for-developers-project-386/internal/health"
)

type okPinger struct{}

func (okPinger) Ping(context.Context) error {
	return nil
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	app, err := New(health.New(okPinger{}, time.Second))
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
// serves the landing page, booking/events placeholders, static assets and the
// health check.
func TestAppStartsAndServesPages(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t)

	tests := []struct {
		path        string
		contentType string
		wantBody    string
	}{
		{path: "/", contentType: "text/html", wantBody: "Календарь звонков"},
		{path: "/book", contentType: "text/html", wantBody: "Запись на встречу"},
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

// TestHomeLinksToBookingAndEvents checks that the landing page advertises both
// sections and that the links resolve to working pages.
func TestHomeLinksToBookingAndEvents(t *testing.T) {
	t.Parallel()

	srv := newTestServer(t)

	status, body := getPage(t, srv.URL+"/")
	if status != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", status, http.StatusOK)
	}
	for _, link := range []string{`href="/book"`, `href="/events"`} {
		if !strings.Contains(body, link) {
			t.Fatalf("home page does not contain %s", link)
		}
	}

	for _, path := range []string{"/book", "/events"} {
		status, body := getPage(t, srv.URL+path)
		if status != http.StatusOK {
			t.Fatalf("GET %s status = %d, want %d", path, status, http.StatusOK)
		}
		if !strings.Contains(body, `href="/"`) {
			t.Fatalf("GET %s does not link back to the landing page", path)
		}
	}
}
