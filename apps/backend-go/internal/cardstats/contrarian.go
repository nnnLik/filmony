package cardstats

// IsContrarian mirrors services.catalog.community_stats_dto.is_contrarian.
func IsContrarian(userRating float64, avgRating *float64, ratingsCount int) bool {
	if ratingsCount < 3 || avgRating == nil {
		return false
	}
	delta := userRating - *avgRating
	if delta < 0 {
		delta = -delta
	}
	return delta >= 4.0
}
