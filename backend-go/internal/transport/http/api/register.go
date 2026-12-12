package api

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/filmony/filmony/backend-go/internal/apiremoved"
	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
)

// Mount registers GET /api routes implemented in Go (parity with Python FastAPI).
func Mount(r chi.Router, d *Deps) {
	require := auth.RequireUser(d.Auth)

	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if apiremoved.GET(r.URL.Path) {
				apiremoved.Handler(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	r.Get("/hello", d.handleHello)
	r.With(require).Get("/me", d.handleMe)
	r.With(require).Get("/me/streak", d.handleMyStreak)
	r.With(require).Get("/me/developer-mode", d.handleDeveloperMode)
	r.With(require).Get("/me/feature-flags", d.handleFeatureFlags)
	r.With(require).Get("/me/weekly-controversy", d.handleWeeklyControversy)

	r.With(require).Get("/reactions/catalog", d.handleReactionCatalog)
	r.With(require).Get("/reactions/actors", d.handleReactionActors)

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