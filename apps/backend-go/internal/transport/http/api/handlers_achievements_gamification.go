package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/achievements"
	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/gamification"
	platforms3 "github.com/filmony/filmony/backend-go/internal/platform/s3"
	"github.com/filmony/filmony/backend-go/internal/reactions"
	"github.com/filmony/filmony/backend-go/internal/user"
)

func (d *Deps) handleReactionAsset(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimPrefix(chi.URLParam(r, "*"), "/")
	assetKey, err := parseAssetKeyParam(raw)
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	if !reactions.IsSafeAssetKey(assetKey) {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	internal := strings.TrimRight(strings.TrimSpace(d.Reaction.RustfsInternalBaseURL), "/")
	if internal == "" {
		apijson.DetailError(w, http.StatusServiceUnavailable, "reaction asset proxy not configured")
		return
	}
	getter := d.reactionObjectGetter()
	if getter == nil {
		apijson.DetailError(w, http.StatusServiceUnavailable, "reaction asset proxy not configured")
		return
	}
	result, err := getter.GetObject(r.Context(), assetKey)
	if err != nil {
		if errors.Is(err, platforms3.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "not found")
			return
		}
		if errors.Is(err, platforms3.ErrUnreachable) {
			apijson.DetailError(w, http.StatusBadGateway, "storage unreachable")
			return
		}
		d.Logger.Error("reaction asset", "err", err)
		apijson.DetailError(w, http.StatusBadGateway, "storage unreachable")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Type", result.ContentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(result.Body)
}

func parseAssetKeyParam(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("empty")
	}
	return s, nil
}

func (d *Deps) reactionObjectGetter() platforms3.Getter {
	if d.ReactionGetter != nil {
		return d.ReactionGetter
	}
	if d.reactionClient == nil {
		return nil
	}
	return d.reactionClient
}

func (d *Deps) loadPublicUser(w http.ResponseWriter, r *http.Request, userID uuid.UUID) bool {
	if !d.requireDB(w) {
		return false
	}
	_, err := user.GetByID(r.Context(), d.DB.Queries, userID)
	if errors.Is(err, user.ErrNotFound) {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return false
	}
	if err != nil {
		d.Logger.Error("get public user", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	return true
}

func (d *Deps) handleMyAchievements(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	list, err := achievements.ListForUser(r.Context(), d.DB.Queries, profile.ID)
	if err != nil {
		d.Logger.Error("list achievements", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, list)
}

func (d *Deps) handleCompareAchievements(w http.ResponseWriter, r *http.Request) {
	viewer, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	targetID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid user_id")
		return
	}
	if !d.loadPublicUser(w, r, targetID) {
		return
	}
	cmp, err := achievements.Compare(r.Context(), d.DB.Queries, viewer.ID, targetID)
	if err != nil {
		d.Logger.Error("compare achievements", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, cmp)
}

func (d *Deps) handleMyGamification(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	passport, err := gamification.ComputePassportStamps(r.Context(), d.DB.Pool, profile.ID)
	if err != nil {
		d.Logger.Error("passport stamps", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	shelf, err := gamification.ComputeShelfPhysics(r.Context(), d.DB.Pool, profile.ID)
	if err != nil {
		d.Logger.Error("shelf physics", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, gamification.GamificationResponse{
		Passport:     passport,
		Marathons:    []any{},
		ShelfPhysics: shelf,
	})
}

func (d *Deps) handleUserGamificationPassport(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	targetID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid user_id")
		return
	}
	if !d.loadPublicUser(w, r, targetID) {
		return
	}
	passport, err := gamification.ComputePassportStamps(r.Context(), d.DB.Pool, targetID)
	if err != nil {
		d.Logger.Error("passport stamps", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	unlocked := make([]gamification.Stamp, 0, len(passport.Stamps))
	for _, st := range passport.Stamps {
		if st.Unlocked {
			unlocked = append(unlocked, st)
		}
	}
	apijson.Write(w, http.StatusOK, gamification.PublicPassportResponse{
		Stamps:        unlocked,
		UnlockedCount: len(unlocked),
	})
}

func (d *Deps) handleUserRatedDirectors(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	targetID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid user_id")
		return
	}
	if !d.loadPublicUser(w, r, targetID) {
		return
	}
	list, err := gamification.ListRatedDirectors(r.Context(), d.DB.Pool, targetID)
	if err != nil {
		d.Logger.Error("rated directors", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, list)
}

func (d *Deps) handleUserRatedFranchises(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	targetID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid user_id")
		return
	}
	if !d.loadPublicUser(w, r, targetID) {
		return
	}
	list, err := gamification.ListRatedFranchises(r.Context(), d.DB.Pool, targetID)
	if err != nil {
		d.Logger.Error("rated franchises", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, list)
}
