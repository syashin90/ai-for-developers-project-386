package booking

import (
	"errors"
	"testing"
	"time"
)

func TestValidateSlot(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		start    time.Time
		duration time.Duration
		wantErr  bool
	}{
		{
			name:     "valid start",
			start:    time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC),
			duration: 30 * time.Minute,
		},
		{
			name:     "valid back-to-back end",
			start:    time.Date(2026, 12, 3, 17, 30, 0, 0, time.UTC),
			duration: 30 * time.Minute,
		},
		{
			name:     "past",
			start:    time.Date(2026, 12, 3, 7, 30, 0, 0, time.UTC),
			duration: 30 * time.Minute,
			wantErr:  true,
		},
		{
			name:     "off grid",
			start:    time.Date(2026, 12, 3, 9, 15, 0, 0, time.UTC),
			duration: 30 * time.Minute,
			wantErr:  true,
		},
		{
			name:     "before working hours",
			start:    time.Date(2026, 12, 3, 8, 30, 0, 0, time.UTC),
			duration: 30 * time.Minute,
			wantErr:  true,
		},
		{
			name:     "crosses end of day",
			start:    time.Date(2026, 12, 3, 17, 30, 0, 0, time.UTC),
			duration: 60 * time.Minute,
			wantErr:  true,
		},
		{
			name:     "outside window",
			start:    time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC),
			duration: 30 * time.Minute,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateSlot(now, tt.start, tt.duration)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidSlot) {
					t.Fatalf("error = %v, want ErrInvalidSlot", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("error = %v, want nil", err)
			}
		})
	}
}
