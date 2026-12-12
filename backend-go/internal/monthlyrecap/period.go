package monthlyrecap

import "time"

// PreviousCompleteMonth returns the calendar month immediately before now (UTC).
func PreviousCompleteMonth(now time.Time) (year, month int) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	firstOfCurrent := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	lastMonthEnd := firstOfCurrent.AddDate(0, 0, -1)
	return lastMonthEnd.Year(), int(lastMonthEnd.Month())
}