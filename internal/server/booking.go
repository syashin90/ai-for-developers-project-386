package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/syashin90/ai-for-developers-project-386/internal/api"
	"github.com/syashin90/ai-for-developers-project-386/internal/booking"
	"github.com/syashin90/ai-for-developers-project-386/internal/store"
)

var errBookingValidation = errors.New("booking validation failed")

type bookingDayView struct {
	Date      string
	FreeCount int32
	Selected  bool
}

type bookingSlotView struct {
	Start     time.Time
	End       time.Time
	Available bool
	Selected  bool
	Param     string
}

type bookingPageData struct {
	EventType    api.EventType
	Days         []bookingDayView
	SelectedDate string
	Slots        []bookingSlotView
	SelectedSlot *bookingSlotView
	Error        string
	Booked       string
}

func (s *Server) eventTypeAvailability(w http.ResponseWriter, r *http.Request) {
	eventType, days, err := s.buildAvailability(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrUnavailable) {
		writeError(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		slog.Error("build availability", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
		return
	}

	writeJSON(w, http.StatusOK, api.Availability{
		EventTypeId: eventType.Id,
		Days:        days,
	})
}

func (s *Server) bookType(w http.ResponseWriter, r *http.Request) {
	eventType, days, err := s.buildAvailability(r.Context(), r.PathValue("eventTypeID"))
	if errors.Is(err, store.ErrUnavailable) {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		slog.Error("build availability for booking page", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	selectedDate := r.URL.Query().Get("date")
	if !hasDay(days, selectedDate) {
		selectedDate = defaultDate(days)
	}
	selectedStart := r.URL.Query().Get("start")

	data := bookingPageData{
		EventType:    eventType,
		SelectedDate: selectedDate,
		Error:        bookingErrorMessage(r.URL.Query().Get("error")),
	}
	if r.URL.Query().Get("booked") == "1" {
		data.Booked = "Встреча создана. Она появится в списке предстоящих."
	}
	for _, day := range days {
		data.Days = append(data.Days, bookingDayView{
			Date:      day.Date,
			FreeCount: day.FreeCount,
			Selected:  day.Date == selectedDate,
		})
		if day.Date != selectedDate {
			continue
		}

		for _, slot := range day.Slots {
			param := slot.StartAt.Format(time.RFC3339)
			view := bookingSlotView{
				Start:     slot.StartAt,
				End:       slot.EndAt,
				Available: slot.Available,
				Selected:  param == selectedStart,
				Param:     param,
			}
			data.Slots = append(data.Slots, view)
			if view.Selected && view.Available {
				selected := view
				data.SelectedSlot = &selected
			}
		}
	}

	s.render(w, "book.html", map[string]any{
		"Title":  eventType.Title + " — Календарь звонков",
		"Active": "book",
		"Data":   data,
	})
}

func (s *Server) buildAvailability(ctx context.Context, id string) (api.EventType, []api.DayAvailability, error) {
	eventType, err := s.data.GetEventType(ctx, id)
	if err != nil {
		return api.EventType{}, nil, err
	}

	now := s.now().UTC()
	duration := time.Duration(eventType.DurationMin) * time.Minute
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	to := dayStart.AddDate(0, 0, booking.WindowDays)

	intervals, err := s.data.ListConfirmedIntervals(ctx, now, to)
	if err != nil {
		return api.EventType{}, nil, err
	}

	return eventType, booking.Availability(now, duration, intervals), nil
}

func hasDay(days []api.DayAvailability, date string) bool {
	if date == "" {
		return false
	}
	for _, day := range days {
		if day.Date == date {
			return true
		}
	}
	return false
}

func defaultDate(days []api.DayAvailability) string {
	for _, day := range days {
		if day.FreeCount > 0 {
			return day.Date
		}
	}
	if len(days) > 0 {
		return days[0].Date
	}
	return ""
}

func (s *Server) createBooking(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)

	var request struct {
		EventTypeID string  `json:"eventTypeId"`
		StartAt     string  `json:"startAt"`
		GuestName   string  `json:"guestName"`
		GuestEmail  string  `json:"guestEmail"`
		Comment     *string `json:"comment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	startAt, err := time.Parse(time.RFC3339, request.StartAt)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation_failed")
		return
	}

	created, err := s.bookSlot(r.Context(), api.BookingCreate{
		EventTypeId: request.EventTypeID,
		StartAt:     startAt,
		GuestName:   request.GuestName,
		GuestEmail:  request.GuestEmail,
		Comment:     request.Comment,
	})
	switch {
	case errors.Is(err, errBookingValidation):
		writeError(w, http.StatusUnprocessableEntity, "validation_failed")
	case errors.Is(err, store.ErrUnavailable):
		writeError(w, http.StatusServiceUnavailable, "unavailable")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found")
	case errors.Is(err, store.ErrSlotTaken):
		writeError(w, http.StatusConflict, "slot_taken")
	case err != nil:
		slog.Error("create booking", "error", err)
		writeError(w, http.StatusInternalServerError, "internal")
	default:
		writeJSON(w, http.StatusCreated, created)
	}
}

func (s *Server) bookSlotForm(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	eventTypeID := r.PathValue("eventTypeID")
	date := r.FormValue("date")
	startAt, err := time.Parse(time.RFC3339, r.FormValue("start"))
	if err != nil {
		redirectBookingError(w, r, eventTypeID, date, "validation_failed")
		return
	}
	if date == "" {
		date = startAt.UTC().Format("2006-01-02")
	}

	comment := strings.TrimSpace(r.FormValue("comment"))
	var commentPtr *string
	if comment != "" {
		commentPtr = &comment
	}

	input := api.BookingCreate{
		EventTypeId: eventTypeID,
		StartAt:     startAt,
		GuestName:   r.FormValue("guestName"),
		GuestEmail:  r.FormValue("guestEmail"),
		Comment:     commentPtr,
	}

	_, err = s.bookSlot(r.Context(), input)
	switch {
	case err == nil:
		http.Redirect(w, r, bookingPageURL(eventTypeID, date, "booked=1"), http.StatusSeeOther)
	case errors.Is(err, store.ErrSlotTaken):
		redirectBookingError(w, r, eventTypeID, date, "slot_taken")
	case errors.Is(err, store.ErrUnavailable):
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
	case errors.Is(err, store.ErrNotFound):
		redirectBookingError(w, r, eventTypeID, date, "not_found")
	case errors.Is(err, errBookingValidation):
		redirectBookingError(w, r, eventTypeID, date, "validation_failed")
	default:
		slog.Error("create booking from form", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func (s *Server) bookSlot(ctx context.Context, input api.BookingCreate) (api.Booking, error) {
	input.GuestName = strings.TrimSpace(input.GuestName)
	input.GuestEmail = strings.TrimSpace(input.GuestEmail)
	eventType, err := s.data.GetEventType(ctx, input.EventTypeId)
	if err != nil {
		return api.Booking{}, err
	}

	duration := time.Duration(eventType.DurationMin) * time.Minute
	if err := booking.ValidateSlot(s.now().UTC(), input.StartAt, duration); err != nil {
		return api.Booking{}, errBookingValidation
	}
	if err := validateBookingInput(input); err != nil {
		return api.Booking{}, err
	}

	return s.data.CreateBooking(ctx, input)
}

func validateBookingInput(input api.BookingCreate) error {
	if n := utf8.RuneCountInString(input.GuestName); n < 1 || n > 100 {
		return errBookingValidation
	}

	email := strings.TrimSpace(input.GuestEmail)
	if n := utf8.RuneCountInString(email); n < 3 || n > 254 {
		return errBookingValidation
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return errBookingValidation
	}
	if input.Comment != nil && utf8.RuneCountInString(*input.Comment) > 1000 {
		return errBookingValidation
	}
	return nil
}

func bookingErrorMessage(code string) string {
	switch code {
	case "slot_taken":
		return "Этот слот уже занят. Выберите другой."
	case "validation_failed":
		return "Проверьте имя, email и комментарий."
	case "not_found":
		return "Тип встречи больше недоступен."
	default:
		return ""
	}
}

func redirectBookingError(w http.ResponseWriter, r *http.Request, eventTypeID, date, code string) {
	http.Redirect(w, r, bookingPageURL(eventTypeID, date, "error="+url.QueryEscape(code)), http.StatusSeeOther)
}

func bookingPageURL(eventTypeID, date, query string) string {
	values := url.Values{}
	if date != "" {
		values.Set("date", date)
	}
	if query != "" {
		key, value, _ := strings.Cut(query, "=")
		values.Set(key, value)
	}
	base := "/book/" + eventTypeID
	if len(values) == 0 {
		return base
	}
	return base + "?" + values.Encode()
}
