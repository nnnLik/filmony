package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/profile"
)

func (d *Deps) handleTasteDuelSetting(w http.ResponseWriter, r *http.Request) {
	userProfile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	state, err := profile.GetTasteDuelSetting(r.Context(), d.DB.Pool, userProfile.ID)
	if err != nil {
		d.Logger.Error("taste duel setting", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, state)
}

func (d *Deps) handlePatchTasteDuelSetting(w http.ResponseWriter, r *http.Request) {
	userProfile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid body")
		return
	}
	state, err := profile.SetTasteDuelSetting(r.Context(), d.DB.Pool, userProfile.ID, body.Enabled)
	if err != nil {
		d.Logger.Error("patch taste duel setting", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, state)
}

func (d *Deps) handleProfileDuel(w http.ResponseWriter, r *http.Request) {
	viewer, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	targetID, err := uuid.Parse(chi.URLParam(r, "targetUserID"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	result, err := profile.TasteDuel(r.Context(), d.DB.Pool, viewer.ID, targetID)
	if errors.Is(err, profile.ErrSelfDuel) {
		apijson.DetailError(w, http.StatusBadRequest, "cannot duel yourself")
		return
	}
	if errors.Is(err, profile.ErrNotFound) {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if errors.Is(err, profile.ErrTargetDuelDisabled) {
		apijson.Write(w, http.StatusForbidden, map[string]string{
			"detail": "taste duel is disabled for this user",
			"code":   "taste_duel_disabled",
		})
		return
	}
	if err != nil {
		d.Logger.Error("profile duel", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, result)
}
