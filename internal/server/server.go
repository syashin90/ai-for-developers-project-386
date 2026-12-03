package server

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/syashin90/ai-for-developers-project-386/internal/api"
	"github.com/syashin90/ai-for-developers-project-386/internal/booking"
	"github.com/syashin90/ai-for-developers-project-386/internal/store"
	"github.com/syashin90/ai-for-developers-project-386/web"
)

// DataStore is the part of the store used by the HTTP layer.
type DataStore interface {
	ListEventTypes(ctx context.Context, includeArchived bool) ([]api.EventType, error)
	CreateEventType(ctx context.Context, input api.EventTypeCreate) (api.EventType, error)
	ArchiveEventType(ctx context.Context, id string) error
	GetEventType(ctx context.Context, id string) (api.EventType, error)
	ListConfirmedIntervals(ctx context.Context, from, to time.Time) ([]booking.Interval, error)
	CreateBooking(ctx context.Context, input api.BookingCreate) (api.Booking, error)
	ListUpcomingBookings(ctx context.Context, now time.Time) ([]api.Booking, error)
	CancelBooking(ctx context.Context, id string) error
}

// Server wires HTTP routes to handlers and templates.
type Server struct {
	templates *template.Template
	health    http.Handler
	static    http.Handler
	data      DataStore
	now       func() time.Time
}

func New(healthHandler http.Handler, data DataStore) (*Server, error) {
	templates, err := template.ParseFS(web.FS, "templates/*.html")
	if err != nil {
		return nil, err
	}

	staticFS, err := fs.Sub(web.FS, "static")
	if err != nil {
		return nil, err
	}

	return &Server{
		templates: templates,
		health:    healthHandler,
		static:    http.FileServer(http.FS(staticFS)),
		data:      data,
		now:       time.Now,
	}, nil
}

