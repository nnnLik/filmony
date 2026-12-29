package api

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/apiremoved"
	"github.com/filmony/filmony/backend-go/internal/auth"
)

// Mount registers GET /api routes implemented in Go (parity with Python FastAPI).
func Mount(r chi.Router, d *Deps) {
	require := auth.RequireUser(d.Auth)
	optional := auth.OptionalUser(d.Auth)

	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if apiremoved.GET(r.URL.Path) {
				apiremoved.Handler(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	r.Post("/sentry-tunnel", d.handleSentryTunnel)
	r.Post("/telegram/webhook", d.handleTelegramWebhook)

	r.Get("/hello", d.handleHello)
	r.With(optional).Get("/collections", d.handleCollectionsList)
	r.With(optional).Get("/collections/{slug}/films", d.handleCollectionFilms)
	r.With(optional).Get("/collections/{slug}/next-film", d.handleCollectionNextFilm)
	r.With(optional).Get("/collections/{slug}/next-films", d.handleCollectionNextFilms)
	r.With(optional).Get("/collections/{slug}", d.handleCollectionBySlug)

	r.Get("/gate/status", d.handleGateStatus)

	r.With(require).Get("/me", d.handleMe)
	r.With(require).Get("/me/profile", d.handleMyProfile)
	r.With(require).Get("/me/bootstrap", d.handleMyBootstrap)
	r.With(require).Get("/me/card-categories", d.handleMyCardCategories)
	r.With(require).Get("/me/movie-card-tags", d.handleMyMovieCardTags)
	r.With(require).Get("/me/gate-access-requests", d.handleGateAccessRequests)
	r.With(require).Get("/me/streak", d.handleMyStreak)
	r.With(require).Get("/profile/streak", d.handleProfileStreak)
	r.With(require).Get("/me/developer-mode", d.handleDeveloperMode)
	r.With(require).Get("/me/taste-duel", d.handleTasteDuelSetting)
	r.With(require).Get("/me/feature-flags", d.handleFeatureFlags)
	r.With(require).Get("/me/planned-card", d.handleMyPlannedCard)
	r.With(require).Get("/me/watchlist/overlaps", d.handleMyWatchlistOverlaps)
	r.With(require).Get("/me/watchlist/evening-for-two", d.handleMyWatchlistEveningForTwo)
	r.With(require).Get("/me/watchlist/presence", d.handleMyWatchlistPresence)
	r.With(require).Get("/me/watchlist/films/{film_id}", d.handleMyWatchlistFilmPresence)

	r.With(require).Get("/me/recap/latest", d.handleMyLatestMonthlyRecap)
	r.With(require).Get("/me/recap/{year}/{month}", d.handleMyMonthlyRecap)
	r.With(require).Get("/me/digest/month/latest", d.handleMyLatestMonthlyDigest)
	r.With(require).Get("/me/digest/month/{year}/{month}", d.handleMyMonthlyDigest)

	r.With(require).Get("/me/year-recap/banners", d.handleMyYearRecapBanners)
	r.With(require).Get("/me/year-recap/latest", d.handleMyYearRecapLatest)
	r.With(require).Get("/me/year-recap/{year}", d.handleMyYearRecapByYear)

	r.Get("/year-recap/music/{kinopoisk_id}", d.handleYearRecapMusic)

	r.Get("/media/poster", d.handleMediaPoster)

	r.Get("/feed-posts/media/*", d.handleFeedPostMedia)
	r.With(require).Get("/feed-posts/{post_id}/comments/{comment_id}/replies", d.handleFeedPostCommentReplies)
	r.With(require).Get("/feed-posts/{post_id}/comments", d.handleFeedPostComments)
	r.With(require).Get("/feed-posts/{post_id}", d.handleFeedPostByID)

	r.With(require).Get("/media-news/{cluster_id}/comments/{comment_id}/replies", d.handleMediaNewsCommentReplies)
	r.With(require).Get("/media-news/{cluster_id}/comments", d.handleMediaNewsComments)
	r.With(require).Get("/media-news/{cluster_id}", d.handleMediaNewsByID)

	r.Get("/reactions/asset/*", d.handleReactionAsset)
	r.With(require).Get("/reactions/catalog", d.handleReactionCatalog)
	r.With(require).Get("/reactions/actors", d.handleReactionActors)

	r.Get("/users/avatar-media/*", d.handleUserAvatarMedia)
	r.With(require).Get("/users/{user_id}/telegram-avatar", d.handleUserTelegramAvatar)
	r.With(require).Get("/users/{user_id}/movie-card-tags", d.handleUserMovieCardTags)
	r.With(require).Get("/users/{user_id}/card-categories", d.handleUserCardCategories)
	r.With(require).Get("/users/{user_id}/cards", d.handleUserCards)
	r.With(require).Get("/users/{user_id}/watchlist", d.handleUserWatchlist)
	r.With(require).Get("/users/{user_id}/feed-posts", d.handleUserFeedPosts)
	r.With(optional).Get("/users/{user_id}/year-recap/latest", d.handleUserYearRecapLatest)
	r.With(optional).Get("/users/{user_id}/year-recap/{year}", d.handleUserYearRecapByYear)
	r.With(optional).Get("/users/{user_id}/recap/latest", d.handleUserMonthlyRecapLatest)
	r.With(optional).Get("/users/{user_id}/recap/{year}/{month}", d.handleUserMonthlyRecap)
	r.With(require).Get("/users/{user_id}/activity-heatmap", d.handleUserActivityHeatmap)
	r.With(require).Get("/users/{user_id}/stats", d.handleUserCardStats)
	r.With(require).Get("/users/{user_id}/subscriptions", d.handleUserSubscriptions)
	r.With(require).Get("/users/{user_id}", d.handlePublicUserByID)
	r.With(require).Get("/profile/duel/{targetUserID}", d.handleProfileDuel)

	r.With(require).Get("/me/achievements", d.handleMyAchievements)
	r.With(require).Get("/me/gamification", d.handleMyGamification)
	r.With(require).Get("/users/{user_id}/achievements/compare", d.handleCompareAchievements)
	r.With(require).Get("/users/{user_id}/gamification/passport", d.handleUserGamificationPassport)
	r.With(require).Get("/users/{user_id}/rated-directors", d.handleUserRatedDirectors)
	r.With(require).Get("/users/{user_id}/rated-franchises", d.handleUserRatedFranchises)

	r.With(require).Get("/search", d.handleSearchCatalog)
	r.With(require).Get("/search/members", d.handleSearchMembers)
	r.With(require).Get("/search/suggestions", d.handleSearchSuggestions)

	r.With(require).Get("/genres", d.handleGenresList)
	r.With(require).Get("/genres/{slug}", d.handleGenreSummary)
	r.With(require).Get("/genres/{slug}/films", d.handleGenreFilms)

	r.With(require).Get("/directors", d.handleDirectorsList)
	r.With(require).Get("/directors/{kinopoisk_id}", d.handleDirectorSummary)
	r.With(require).Get("/directors/{kinopoisk_id}/films", d.handleDirectorFilms)

	r.With(require).Get("/actors/{kinopoisk_id}", d.handleActorSummary)
	r.With(require).Get("/actors/{kinopoisk_id}/films", d.handleActorFilms)

	r.With(require).Get("/franchises/*", d.handleFranchisePath)

	r.With(require).Get("/recommendations/mood", d.handleMoodRecommendations)
	r.With(require).Get("/catalog/films", d.handleCatalogFilms)
	r.With(require).Get("/catalog/search", d.handleCatalogSearch)
	r.With(require).Get("/catalog/candidates", d.handleCatalogCandidates)
	r.With(require).Get("/catalog/items/{catalog_item_id}/community-cards", d.handleCatalogCommunityCards)
	r.With(require).Get("/catalog/items/{catalog_item_id}/following-ratings", d.handleCatalogFollowingRatings)
	r.With(require).Get("/catalog/items/{catalog_item_id}", d.handleCatalogItemDetail)

	r.With(require).Get("/films/{film_id}/community-cards", d.handleFilmCommunityCards)
	r.With(require).Get("/films/{film_id}/following-ratings", d.handleFilmFollowingRatings)
	r.With(require).Get("/films/{film_id}/collections", d.handleFilmCollections)
	r.With(require).Get("/films/{film_id}", d.handleFilmByID)

	r.With(require).Get("/cards/feed", d.handleCardsFeed)
	r.With(require).Get("/cards/watched-inline-picker", d.handleWatchedInlinePicker)
	r.Get("/cards/media/*", d.handleCardMedia)
	r.With(require).Get("/cards/{card_id}/following-ratings", d.handleCardFollowingRatings)
	r.With(require).Get("/cards/{card_id}/comments/{comment_id}/replies", d.handleCardCommentReplies)
	r.With(require).Get("/cards/{card_id}/comments", d.handleCardComments)
	r.With(require).Get("/cards/{card_id}", d.handleCardByID)

	r.With(require).Get("/feed/global", d.handleGlobalFeed)
	r.With(require).Get("/feed/global/events", d.handleGlobalFeedEvents)

	MountWrites(r, d)

	r.NotFound(d.handleAPINotFound)
}

func (d *Deps) handleAPINotFound(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, "/api") {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		apijson.DetailError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	apijson.DetailError(w, http.StatusNotImplemented, "not implemented")
}
