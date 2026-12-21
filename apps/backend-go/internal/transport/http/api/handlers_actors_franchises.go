package api

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/actors"
	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/franchises"
	"github.com/filmony/filmony/backend-go/internal/user"
)

func (d *Deps) resolveProfileOwner(w http.ResponseWriter, r *http.Request, viewerID uuid.UUID) (uuid.UUID, bool) {
	raw := strings.TrimSpace(r.URL.Query().Get("user_id"))
	if raw == "" {
		return viewerID, true
	}
	ownerID, err := uuid.Parse(raw)
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid user_id")
		return uuid.Nil, false
	}
	_, err = user.GetByID(r.Context(), d.DB.Queries, ownerID)
	if errors.Is(err, user.ErrNotFound) {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return uuid.Nil, false
	}
	if err != nil {
		d.Logger.Error("resolve profile owner", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return uuid.Nil, false
	}
	return ownerID, true
}

func (d *Deps) handleActorSummary(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	kp, ok := parseKinopoiskID(w, r)
	if !ok {
		return
	}
	ownerID, ok := d.resolveProfileOwner(w, r, profile.ID)
	if !ok {
		return
	}
	summary, err := actors.GetSummary(r.Context(), d.DB.Pool, kp, ownerID)
	if err != nil {
		if errors.Is(err, actors.ErrActorNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "actor not found")
			return
		}
		d.Logger.Error("actor summary", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, summary)
}

func (d *Deps) handleActorFilms(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	kp, ok := parseKinopoiskID(w, r)
	if !ok {
		return
	}
	ownerID, ok := d.resolveProfileOwner(w, r, profile.ID)
	if !ok {
		return
	}
	cursor := r.URL.Query().Get("cursor")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 20
	}
	page, err := actors.ListRatedFilms(r.Context(), d.DB.Pool, kp, cursor, limit, ownerID, profile.ID)
	if err != nil {
		if errors.Is(err, actors.ErrInvalidCursor) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
			return
		}
		if errors.Is(err, actors.ErrActorNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "actor not found")
			return
		}
		d.Logger.Error("actor films", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleFranchisePath(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	wildcard := chi.URLParam(r, "*")
	decoded, err := url.PathUnescape(wildcard)
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid franchise_key")
		return
	}
	decoded = strings.TrimPrefix(decoded, "/")
	if strings.HasSuffix(decoded, "/films") {
		d.handleFranchiseFilmsBody(w, r, strings.TrimSuffix(decoded, "/films"))
		return
	}
	d.handleFranchiseSummaryBody(w, r, decoded)
}

func (d *Deps) handleFranchiseSummaryBody(w http.ResponseWriter, r *http.Request, franchiseKey string) {
	summary, err := franchises.GetSummary(r.Context(), d.DB.Pool, franchiseKey)
	if err != nil {
		if errors.Is(err, franchises.ErrFranchiseNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "franchise not found")
			return
		}
		d.Logger.Error("franchise summary", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, summary)
}

func (d *Deps) handleFranchiseFilmsBody(w http.ResponseWriter, r *http.Request, franchiseKey string) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	cursor := r.URL.Query().Get("cursor")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 20
	}
	vid := profile.ID
	page, err := franchises.ListRatedFilms(r.Context(), d.DB.Pool, franchiseKey, cursor, limit, &vid)
	if err != nil {
		if errors.Is(err, franchises.ErrInvalidCursor) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
			return
		}
		if errors.Is(err, franchises.ErrFranchiseNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "franchise not found")
			return
		}
		d.Logger.Error("franchise films", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}
