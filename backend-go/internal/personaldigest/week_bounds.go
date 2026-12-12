package personaldigest

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

var isoWeekKeyRE = regexp.MustCompile(`^(\d{4})-W(\d{2})$`)

// PreviousCompleteISOWeek returns period key and ISO year/week for the week before the current calendar week.
func PreviousCompleteISOWeek(now time.Time) (periodKey string, isoYear, isoWeek int, err error) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	y, w := now.ISOWeek()
	// step into previous week
	mid := time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC)
	for wy, ww := mid.ISOWeek(); wy != y || ww != w; wy, ww = mid.ISOWeek() {
		mid = mid.AddDate(0, 0, 1)
	}
	prev := mid.AddDate(0, 0, -7)
	py, pw := prev.ISOWeek()
	return fmt.Sprintf("%d-W%02d", py, pw), py, pw, nil
}

func weekBoundsForPeriodKey(periodKey string) (start, end time.Time, err error) {
	m := isoWeekKeyRE.FindStringSubmatch(periodKey)
	if m == nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid ISO week period key: %s", periodKey)
	}
	isoYear, _ := strconv.Atoi(m[1])
	isoWeek, _ := strconv.Atoi(m[2])
	if isoWeek < 1 || isoWeek > 53 {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid ISO week number: %d", isoWeek)
	}
	start = time.Date(isoYear, 1, 1, 0, 0, 0, 0, time.UTC)
	for sy, sw := start.ISOWeek(); sy != isoYear || sw != isoWeek; sy, sw = start.ISOWeek() {
		start = start.AddDate(0, 0, 1)
	}
	for start.Weekday() != time.Monday {
		start = start.AddDate(0, 0, -1)
	}
	end = start.AddDate(0, 0, 7)
	return start, end, nil
}
