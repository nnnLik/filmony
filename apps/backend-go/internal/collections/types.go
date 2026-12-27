package collections

import "time"

// UserCollectionProgress matches UserCollectionProgressResponse.
type UserCollectionProgress struct {
	RatedCount  int        `json:"rated_count"`
	TotalCount  int        `json:"total_count"`
	CompletedAt *time.Time `json:"completed_at"`
}

// Summary matches CollectionSummaryResponse.
type Summary struct {
	Slug                string                  `json:"slug"`
	Kind                string                  `json:"kind"`
	Title               string                  `json:"title"`
	Description         *string                 `json:"description"`
	SeasonYear          *int                    `json:"season_year"`
	FilmCount           int                     `json:"film_count"`
	ContentUpdatedAt    time.Time               `json:"content_updated_at"`
	CoverURL            *string                 `json:"cover_url"`
	DirectorKinopoiskID *int                    `json:"director_kinopoisk_id"`
	ViewerProgress      *UserCollectionProgress `json:"viewer_progress"`
	NextFilmsPreview    []FilmRef               `json:"next_films_preview,omitempty"`
}

// ListResponse matches CollectionListResponse.
type ListResponse struct {
	Items []Summary `json:"items"`
}

// FilmAwardBadge matches nested award badge in collection films.
type FilmAwardBadge struct {
	Kind         string `json:"kind"`
	CeremonyYear int    `json:"ceremony_year"`
}

// FilmItem matches CollectionFilmItemResponse.
type FilmItem struct {
	FilmID             int              `json:"film_id"`
	Title              string           `json:"title"`
	Year               *int             `json:"year"`
	PosterURL          *string          `json:"poster_url"`
	ViewerHasRated     *bool            `json:"viewer_has_rated"`
	ViewerCardID       *int             `json:"viewer_card_id"`
	ViewerRating       *float64         `json:"viewer_rating"`
	CommunityAvgRating *float64         `json:"community_avg_rating"`
	RatingsCount       int              `json:"ratings_count"`
	AwardBadges        []FilmAwardBadge `json:"award_badges"`
}

// FilmsPage matches CollectionFilmsPageResponse.
type FilmsPage struct {
	Items      []FilmItem `json:"items"`
	NextCursor *string    `json:"next_cursor"`
	TotalCount int        `json:"total_count"`
}
