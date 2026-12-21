package watchlist

import "strconv"

// CardIDForKinopoisk builds watchlist card_id for a Kinopoisk external id.
func CardIDForKinopoisk(kinopoiskID int) string {
	return "kp:" + strconv.Itoa(kinopoiskID)
}

// CardIDForRawg builds watchlist card_id for a RAWG external id.
func CardIDForRawg(externalID string) string {
	return "rawg:" + externalID
}

// CardIDForYoutube builds watchlist card_id for a YouTube external id.
func CardIDForYoutube(externalID string) string {
	return "youtube:" + externalID
}
