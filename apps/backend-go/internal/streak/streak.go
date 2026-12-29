package streak

import "time"

// Result is the rating-streak snapshot for one user on a given local day.
type Result struct {
	Current       int
	LastCompleted int
	Broken        bool
	LastRated     *time.Time
}

// Compute calculates the current streak from distinct rating days.
// days and today must already be calendar dates in the user's timezone (time-of-day ignored).
func Compute(days []time.Time, today time.Time) Result {
	today = dateOnly(today)
	set := map[time.Time]struct{}{}
	var lastRated time.Time
	for _, raw := range days {
		day := dateOnly(raw)
		set[day] = struct{}{}
		if lastRated.IsZero() || day.After(lastRated) {
			lastRated = day
		}
	}
	if len(set) == 0 {
		return Result{}
	}

	last := lastRated
	current := currentLength(set, today)
	lastCompleted := streakEndingAt(set, last)
	broken := current == 0 && last.Before(today.AddDate(0, 0, -1))

	return Result{
		Current:       current,
		LastCompleted: lastCompleted,
		Broken:        broken,
		LastRated:     &last,
	}
}

// LoadLocation returns an IANA timezone or UTC when the name is empty or invalid.
func LoadLocation(name string) *time.Location {
	if name == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return loc
}

// CalendarDay converts an instant into a date in loc.
func CalendarDay(instant time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	local := instant.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
}

func currentLength(days map[time.Time]struct{}, today time.Time) int {
	anchor := today
	if _, ok := days[today]; !ok {
		anchor = today.AddDate(0, 0, -1)
	}
	if _, ok := days[anchor]; !ok {
		return 0
	}
	return streakEndingAt(days, anchor)
}

func streakEndingAt(days map[time.Time]struct{}, end time.Time) int {
	n := 0
	day := end
	for {
		if _, ok := days[day]; !ok {
			break
		}
		n++
		day = day.AddDate(0, 0, -1)
	}
	return n
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
