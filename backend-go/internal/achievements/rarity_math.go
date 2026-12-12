package achievements

import "math"

// ComputeRarityPercent returns holder share among eligible raters (%), or nil when denominator is zero.
func ComputeRarityPercent(holdersCount, eligibleUsersCount int) *float64 {
	if eligibleUsersCount <= 0 {
		return nil
	}
	v := math.Round((float64(holdersCount)/float64(eligibleUsersCount))*10000) / 10000
	return &v
}
