package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/developer"
	"github.com/filmony/filmony/backend-go/internal/mood"
	"github.com/filmony/filmony/backend-go/internal/reactions"
	"github.com/filmony/filmony/backend-go/internal/streak"
	"github.com/filmony/filmony/backend-go/internal/streaks"
	"github.com/filmony/filmony/backend-go/internal/user"
)

func (d *Deps) requireDB(w http.ResponseWriter) bool {
	if d.DB == nil {
		apijson.DetailError(w, http.StatusServiceUnavailable, "database unavailable")
		return false
	}
	return true
}

func (d *Deps) loadCurrentUser(w http.ResponseWriter, r *http.Request) (user.Profile, bool) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return user.Profile{}, false
	}
	if !d.requireDB(w) {
		return user.Profile{}, false
	}
	profile, err := user.GetByID(r.Context(), d.DB.Queries, id)
	if err != nil {
		if err == user.ErrNotFound {
			apijson.DetailError(w, http.StatusUnauthorized, "user not found")
			return user.Profile{}, false
		}
		d.Logger.Error("get user", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return user.Profile{}, false
	}
	return profile, true
}

func (d *Deps) handleHello(w http.ResponseWriter, _ *http.Request) {
	apijson.Write(w, http.StatusOK, map[string]string{"message": "Hello from Filmony backend"})
}

func (d *Deps) handleMe(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	apijson.Write(w, http.StatusOK, profile)
}

func (d *Deps) handleMyStreak(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	current, err := streaks.MyCurrent(r.Context(), d.DB.Queries, id, time.Now().UTC())
	if err != nil {
		d.Logger.Error("streak", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]int{"current": current})
}

func (d *Deps) handleProfileStreak(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	loc := streak.LoadLocation(r.Header.Get("X-Timezone"))
	result, err := streak.LoadForUser(r.Context(), d.DB.Queries, id, loc, time.Now())
	if err != nil {
		d.Logger.Error("profile streak", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	payload := map[string]any{
		"current":        result.Current,
		"last_completed": result.LastCompleted,
		"broken":         result.Broken,
		"last_rated":     nil,
	}
	if result.LastRated != nil {
		payload["last_rated"] = result.LastRated.Format("2006-01-02")
	}
	apijson.Write(w, http.StatusOK, payload)
}

func (d *Deps) handleReactionCatalog(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	grouped, err := reactions.ListCatalogGrouped(
		r.Context(),
		d.DB.Pool,
		d.Reaction.PublicBaseURL,
		d.Reaction.RustfsInternalBaseURL,
	)
	if err != nil {
		d.Logger.Error("reaction catalog", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, grouped)
}

func (d *Deps) handleReactionActors(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	q := r.URL.Query()
	targetKind := q.Get("target_kind")
	targetID, _ := strconv.Atoi(q.Get("target_id"))
	reactionTypeID, _ := strconv.Atoi(q.Get("reaction_type_id"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit == 0 {
		limit = 50
	}
	actors, err := reactions.ListActors(r.Context(), d.DB.Pool, targetKind, targetID, reactionTypeID, limit)
	if err != nil {
		if err == reactions.ErrInvalidTargetKind {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid target_kind")
			return
		}
		d.Logger.Error("reaction actors", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]any{"items": actors})
}

func (d *Deps) handleDeveloperMode(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	state, err := developer.GetDeveloperMode(r.Context(), d.DB.Pool, profile)
	if err != nil {
		d.Logger.Error("developer mode", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, state)
}

func (d *Deps) handleFeatureFlags(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	resp, err := developer.ResolveFeatureFlags(r.Context(), d.DB.Pool, profile, d.Flags)
	if err != nil {
		d.Logger.Error("feature flags", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleMoodRecommendations(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	moodName := r.URL.Query().Get("mood")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := mood.Recommend(r.Context(), d.DB.Queries, id, moodName, limit)
	if err != nil {
		if errors.Is(err, mood.ErrUnknownMood) {
			apijson.DetailError(w, http.StatusBadRequest, "unknown mood")
			return
		}
		d.Logger.Error("mood recommendations", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if items == nil {
		items = []mood.Item{}
	}
	apijson.Write(w, http.StatusOK, map[string]any{"items": items})
}