// Handler returns the application router.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /healthz", s.health)
	mux.Handle("GET /static/", http.StripPrefix("/static/", s.static))
	mux.HandleFunc("GET /api/event-types", s.listEventTypes)
	mux.HandleFunc("POST /api/event-types", s.createEventType)
	mux.HandleFunc("DELETE /api/event-types/{id}", s.archiveEventType)
	mux.HandleFunc("GET /api/event-types/{id}/availability", s.eventTypeAvailability)
	mux.HandleFunc("POST /api/bookings", s.createBooking)
	mux.HandleFunc("GET /api/bookings", s.listBookings)
	mux.HandleFunc("DELETE /api/bookings/{id}", s.cancelBooking)
	mux.HandleFunc("GET /", s.home)
	mux.HandleFunc("GET /book", s.book)
	mux.HandleFunc("GET /book/{eventTypeID}", s.bookType)
	mux.HandleFunc("POST /book/{eventTypeID}", s.bookSlotForm)
	mux.HandleFunc("GET /events", s.events)
	mux.HandleFunc("POST /events/{id}/cancel", s.eventsCancel)
	mux.HandleFunc("GET /admin", s.admin)
	mux.HandleFunc("POST /admin/event-types", s.adminCreate)
	mux.HandleFunc("POST /admin/event-types/{id}/archive", s.adminArchive)
	return mux
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	eventTypes, err := s.data.ListEventTypes(r.Context(), false)
	if errors.Is(err, store.ErrUnavailable) {
		s.render(w, "index.html", map[string]any{
			"Title":         "Календарь звонков",
			"Active":        "",
			"EventTypes":    []api.EventType{},
			"DBUnavailable": true,
		})
		return
	}
	if err != nil {
		slog.Error("list event types for home", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	s.render(w, "index.html", map[string]any{
		"Title":      "Календарь звонков",
		"Active":     "",
		"EventTypes": eventTypes,
	})
}

func (s *Server) listEventTypes(w http.ResponseWriter, r *http.Request) {
	includeArchived := r.URL.Query().Get("includeArchived") == "true"
	eventTypes, err := s.data.ListEventTypes(r.Context(), includeArchived)
	if errors.Is(err, store.ErrUnavailable) {
		writeError(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if err != nil {
		slog.Error("list event types", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	if eventTypes == nil {
		eventTypes = []api.EventType{}
	}
	writeJSON(w, http.StatusOK, eventTypes)
}

func (s *Server) createEventType(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)

	var input api.EventTypeCreate
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if message := validateEventTypeInput(input); message != "" {
		writeError(w, http.StatusUnprocessableEntity, "validation_failed")
		return
	}

	eventType, err := s.data.CreateEventType(r.Context(), input)
	if errors.Is(err, store.ErrUnavailable) {
		writeError(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if err != nil {
		slog.Error("create event type", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	writeJSON(w, http.StatusCreated, eventType)
}

func (s *Server) archiveEventType(w http.ResponseWriter, r *http.Request) {
	err := s.data.ArchiveEventType(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrUnavailable) {
		writeError(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		slog.Error("archive event type", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) admin(w http.ResponseWriter, r *http.Request) {
	s.renderAdmin(w, r, "", "", "", "")
}

func (s *Server) adminCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	description := r.FormValue("description")
	durationValue := r.FormValue("durationMin")
	duration, err := strconv.Atoi(durationValue)
	if err != nil {
		s.renderAdmin(w, r, title, description, durationValue, "Длительность должна быть числом.")
		return
	}

	input := api.EventTypeCreate{
		Title:       title,
		Description: &description,
		DurationMin: int32(duration),
	}
	if message := validateEventTypeInput(input); message != "" {
		s.renderAdmin(w, r, title, description, durationValue, message)
		return
	}

	if _, err := s.data.CreateEventType(r.Context(), input); err != nil {
		if errors.Is(err, store.ErrUnavailable) {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		slog.Error("create event type from admin", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (s *Server) adminArchive(w http.ResponseWriter, r *http.Request) {
	err := s.data.ArchiveEventType(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrUnavailable) {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error("archive event type from admin", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (s *Server) renderAdmin(w http.ResponseWriter, r *http.Request, title, description, duration, message string) {
	eventTypes, err := s.data.ListEventTypes(r.Context(), true)
	if errors.Is(err, store.ErrUnavailable) {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	if err != nil {
		slog.Error("list event types for admin", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	s.render(w, "admin.html", map[string]any{
		"Title":           "Админка — Календарь звонков",
		"Active":          "",
		"EventTypes":      eventTypes,
		"FormTitle":       title,
		"FormDescription": description,
		"FormDuration":    duration,
		"Error":           message,
	})
}

func validateEventTypeInput(input api.EventTypeCreate) string {
	if n := utf8.RuneCountInString(input.Title); n < 1 || n > 120 {
		return "Название должно быть от 1 до 120 символов."
	}
	if input.Description != nil && utf8.RuneCountInString(*input.Description) > 2000 {
		return "Описание не должно превышать 2000 символов."
	}
	if input.DurationMin < 5 || input.DurationMin > 480 {
		return "Длительность должна быть от 5 до 480 минут."
	}
	return ""
}

func (s *Server) book(w http.ResponseWriter, _ *http.Request) {
	s.renderPlaceholder(
		w,
		"book",
		"Запись на встречу",
		"Выберите тип встречи на главной, чтобы открыть календарь и свободные слоты.",
	)
}

func (s *Server) renderPlaceholder(w http.ResponseWriter, active, heading, message string) {
	s.render(w, "placeholder.html", map[string]any{
		"Title":   heading + " — Календарь звонков",
		"Heading": heading,
		"Message": message,
		"Active":  active,
	})
}

func (s *Server) render(w http.ResponseWriter, name string, data map[string]any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.templates.ExecuteTemplate(w, name, data); err != nil {
		slog.Error("render page", "template", name, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("write json", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, api.Error{Error: code})
}
