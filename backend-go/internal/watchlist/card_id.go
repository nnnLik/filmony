package watchlist

import "strconv"

// CardIDForKinopoisk builds watchlist card_id for a Kinopoisk external id.
func CardIDForKinopoisk(kinopoiskID int) string {
	return "kp:" + strconv.Itoa(kinopoiskID)
}