package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Pinger is the part of the database pool used by the health endpoint.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Handler reports whether the application and its database are reachable.
type Handler struct {
	db      Pinger
	timeout time.Duration
}

func New(db Pinger, timeout time.Duration) *Handler {
	return &Handler{db: db, timeout: timeout}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	status := "ok"
	code := http.StatusOK
	if err := h.db.Ping(ctx); err != nil {
		status = "unavailable"
		code = http.StatusServiceUnavailable
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
}
