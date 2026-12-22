package api

import (
	"net/http"
	"strconv"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/developer"
	"github.com/filmony/filmony/backend-go/internal/gate"
	"github.com/filmony/filmony/backend-go/internal/profile"
)

func (d *Deps) handleMyProfile(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	resp, err := profile.GetMyProfile(r.Context(), d.DB.Pool, id)
	if err != nil {
		if err == profile.ErrNotFound {
			apijson.DetailError(w, http.StatusUnauthorized, "user not found")
			return
		}
		d.Logger.Error("my profile", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleMyBootstrap(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("feed_limit"))
	if limit == 0 {
		limit = 20
	}
	resp, err := profile.BuildAppBootstrap(r.Context(), d.DB.Pool, id, limit)
	if err != nil {
		d.Logger.Error("bootstrap", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleMyCardCategories(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	if err := profile.EnsureDefaultUserCardCategory(r.Context(), d.DB.Pool, id); err != nil {
		d.Logger.Error("ensure default card category", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	resp, err := profile.ListCardCategories(r.Context(), d.DB.Pool, id)
	if err != nil {
		d.Logger.Error("my card categories", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleMyMovieCardTags(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 400
	}
	resp, err := profile.ListMovieCardTags(r.Context(), d.DB.Pool, id, limit)
	if err != nil {
		d.Logger.Error("my movie card tags", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleGateAccessRequests(w http.ResponseWriter, r *http.Request) {
	profileRow, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !developer.IsDeveloperTelegramID(profileRow.TelegramUserID) {
		apijson.DetailError(w, http.StatusForbidden, "developer access required")
		return
	}
	resp, err := gate.ListAccessRequests(r.Context(), d.DB.Queries)
	if err != nil {
		d.Logger.Error("gate access requests", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}
