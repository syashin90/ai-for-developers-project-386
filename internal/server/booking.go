package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/syashin90/ai-for-developers-project-386/internal/api"
	"github.com/syashin90/ai-for-developers-project-386/internal/booking"
	"github.com/syashin90/ai-for-developers-project-386/internal/store"
)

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
}

func (s *Server) eventTypeAvailability(w http.ResponseWriter, r *http.Request) {
	eventType, days, err := s.buildAvailability(r.Context(), r.PathValue("id"))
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
	eventType, err := s.eventTypes.GetEventType(ctx, id)
	if err != nil {
		return api.EventType{}, nil, err
	}

	now := s.now().UTC()
	duration := time.Duration(eventType.DurationMin) * time.Minute
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	to := dayStart.AddDate(0, 0, booking.WindowDays)

	intervals, err := s.eventTypes.ListConfirmedIntervals(ctx, now, to)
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
