package profile

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// PublicProfile matches PublicProfileResponse.
type PublicProfile struct {
	ID                  uuid.UUID              `json:"id"`
	ProfileSlug         string                 `json:"profile_slug"`
	Username            *string                `json:"username"`
	FirstName           *string                `json:"first_name"`
	LastName            *string                `json:"last_name"`
	PhotoURL            *string                `json:"photo_url"`
	DisplayName         *string                `json:"display_name"`
	Bio                 *string                `json:"bio"`
	CardsCount          int                    `json:"cards_count"`
	FavoritesCount      int                    `json:"favorites_count"`
	WatchlistCount      int                    `json:"watchlist_count"`
	FriendsCount        int                    `json:"friends_count"`
	FollowersCount      int                    `json:"followers_count"`
	FollowingCount      int                    `json:"following_count"`
	PinnedAchievements  []PinnedAchievement    `json:"pinned_achievements"`
	RarestAchievement   *RarestAchievement     `json:"rarest_achievement"`
}

type PinnedAchievement struct {
	Slug               string          `json:"slug"`
	Kind               string          `json:"kind"`
	FamilySlug         *string         `json:"family_slug"`
	Tier               *int            `json:"tier"`
	Title              string          `json:"title"`
	Description        *string         `json:"description"`
	IconKey            *string         `json:"icon_key"`
	CollectionSlug     *string         `json:"collection_slug"`
	UnlockedAt         time.Time       `json:"unlocked_at"`
	UnlockContext      json.RawMessage `json:"unlock_context"`
	HoldersCount       int             `json:"holders_count"`
	EligibleUsersCount int             `json:"eligible_users_count"`
	RarityPercent      *float64        `json:"rarity_percent"`
	RarityTier         *string         `json:"rarity_tier"`
	RarityCalculatedAt *time.Time      `json:"rarity_calculated_at"`
	SlotIndex          int             `json:"slot_index"`
}

type RarestAchievement struct {
	Slug               string          `json:"slug"`
	Kind               string          `json:"kind"`
	FamilySlug         *string         `json:"family_slug"`
	Tier               *int            `json:"tier"`
	Title              string          `json:"title"`
	Description        *string         `json:"description"`
	IconKey            *string         `json:"icon_key"`
	CollectionSlug     *string         `json:"collection_slug"`
	UnlockedAt         time.Time       `json:"unlocked_at"`
	UnlockContext      json.RawMessage `json:"unlock_context"`
	HoldersCount       int             `json:"holders_count"`
	EligibleUsersCount int             `json:"eligible_users_count"`
	RarityPercent      *float64        `json:"rarity_percent"`
	RarityTier         *string         `json:"rarity_tier"`
	RarityCalculatedAt *time.Time      `json:"rarity_calculated_at"`
}

type TagStatsPage struct {
	Items []TagStatItem `json:"items"`
}

type TagStatItem struct {
	Tag      string `json:"tag"`
	UseCount int    `json:"use_count"`
}

type CategoryListResponse struct {
	Items []CategoryItem `json:"items"`
}

type CategoryItem struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type CardCategorySnippet struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type UserCardItem struct {
	ID                            int                 `json:"id"`
	FilmID                        *int                `json:"film_id"`
	FilmKinopoiskID               *int                `json:"film_kinopoisk_id"`
	FilmGenres                    []string            `json:"film_genres"`
	FilmPrimaryDirectorKinopoiskID *int               `json:"film_primary_director_kinopoisk_id"`
	FilmPrimaryDirectorName       *string             `json:"film_primary_director_name"`
	FilmTitle                     string              `json:"film_title"`
	FilmYear                      *int                `json:"film_year"`
	ReleaseYear                   *int                `json:"release_year"`
	ReleaseDate                   *string             `json:"release_date"`
	FilmPosterURL                 *string             `json:"film_poster_url"`
	CatalogItemID                 *int                `json:"catalog_item_id"`
	Provider                      string              `json:"provider"`
	ExternalID                    *string             `json:"external_id"`
	DisplayTitle                  string              `json:"display_title"`
	DisplayCoverURL               *string             `json:"display_cover_url"`
	Rating                        float64             `json:"rating"`
	Company                       string              `json:"company"`
	MoodBefore                    string              `json:"mood_before"`
	MoodAfter                     string              `json:"mood_after"`
	CustomTags                    []string            `json:"custom_tags"`
	WatchNote                     string              `json:"watch_note"`
	Category                      CardCategorySnippet `json:"category"`
	IsFavorite                    bool                `json:"is_favorite"`
	AudioURL                      *string             `json:"audio_url"`
	CommunityAvgRating            *float64            `json:"community_avg_rating"`
	IsContrarian                  bool                `json:"is_contrarian"`
	YearRecapYear                 *int                `json:"year_recap_year"`
	YearRecapPinned               bool                `json:"year_recap_pinned"`
}

