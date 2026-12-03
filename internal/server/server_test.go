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

// TestAppStartsAndServesHome is the startup smoke test: the application
// router boots, serves the landing page, static assets and the health check.
func TestAppStartsAndServesHome(t *testing.T) {
	t.Parallel()

	app, err := New(health.New(okPinger{}, time.Second))
	if err != nil {
		t.Fatalf("create server: %v", err)
	}

	srv := httptest.NewServer(app.Handler())
	defer srv.Close()

	tests := []struct {
		path        string
		contentType string
		wantBody    string
	}{
		{path: "/", contentType: "text/html", wantBody: "Календарь звонков"},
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
