package booking

import (
	"errors"
	"time"
)

// ErrInvalidSlot means the requested start is outside the booking window,
// off the 30-minute grid, in the past, or does not fit the working day.
var ErrInvalidSlot = errors.New("invalid slot")

// ValidateSlot checks a requested start against the booking rules.
func ValidateSlot(now, start time.Time, duration time.Duration) error {
	now = now.UTC()
	start = start.UTC()

	if duration <= 0 {
		return ErrInvalidSlot
	}

	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	windowEnd := dayStart.AddDate(0, 0, WindowDays)
	if start.Before(now) || !start.Before(windowEnd) {
		return ErrInvalidSlot
	}

	if start.Minute()%30 != 0 || start.Second() != 0 || start.Nanosecond() != 0 {
		return ErrInvalidSlot
	}

	startOfDay := time.Date(start.Year(), start.Month(), start.Day(), WorkdayStartHour, 0, 0, 0, time.UTC)
	endOfDay := time.Date(start.Year(), start.Month(), start.Day(), WorkdayEndHour, 0, 0, 0, time.UTC)
	if start.Before(startOfDay) || start.Add(duration).After(endOfDay) {
		return ErrInvalidSlot
	}

	return nil
}