type UserCardPage struct {
	Items      []UserCardItem `json:"items"`
	NextCursor *string        `json:"next_cursor"`
}

type SubscriptionListResponse struct {
	Items []SubscriptionListItem `json:"items"`
}

type SubscriptionListItem struct {
	ID           uuid.UUID `json:"id"`
	ProfileSlug  string    `json:"profile_slug"`
	Username     *string   `json:"username"`
	FirstName    *string   `json:"first_name"`
	LastName     *string   `json:"last_name"`
	PhotoURL     *string   `json:"photo_url"`
	DisplayName  *string   `json:"display_name"`
	RelationType string    `json:"relation_type"`
}

type WatchlistEntryItem struct {
	EntryID            int        `json:"entry_id"`
	CardID             string     `json:"card_id"`
	Provider           string     `json:"provider"`
	Title              string     `json:"title"`
	PosterURL          *string    `json:"poster_url"`
	Year               *int       `json:"year"`
	WatchTag           string     `json:"watch_tag"`
	WatchWithUserID    *uuid.UUID `json:"watch_with_user_id"`
	WatchWithUserIDs   []uuid.UUID `json:"watch_with_user_ids"`
	CreatedAt          time.Time  `json:"created_at"`
	FilmID             *int       `json:"film_id"`
	FilmKinopoiskID    *int       `json:"film_kinopoisk_id"`
	FilmGenres         []string   `json:"film_genres"`
	CatalogItemID      *int       `json:"catalog_item_id"`
	ExternalID         *string    `json:"external_id"`
	PlannedUserCardID  *int       `json:"planned_user_card_id"`
	FilmTitle          *string    `json:"film_title"`
	FilmYear           *int       `json:"film_year"`
	FilmPosterURL      *string    `json:"film_poster_url"`
}

type WatchlistEntryPage struct {
	Items      []WatchlistEntryItem `json:"items"`
	NextCursor *string              `json:"next_cursor"`
}

type CommentAuthor struct {
	ID          uuid.UUID `json:"id"`
	ProfileSlug string    `json:"profile_slug"`
	Username    *string   `json:"username"`
	FirstName   *string   `json:"first_name"`
	LastName    *string   `json:"last_name"`
	PhotoURL    *string   `json:"photo_url"`
	DisplayName *string   `json:"display_name"`
}

type ReactionSummary struct {
	Counts             []any `json:"counts"`
	MyReactionTypeIDs  []int `json:"my_reaction_type_ids"`
}

type FeedPostItem struct {
	Kind                         string           `json:"kind"`
	ID                           int              `json:"id"`
	UserID                       uuid.UUID        `json:"user_id"`
	Author                       CommentAuthor    `json:"author"`
	Body                         string           `json:"body"`
	ImageURL                     *string          `json:"image_url"`
	ReferencedMovieCardID        *int             `json:"referenced_movie_card_id"`
	SourceCommentID                *int             `json:"source_comment_id"`
	CreatedAt                    time.Time        `json:"created_at"`
	FeedSource                   string           `json:"feed_source"`
	ReferencedCard               any              `json:"referenced_card"`
	Reactions                    ReactionSummary  `json:"reactions"`
	CommentsCount                int              `json:"comments_count"`
	CommentsPreview              []any            `json:"comments_preview"`
	BodyReferencedMovieCards     []any            `json:"body_referenced_movie_cards"`
	BodyReferencedMentions       []any            `json:"body_referenced_mentions"`
	SourceComment                any              `json:"source_comment"`
	AchievementSlug              *string          `json:"achievement_slug"`
	AchievementTitle             *string          `json:"achievement_title"`
	AchievementRarityPercent     *float64         `json:"achievement_rarity_percent"`
}

