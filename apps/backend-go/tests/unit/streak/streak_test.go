package streak_test

import (
	"testing"
	"time"

	"github.com/filmony/filmony/backend-go/internal/streak"
)

func day(d int) time.Time {
	return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC)
}

func TestCompute(t *testing.T) {
	today := day(29)

	tests := []struct {
		name          string
		days          []time.Time
		wantCurrent   int
		wantBroken    bool
		wantLast      int
		wantLastRated *time.Time
	}{
		{
			name:        "no ratings",
			days:        nil,
			wantCurrent: 0,
			wantBroken:  false,
			wantLast:    0,
		},
		{
			name:          "today and yesterday",
			days:          []time.Time{today, today.AddDate(0, 0, -1)},
			wantCurrent:   2,
			wantBroken:    false,
			wantLast:      2,
			wantLastRated: ptr(today),
		},
		{
			name:          "rated yesterday but not today",
			days:          []time.Time{today.AddDate(0, 0, -1)},
			wantCurrent:   1,
			wantBroken:    false,
			wantLast:      1,
			wantLastRated: ptr(today.AddDate(0, 0, -1)),
		},
		{
			name:          "skipped two days",
			days:          []time.Time{today.AddDate(0, 0, -3), today.AddDate(0, 0, -4)},
			wantCurrent:   0,
			wantBroken:    true,
			wantLast:      2,
			wantLastRated: ptr(today.AddDate(0, 0, -3)),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := streak.Compute(tc.days, today)
			if got.Current != tc.wantCurrent {
				t.Fatalf("current=%d want %d", got.Current, tc.wantCurrent)
			}
			if got.Broken != tc.wantBroken {
				t.Fatalf("broken=%v want %v", got.Broken, tc.wantBroken)
			}
			if got.LastCompleted != tc.wantLast {
				t.Fatalf("lastCompleted=%d want %d", got.LastCompleted, tc.wantLast)
			}
			if tc.wantLastRated == nil {
				if got.LastRated != nil {
					t.Fatalf("lastRated=%v want nil", got.LastRated)
				}
				return
			}
			if got.LastRated == nil || !got.LastRated.Equal(*tc.wantLastRated) {
				t.Fatalf("lastRated=%v want %v", got.LastRated, tc.wantLastRated)
			}
		})
	}
}

func TestTimezoneMovesRatingToAnotherDay(t *testing.T) {
	// 2026-12-29 02:00 UTC is still 2026-12-28 in America/Los_Angeles.
	instant := time.Date(2026, 12, 29, 2, 0, 0, 0, time.UTC)
	utcDay := streak.CalendarDay(instant, time.UTC)
	la := streak.LoadLocation("America/Los_Angeles")
	laDay := streak.CalendarDay(instant, la)
	if utcDay.Equal(laDay) {
		t.Fatalf("expected timezone to move the calendar day, both %v", utcDay)
	}
	if !utcDay.Equal(day(29)) {
		t.Fatalf("utc day %v", utcDay)
	}
	if !laDay.Equal(day(28)) {
		t.Fatalf("la day %v", laDay)
	}

	todayLA := day(29)
	got := streak.Compute([]time.Time{laDay}, todayLA)
	if got.Current != 1 || got.Broken {
		t.Fatalf("LA yesterday rating should keep streak current=1 broken=false, got %+v", got)
	}
}

func ptr(t time.Time) *time.Time { return &t }
