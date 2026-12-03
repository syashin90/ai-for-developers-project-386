package server

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/syashin90/ai-for-developers-project-386/internal/api"
	"github.com/syashin90/ai-for-developers-project-386/internal/store"
)

func (s *Server) listBookings(w http.ResponseWriter, r *http.Request) {
	bookings, err := s.data.ListUpcomingBookings(r.Context(), s.now().UTC())
	if errors.Is(err, store.ErrUnavailable) {
		writeError(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if err != nil {
		slog.Error("list upcoming bookings", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	if bookings == nil {
		bookings = []api.Booking{}
	}
	writeJSON(w, http.StatusOK, bookings)
}

func (s *Server) cancelBooking(w http.ResponseWriter, r *http.Request) {
	err := s.data.CancelBooking(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrUnavailable) {
		writeError(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		slog.Error("cancel booking", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	bookings, err := s.data.ListUpcomingBookings(r.Context(), s.now().UTC())
	if errors.Is(err, store.ErrUnavailable) {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	if err != nil {
		slog.Error("list upcoming bookings for page", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	s.render(w, "events.html", map[string]any{
		"Title":    "Предстоящие встречи — Календарь звонков",
		"Active":   "events",
		"Bookings": bookings,
	})
}

func (s *Server) eventsCancel(w http.ResponseWriter, r *http.Request) {
	err := s.data.CancelBooking(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrUnavailable) {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error("cancel booking from page", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/events", http.StatusSeeOther)
}
