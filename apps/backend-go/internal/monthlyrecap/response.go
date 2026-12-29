package monthlyrecap

// JSON shapes match frontend MonthlyRecap (no user_id).

type TopFilm struct {
	CardID        int64   `json:"card_id"`
	FilmID        *int64  `json:"film_id"`
	CatalogItemID *int64  `json:"catalog_item_id,omitempty"`
	Title         string  `json:"title"`
	PosterURL     *string `json:"poster_url"`
	Rating        float64 `json:"rating"`
}

type Stamp struct {
	StampID    string `json:"stamp_id"`
	Title      string `json:"title"`
	UnlockedAt string `json:"unlocked_at"`
}

type Marathon struct {
	Kind       string `json:"kind"`
	Key        string `json:"key"`
	Label      string `json:"label"`
	UnlockedAt string `json:"unlocked_at"`
}

type DistributionItem struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

type DecadeItem struct {
	DecadeStart int    `json:"decade_start"`
	Label       string `json:"label"`
	Count       int    `json:"count"`
}

type DirectorItem struct {
	KinopoiskID int64  `json:"kinopoisk_id"`
	Label       string `json:"label"`
	Count       int    `json:"count"`
}

type FranchiseItem struct {
	FranchiseKey string `json:"franchise_key"`
	Label        string `json:"label"`
	Count        int    `json:"count"`
}

type ActorItem struct {
	KinopoiskID int64  `json:"kinopoisk_id"`
	Label       string `json:"label"`
	Count       int    `json:"count"`
}

type CollectionDeltaItem struct {
	CollectionSlug     string `json:"collection_slug"`
	Title              string `json:"title"`
	FilmsRatedInPeriod int    `json:"films_rated_in_period"`
}

type AchievementItem struct {
	Slug          string   `json:"slug"`
	Title         string   `json:"title"`
	RarityPercent *float64 `json:"rarity_percent"`
}

type ActivityDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// RatingContrast is the monthly slice of user vs external ratings.
type RatingContrast struct {
	ComparedCount    int      `json:"compared_count"`
	AgreementPercent float64  `json:"agreement_percent"`
	AvgDelta         *float64 `json:"avg_delta"`
	HigherCount      int      `json:"higher_count"`
	LowerCount       int      `json:"lower_count"`
	Source           string   `json:"source"`
}

// Response is GET /api/me/recap/{year}/{month}.
type Response struct {
	Year                    int                   `json:"year"`
	Month                   int                   `json:"month"`
	MonthLabel              string                `json:"month_label"`
	TotalRated              int                   `json:"total_rated"`
	AverageRating           float64               `json:"average_rating"`
	TopFilms                []TopFilm             `json:"top_films"`
	CoverPosters            []string              `json:"cover_posters"`
	NewStamps               []Stamp               `json:"new_stamps"`
	MarathonsUnlocked       []Marathon            `json:"marathons_unlocked"`
	PeakActivityDate        *string               `json:"peak_activity_date"`
	PeakActivityCount       int                   `json:"peak_activity_count"`
	GenreOfMonth            *string               `json:"genre_of_month"`
	GenreOfMonthCount       int                   `json:"genre_of_month_count"`
	TopDirectorName         *string               `json:"top_director_name"`
	TopDirectorCount        int                   `json:"top_director_count"`
	TopDirectorKinopoiskID  *int64                `json:"top_director_kinopoisk_id"`
	TopCountry              *string               `json:"top_country"`
	TopCountryCount         int                   `json:"top_country_count"`
	NewCountriesCount       int                   `json:"new_countries_count"`
	GenreBreakdown          []DistributionItem    `json:"genre_breakdown"`
	DecadeBreakdown         []DecadeItem          `json:"decade_breakdown"`
	DirectorBreakdown       []DirectorItem        `json:"director_breakdown"`
	FranchiseBreakdown      []FranchiseItem       `json:"franchise_breakdown"`
	TopActorKinopoiskID     *int64                `json:"top_actor_kinopoisk_id"`
	TopActorName            *string               `json:"top_actor_name"`
	TopActorCount           int                   `json:"top_actor_count"`
	ActorBreakdown          []ActorItem           `json:"actor_breakdown"`
	CollectionDeltas        []CollectionDeltaItem `json:"collection_deltas"`
	AchievementsUnlocked    []AchievementItem     `json:"achievements_unlocked"`
	StreakCurrent           int                   `json:"streak_current"`
	StreakBestInPeriod      int                   `json:"streak_best_in_period"`
	VsPreviousTotalRated    *int                  `json:"vs_previous_total_rated"`
	VsPreviousAverageRating *float64              `json:"vs_previous_average_rating"`
	PrevTotalRated          *int                  `json:"prev_total_rated"`
	PrevAverageRating       *float64              `json:"prev_average_rating"`
	RatingContrast          *RatingContrast       `json:"rating_contrast"`
	DaysSincePreviousRating *int                  `json:"days_since_previous_rating"`
	IsReturnMonth           bool                  `json:"is_return_month"`
	IsRecordMonth           bool                  `json:"is_record_month"`
	DominantMoodAfter       *string               `json:"dominant_mood_after"`
	DominantCompany         *string               `json:"dominant_company"`
	FunFacts                []string              `json:"fun_facts"`
	ActivityDays            []ActivityDay         `json:"activity_days"`
	IsHidden                bool                  `json:"is_hidden"`
	LongestFilmTitle        *string               `json:"longest_film_title"`
	LongestFilmLength       *int                  `json:"longest_film_length"`
	LongestFilmID           *int64                `json:"longest_film_id"`
	LongestFilmPosterURL    *string               `json:"longest_film_poster_url"`
}
