package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
)

// MountWrites registers mutating routes (parity with Python FastAPI).
func MountWrites(r chi.Router, d *Deps) {
	require := auth.RequireUser(d.Auth)

	r.Post("/auth/telegram", d.handleAuthTelegram)
	r.Post("/auth/telegram-widget", d.handleAuthTelegramWidget)
	r.Post("/auth/logout", d.handleAuthLogout)

	r.Post("/gate/request-cool", d.handleGateRequestCool)
	r.With(require).Post("/me/gate-access-requests/{gate_request_id}/approve", d.handleApproveGateRequest)

	r.With(require).Post("/cards", d.handleCreateCard)
	r.With(require).Post("/cards/covers/upload", d.handleUploadMedia)
	r.With(require).Post("/cards/comment-images/upload", d.handleUploadMedia)
	r.With(require).Post("/cards/{card_id}/audio", d.handleUploadCardAudio)
	r.With(require).Delete("/cards/{card_id}/audio", d.handleDeleteCardAudio)
	r.With(require).Post("/cards/{card_id}/audio/send-telegram", d.handleCardAudioTelegram)
	r.With(require).Patch("/cards/{card_id}", d.handlePatchCard)
	r.With(require).Delete("/cards/{card_id}", d.handleDeleteCard)
	r.With(require).Post("/cards/{card_id}/share", d.handleShareCard)
	r.With(require).Post("/cards/{card_id}/comments", d.handleCreateCardComment)
	r.With(require).Patch("/cards/{card_id}/comments/{comment_id}", d.handlePatchCardComment)
	r.With(require).Delete("/cards/{card_id}/comments/{comment_id}", d.handleDeleteCardComment)

	r.With(require).Post("/catalog/resolve", d.handleCatalogResolve)
	r.With(require).Post("/catalog/resolve-by-url", d.handleCatalogResolveByURL)
	r.With(require).Post("/films/resolve", d.handleFilmResolve)

	r.With(require).Post("/feed-posts/upload", d.handleUploadMedia)
	r.With(require).Post("/feed-posts", d.handleCreateFeedPost)
	r.With(require).Patch("/feed-posts/{post_id}", d.handlePatchFeedPost)
	r.With(require).Delete("/feed-posts/{post_id}", d.handleDeleteFeedPost)
	r.With(require).Post("/feed-posts/{post_id}/comments", d.handleCreateFeedPostComment)
	r.With(require).Patch("/feed-posts/{post_id}/comments/{comment_id}", d.handlePatchFeedPostComment)
	r.With(require).Delete("/feed-posts/{post_id}/comments/{comment_id}", d.handleDeleteFeedPostComment)

	r.With(require).Post("/reactions", d.handleSetReaction)
	r.With(require).Post("/me/notifications/ping", d.handleNotificationsPing)
	r.With(require).Post("/me/card-categories", d.handleCreateCardCategory)
	r.With(require).Patch("/me/card-categories/{category_id}", d.handleRenameCardCategory)
	r.With(require).Patch("/me/profile", d.handlePatchProfile)
	r.With(require).Post("/me/avatar", d.handleUploadAvatar)
	r.With(require).Delete("/me/avatar", d.handleDeleteAvatar)
	r.With(require).Post("/me/watchlist", d.handleCreateWatchlist)
	r.With(require).Patch("/me/watchlist/{entry_id}", d.handlePatchWatchlist)
	r.With(require).Delete("/me/watchlist/{entry_id}", d.handleDeleteWatchlist)
	r.With(require).Delete("/me/watchlist/films/{film_id}", d.handleDeleteWatchlistFilm)
	r.With(require).Post("/me/cards/export-csv", d.handleExportCardsCSV)
	r.With(require).Put("/me/achievement-pins", d.handleSetAchievementPins)
	r.With(require).Post("/me/achievements/{slug}/share", d.handleShareAchievement)
	r.With(require).Post("/users/{user_id}/subscriptions", d.handleSubscriptionsDisabled)
	r.With(require).Delete("/users/{user_id}/subscriptions", d.handleSubscriptionsDisabled)
	r.With(require).Post("/watchlist", d.handleCreateWatchlist)
	r.With(require).Patch("/watchlist/{entry_id}", d.handlePatchWatchlist)
	r.With(require).Post("/taste-quiz/sessions", d.handleCreateTasteQuizSession)
	r.With(require).Post("/taste-quiz/sessions/{session_id}/answers", d.handleSubmitTasteQuizAnswer)
	r.With(require).Post("/taste-quiz/sessions/{session_id}/abandon", d.handleAbandonTasteQuiz)
	r.With(require).Post("/taste-quiz/knowledge/batch", d.handleTasteQuizKnowledgeBatch)
	r.With(require).Post("/taste-quiz/knowledge/batch-as-guesser", d.handleTasteQuizKnowledgeBatchGuesser)
	r.With(require).Post("/taste-quiz/invites", d.handleCreateTasteQuizInvite)
	r.With(require).Post("/streaks/batch", d.handleStreaksBatch)
	r.With(require).Post("/me/collection-pins/{slug}", d.handlePinCollection)
	r.With(require).Delete("/me/collection-pins/{slug}", d.handleUnpinCollection)
	r.With(require).Patch("/me/developer-mode", d.handlePatchDeveloperMode)
	r.With(require).Patch("/me/year-recap/{year}/visibility", d.handleYearRecapVisibility)
}

func (d *Deps) handleUploadNotConfigured(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	apijson.DetailError(w, http.StatusServiceUnavailable, "media upload not configured")
}

func (d *Deps) handleSubscriptionsDisabled(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	apijson.DetailError(w, http.StatusForbidden, "subscriptions_disabled")
}

func (d *Deps) handleTasteQuizNotReady(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	apijson.DetailError(w, http.StatusNotImplemented, "taste quiz writes are not available yet")
}
