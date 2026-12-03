package booking

import (
	"testing"
	"time"
)

func TestAvailabilityWindowAndGrid(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	days := Availability(now, 30*time.Minute, nil)

	if len(days) != WindowDays {
		t.Fatalf("days = %d, want %d", len(days), WindowDays)
	}
	if days[0].Date != "2026-12-03" || days[len(days)-1].Date != "2026-12-16" {
		t.Fatalf("window = %s..%s", days[0].Date, days[len(days)-1].Date)
	}
	if len(days[0].Slots) != 18 || days[0].FreeCount != 18 {
		t.Fatalf("first day slots = %d, free = %d, want 18/18", len(days[0].Slots), days[0].FreeCount)
	}
	if got := days[0].Slots[0].StartAt.Format("15:04"); got != "09:00" {
		t.Fatalf("first slot = %s, want 09:00", got)
	}
	if got := days[0].Slots[17].StartAt.Format("15:04"); got != "17:30" {
		t.Fatalf("last slot = %s, want 17:30", got)
	}
}

func TestAvailabilitySkipsPastSlots(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 3, 10, 15, 0, 0, time.UTC)
	days := Availability(now, 30*time.Minute, nil)

	if got := days[0].Slots[0].StartAt.Format("15:04"); got != "10:30" {
		t.Fatalf("first slot = %s, want 10:30", got)
	}
	if days[0].FreeCount != 15 {
		t.Fatalf("free count = %d, want 15", days[0].FreeCount)
	}
}

func TestAvailabilityRespectsDuration(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	tests := []struct {
		duration time.Duration
		last     string
		count    int
	}{
		{duration: 60 * time.Minute, last: "17:00", count: 17},
		{duration: 45 * time.Minute, last: "17:00", count: 17},
		{duration: 9 * time.Hour, last: "09:00", count: 1},
	}

	for _, tt := range tests {
		days := Availability(now, tt.duration, nil)
		if len(days[0].Slots) != tt.count {
			t.Fatalf("duration %s: slots = %d, want %d", tt.duration, len(days[0].Slots), tt.count)
		}
		if got := days[0].Slots[len(days[0].Slots)-1].StartAt.Format("15:04"); got != tt.last {
			t.Fatalf("duration %s: last slot = %s, want %s", tt.duration, got, tt.last)
		}
	}
}

func TestAvailabilityMarksBookedSlots(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	booked := []Interval{
		{
			Start: time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC),
			End:   time.Date(2026, 12, 3, 9, 30, 0, 0, time.UTC),
		},
		{
			Start: time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC),
			End:   time.Date(2026, 12, 3, 11, 0, 0, 0, time.UTC),
		},
	}

	days := Availability(now, 30*time.Minute, booked)

	if days[0].Slots[0].Available {
		t.Fatal("09:00 should be occupied")
	}
	if !days[0].Slots[1].Available {
		t.Fatal("09:30 should be free (back-to-back)")
	}
	if days[0].Slots[2].Available || days[0].Slots[3].Available {
		t.Fatal("10:00 and 10:30 should be occupied")
	}
	if !days[0].Slots[4].Available {
		t.Fatal("11:00 should be free after the booking ends")
	}
	if days[0].FreeCount != 15 {
		t.Fatalf("free count = %d, want 15", days[0].FreeCount)
	}
}
