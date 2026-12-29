package cards

import (
	"time"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/achievements"
)

// CommentAuthor matches UserCardCommentAuthorResponse.
type CommentAuthor struct {
	ID          uuid.UUID `json:"id"`
	ProfileSlug string    `json:"profile_slug"`
	Username    *string   `json:"username"`
	FirstName   *string   `json:"first_name"`
	LastName    *string   `json:"last_name"`
	PhotoURL    *string   `json:"photo_url"`
	DisplayName *string   `json:"display_name"`
}

// ReactionSummary empty counts until reaction aggregation is ported.
type ReactionSummary struct {
	Counts            []any `json:"counts"`
	MyReactionTypeIDs []int `json:"my_reaction_type_ids"`
}

func emptyReactions() ReactionSummary {
	return ReactionSummary{Counts: []any{}, MyReactionTypeIDs: []int{}}
}

type CategorySnippet struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// FeedPage matches UserCardFeedPageResponse.
type FeedPage struct {
	Items           []FeedPageItem `json:"items"`
	NextCursor      *string        `json:"next_cursor"`
	FeedHeadVersion int            `json:"feed_head_version"`
}

// FeedPageItem is movie_card | feed_post (discriminated by kind).
type FeedPageItem map[string]any

// Detail matches UserCardDetailResponse.
type Detail struct {
	ID                             int                               `json:"id"`
	UserID                         uuid.UUID                         `json:"user_id"`
	CardAuthor                     CommentAuthor                     `json:"card_author"`
	FilmID                         *int                              `json:"film_id"`
	FilmKinopoiskID                *int                              `json:"film_kinopoisk_id"`
	FilmGenres                     []string                          `json:"film_genres"`
	FilmPrimaryDirectorKinopoiskID *int                              `json:"film_primary_director_kinopoisk_id"`
	FilmPrimaryDirectorName        *string                           `json:"film_primary_director_name"`
	FilmTitle                      string                            `json:"film_title"`
	FilmYear                       *int                              `json:"film_year"`
	ReleaseYear                    *int                              `json:"release_year"`
	ReleaseDate                    *string                           `json:"release_date"`
	FilmPosterURL                  *string                           `json:"film_poster_url"`
	PaletteDominant                *string                           `json:"palette_dominant"`
	PaletteAccent                  *string                           `json:"palette_accent"`
	PaletteMuted                   *string                           `json:"palette_muted"`
	CatalogItemID                  *int                              `json:"catalog_item_id"`
	Provider                       string                            `json:"provider"`
	ExternalID                     *string                           `json:"external_id"`
	DisplayTitle                   string                            `json:"display_title"`
	DisplayCoverURL                *string                           `json:"display_cover_url"`
	DisplaySummary                 *string                           `json:"display_summary"`
	Rating                         float64                           `json:"rating"`
	Company                        string                            `json:"company"`
	MoodBefore                     string                            `json:"mood_before"`
	MoodAfter                      string                            `json:"mood_after"`
	CustomTags                     []string                          `json:"custom_tags"`
	WatchNote                      string                            `json:"watch_note"`
	Category                       CategorySnippet                   `json:"category"`
	IsFavorite                     bool                              `json:"is_favorite"`
	IsPlanned                      bool                              `json:"is_planned"`
	Reactions                      ReactionSummary                   `json:"reactions"`
	AudioURL                       *string                           `json:"audio_url"`
	CommunityAvgRating             *float64                          `json:"community_avg_rating"`
	IsContrarian                   bool                              `json:"is_contrarian"`
	AwardBadges                    []any                             `json:"award_badges"`
	FilmShortDescription           *string                           `json:"film_short_description"`
	FilmDescription                *string                           `json:"film_description"`
	PlannedWatchPartners           []PlannedPartner                  `json:"planned_watch_partners"`
	WatchlistEntryID               *int                              `json:"watchlist_entry_id"`
	NewlyUnlockedAchievements      []achievements.CreateUnlockedItem `json:"newly_unlocked_achievements,omitempty"`
}

type PlannedPartner struct {
	ID                uuid.UUID `json:"id"`
	ProfileSlug       string    `json:"profile_slug"`
	Username          *string   `json:"username"`
	FirstName         *string   `json:"first_name"`
	LastName          *string   `json:"last_name"`
	PhotoURL          *string   `json:"photo_url"`
	DisplayName       *string   `json:"display_name"`
	HasRated          bool      `json:"has_rated"`
	Rating            *float64  `json:"rating"`
	RatedUserCardID   *int      `json:"rated_user_card_id"`
	PlannedUserCardID *int      `json:"planned_user_card_id"`
}

// Comment matches UserCardCommentResponse.
type Comment struct {
	ID                    int             `json:"id"`
	MovieCardID           int             `json:"movie_card_id"`
	ParentCommentID       *int            `json:"parent_comment_id"`
	Text                  string          `json:"text"`
	ImageURL              *string         `json:"image_url"`
	CreatedAt             time.Time       `json:"created_at"`
	RepliesCount          int             `json:"replies_count"`
	TotalDescendantsCount int             `json:"total_descendants_count"`
	Author                CommentAuthor   `json:"author"`
	Reactions             ReactionSummary `json:"reactions"`
	ReferencedMovieCards  []any           `json:"referenced_movie_cards"`
	ReferencedMentions    []any           `json:"referenced_mentions"`
}

// CommentPage matches UserCardCommentListResponse.
type CommentPage struct {
	Items      []Comment `json:"items"`
	NextCursor *int      `json:"next_cursor"`
}

// WatchedPickerPage matches WatchedInlinePickerListResponse.
type WatchedPickerPage struct {
	Items []WatchedPickerRow `json:"items"`
}

type WatchedPickerRow struct {
	MovieCardID int    `json:"movie_card_id"`
	FilmTitle   string `json:"film_title"`
	FilmYear    *int   `json:"film_year"`
}
