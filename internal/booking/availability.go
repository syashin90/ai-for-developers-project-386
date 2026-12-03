package booking

import (
	"time"

	"github.com/syashin90/ai-for-developers-project-386/internal/api"
)

const (
	WorkdayStartHour = 9
	WorkdayEndHour   = 18
	WindowDays       = 14
	SlotStep         = 30 * time.Minute
)

// Interval is a booked time range. Only confirmed bookings are passed here.
type Interval struct {
	Start time.Time
	End   time.Time
}

// Availability builds the 14-day booking window in UTC. Past starts are
// omitted; occupied future slots are returned with Available=false.
func Availability(now time.Time, duration time.Duration, booked []Interval) []api.DayAvailability {
	now = now.UTC()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	days := make([]api.DayAvailability, 0, WindowDays)

	for offset := 0; offset < WindowDays; offset++ {
		date := dayStart.AddDate(0, 0, offset)
		slots := make([]api.Slot, 0, 18)
		freeCount := int32(0)

		if duration > 0 {
			start := time.Date(date.Year(), date.Month(), date.Day(), WorkdayStartHour, 0, 0, 0, time.UTC)
			endOfDay := time.Date(date.Year(), date.Month(), date.Day(), WorkdayEndHour, 0, 0, 0, time.UTC)
			for !start.Add(duration).After(endOfDay) {
				end := start.Add(duration)
				if !start.Before(now) {
					available := true
					for _, interval := range booked {
						if start.Before(interval.End) && end.After(interval.Start) {
							available = false
							break
						}
					}
					if available {
						freeCount++
					}
					slots = append(slots, api.Slot{
						StartAt:   start,
						EndAt:     end,
						Available: available,
					})
				}
				start = start.Add(SlotStep)
			}
		}

		days = append(days, api.DayAvailability{
			Date:      date.Format("2006-01-02"),
			FreeCount: freeCount,
			Slots:     slots,
		})
	}

	return days
}