type FeedPostsPage struct {
	Items      []FeedPostItem `json:"items"`
	NextCursor *string        `json:"next_cursor"`
}

type ActivityHeatmapResponse struct {
	ActivityDistribution  []ActivityDayCount      `json:"activity_distribution"`
	ActivityStart         string                  `json:"activity_start"`
	ActivityEnd           string                  `json:"activity_end"`
	CategoryDistribution  []CategoryDistribution  `json:"category_distribution"`
}

type ActivityDayCount struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type CategoryDistribution struct {
	CategoryID *int   `json:"category_id"`
	Name       string `json:"name"`
	Count      int    `json:"count"`
}

type CardStatsResponse struct {
	TotalMovies            int                    `json:"total_movies"`
	AverageRating          float64                `json:"average_rating"`
	RatingDistribution     []RatingBucket         `json:"rating_distribution"`
	YearDistribution       []YearBucket           `json:"year_distribution"`
	RatedYearDistribution  []YearBucket           `json:"rated_year_distribution"`
	PopularTags            []TagBucket            `json:"popular_tags"`
	TagTaste               []TagTasteBucket       `json:"tag_taste"`
	Insights               ProfileInsights        `json:"insights"`
	WatchWithDistribution  []ValueBucket          `json:"watch_with_distribution"`
	MoodAfterDistribution  []ValueBucket          `json:"mood_after_distribution"`
	CategoryDistribution   []CategoryDistribution `json:"category_distribution"`
	GenreDistribution      []GenreBucket          `json:"genre_distribution"`
	DirectorDistribution   []DirectorBucket       `json:"director_distribution"`
	ActorDistribution      []ActorBucket          `json:"actor_distribution"`
	FranchiseDistribution  []FranchiseBucket      `json:"franchise_distribution"`
	TopMovies              []StatsMovieItem       `json:"top_movies"`
	WorstMovies            []StatsMovieItem       `json:"worst_movies"`
	ActivityDistribution   []ActivityDayCount     `json:"activity_distribution"`
	ActivityStart          string                 `json:"activity_start"`
	ActivityEnd            string                 `json:"activity_end"`
	RatingContrast         RatingContrastInsights `json:"rating_contrast"`
	Social                 ProfileSocialInsights  `json:"social"`
}

type RatingBucket struct {
	Rating int `json:"rating"`
	Count  int `json:"count"`
}

type YearBucket struct {
	Year  int `json:"year"`
	Count int `json:"count"`
}

type TagBucket struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

type TagTasteBucket struct {
	Tag           string  `json:"tag"`
	Count         int     `json:"count"`
	AverageRating float64 `json:"average_rating"`
}

type ValueBucket struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

type GenreBucket struct {
	Genre string `json:"genre"`
	Count int    `json:"count"`
}

type DirectorBucket struct {
	KinopoiskID int     `json:"kinopoisk_id"`
	Name        string  `json:"name"`
	PosterURL   *string `json:"poster_url"`
	Count       int     `json:"count"`
}

type ActorBucket struct {
	KinopoiskID int     `json:"kinopoisk_id"`
	Name        string  `json:"name"`
	PosterURL   *string `json:"poster_url"`
	Count       int     `json:"count"`
}

type FranchiseBucket struct {
	FranchiseKey string `json:"franchise_key"`
	Label        string `json:"label"`
	Count        int    `json:"count"`
}

