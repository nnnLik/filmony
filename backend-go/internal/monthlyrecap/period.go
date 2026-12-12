package monthlyrecap

import (
	"fmt"
	"strings"
	"time"
)

var ruMonths = []string{
	"",
	"январь", "февраль", "март", "апрель", "май", "июнь",
	"июль", "август", "сентябрь", "октябрь", "ноябрь", "декабрь",
}

// MonthBounds returns [start, end) UTC for a calendar month.
func MonthBounds(year, month int) (start, end time.Time) {
	start = time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	return start, start.AddDate(0, 1, 0)
}

// MonthLabel matches Python “month_label“ (capitalized Russian month + year).
func MonthLabel(year, month int) string {
	if month < 1 || month > 12 {
		return fmt.Sprintf("%d-%02d", year, month)
	}
	name := ruMonths[month]
	if name == "" {
		return fmt.Sprintf("%d", year)
	}
	r := []rune(name)
	r[0] = []rune(strings.ToUpper(string(r[0])))[0]
	return fmt.Sprintf("%s %d", string(r), year)
}

// PreviousCalendarMonth returns the month before the given year/month.
func PreviousCalendarMonth(year, month int) (int, int) {
	if month == 1 {
		return year - 1, 12
	}
	return year, month - 1
}

// MaxConsecutiveDaysInWindow counts longest run of consecutive UTC days in [start, end).
func MaxConsecutiveDaysInWindow(active map[time.Time]struct{}, start, end time.Time) int {
	startDay := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	endDay := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	var days []time.Time
	for d := range active {
		dd := d.UTC().Truncate(24 * time.Hour)
		if !dd.Before(startDay) && dd.Before(endDay) {
			days = append(days, dd)
		}
	}
	if len(days) == 0 {
		return 0
	}
	for i := 0; i < len(days); i++ {
		for j := i + 1; j < len(days); j++ {
			if days[j].Before(days[i]) {
				days[i], days[j] = days[j], days[i]
			}
		}
	}
	best, cur := 1, 1
	for i := 1; i < len(days); i++ {
		if days[i].Equal(days[i-1].AddDate(0, 0, 1)) {
			cur++
			if cur > best {
				best = cur
			}
		} else {
			cur = 1
		}
	}
	return best
}

// PreviousCompleteMonth returns the calendar month immediately before now (UTC).
func PreviousCompleteMonth(now time.Time) (year, month int) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	firstOfCurrent := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	lastMonthEnd := firstOfCurrent.AddDate(0, 0, -1)
	return lastMonthEnd.Year(), int(lastMonthEnd.Month())
}
