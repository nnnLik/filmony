package personaldigest

import (
	"github.com/filmony/filmony/backend-go/internal/monthlyrecap"
)

// weeklyDigestResponse extends monthly recap fields with period metadata.
type weeklyDigestResponse struct {
	monthlyrecap.Response
	Period      string                 `json:"period"`
	PeriodKey   string                 `json:"period_key"`
	PeriodLabel string                 `json:"period_label"`
	AllFilms    []monthlyrecap.TopFilm `json:"all_films"`
	Friends     *friendsDigestSection  `json:"friends"`
	Controversy *controversyInsight    `json:"controversy"`
}

type controversyInsight struct {
	FilmTitle     string  `json:"film_title"`
	FriendDisplay string  `json:"friend_display"`
	Spread        float64 `json:"spread"`
	AnchorFilmID  *int64  `json:"anchor_film_id"`
}

type monthlyDigestResponse struct {
	monthlyrecap.Response
	Period      string                 `json:"period"`
	PeriodKey   string                 `json:"period_key"`
	PeriodLabel string                 `json:"period_label"`
	AllFilms    []monthlyrecap.TopFilm `json:"all_films"`
	Friends     *friendsDigestSection  `json:"friends"`
	Controversy *controversyInsight    `json:"controversy"`
}