type StatsMovieItem struct {
	CardID        int     `json:"card_id"`
	FilmID        int     `json:"film_id"`
	FilmTitle     string  `json:"film_title"`
	FilmYear      *int    `json:"film_year"`
	FilmPosterURL *string `json:"film_poster_url"`
	Rating        float64 `json:"rating"`
}

type ProfileInsights struct {
	ActivityTotal180d      int     `json:"activity_total_180d"`
	DominantCompany        *string `json:"dominant_company"`
	DominantMoodAfter      *string `json:"dominant_mood_after"`
	TopTag                 *string `json:"top_tag"`
	TopDirectorKinopoiskID *int    `json:"top_director_kinopoisk_id"`
	TopDirectorName        *string `json:"top_director_name"`
	TopDirectorCount       int     `json:"top_director_count"`
	TopActorKinopoiskID    *int    `json:"top_actor_kinopoisk_id"`
	TopActorName           *string `json:"top_actor_name"`
	TopActorCount          int     `json:"top_actor_count"`
	TopFranchiseKey        *string `json:"top_franchise_key"`
	TopFranchiseLabel      *string `json:"top_franchise_label"`
	TopFranchiseCount      int     `json:"top_franchise_count"`
}

type RatingContrastInsights struct {
	AvgDeltaKinopoisk        *float64                       `json:"avg_delta_kinopoisk"`
	AvgDeltaIMDB             *float64                       `json:"avg_delta_imdb"`
	BiggestGap               *RatingContrastBiggestGap      `json:"biggest_gap"`
	AgreementPercent         float64                        `json:"agreement_percent"`
	ContrarianCount          int                            `json:"contrarian_count"`
	ComparedCount            int                            `json:"compared_count"`
	KinopoiskComparedCount   int                            `json:"kinopoisk_compared_count"`
	KinopoiskHigherCount     int                            `json:"kinopoisk_higher_count"`
	KinopoiskLowerCount      int                            `json:"kinopoisk_lower_count"`
	KinopoiskBiggestPositive *RatingContrastOutlier         `json:"kinopoisk_biggest_positive"`
	KinopoiskBiggestNegative *RatingContrastOutlier         `json:"kinopoisk_biggest_negative"`
	IMDBComparedCount        int                            `json:"imdb_compared_count"`
	IMDBHigherCount          int                            `json:"imdb_higher_count"`
	IMDBLowerCount           int                            `json:"imdb_lower_count"`
	IMDBBiggestPositive      *RatingContrastOutlier         `json:"imdb_biggest_positive"`
	IMDBBiggestNegative      *RatingContrastOutlier         `json:"imdb_biggest_negative"`
}

type RatingContrastBiggestGap struct {
	FilmTitle string  `json:"film_title"`
	FilmID    *int    `json:"film_id"`
	CardID    int     `json:"card_id"`
	Gap       float64 `json:"gap"`
}

type RatingContrastOutlier struct {
	CardID          int     `json:"card_id"`
	FilmID          int     `json:"film_id"`
	FilmTitle       string  `json:"film_title"`
	UserRating      float64 `json:"user_rating"`
	ExternalRating  float64 `json:"external_rating"`
	Delta           float64 `json:"delta"`
}

type ProfileSocialInsights struct {
	MutualSubscriptionsCount int              `json:"mutual_subscriptions_count"`
	TastePeers               []TastePeerItem  `json:"taste_peers"`
}

type TastePeerItem struct {
	ID                 uuid.UUID            `json:"id"`
	ProfileSlug        string               `json:"profile_slug"`
	DisplayName        *string              `json:"display_name"`
	PhotoURL           *string              `json:"photo_url"`
	SimilarityScore    float64              `json:"similarity_score"`
	SharedFilmsCount   int                  `json:"shared_films_count"`
	ScoreV2            float64              `json:"score_v2"`
	Breakdown          TasteMatchBreakdown  `json:"breakdown"`
}

type TasteMatchBreakdown struct {
	SharedTitles     float64 `json:"shared_titles"`
	TagOverlap       float64 `json:"tag_overlap"`
	RatingAgreement  float64 `json:"rating_agreement"`
	SharedFavorites  float64 `json:"shared_favorites"`
}
