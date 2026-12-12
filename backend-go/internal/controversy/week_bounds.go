package controversy

import "time"

func ratingWindowStart(moment time.Time) time.Time {
	m := moment.UTC()
	return m.Add(-7 * 24 * time.Hour)
}
