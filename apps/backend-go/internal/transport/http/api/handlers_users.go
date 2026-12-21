package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	platforms3 "github.com/filmony/filmony/backend-go/internal/platform/s3"
	"github.com/filmony/filmony/backend-go/internal/profile"
)

func (d *Deps) handleUserAvatarMedia(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(chi.URLParam(r, "*"), "/")
	if !profile.IsSafeAvatarMediaKey(key) {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	getter := d.reactionObjectGetter()
	if getter == nil {
		apijson.DetailError(w, http.StatusServiceUnavailable, "media proxy not configured")
		return
	}
	res, err := getter.GetObject(r.Context(), strings.TrimLeft(key, "/"))
	if err != nil {
		if errors.Is(err, platforms3.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "not found")
			return
		}
		if errors.Is(err, platforms3.ErrNotConfigured) {
			apijson.DetailError(w, http.StatusServiceUnavailable, "media proxy not configured")
			return
		}
		if errors.Is(err, platforms3.ErrUnreachable) {
			apijson.DetailError(w, http.StatusBadGateway, "storage unreachable")
			return
		}
		d.Logger.Error("avatar media", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	media := res.ContentType
	if media == "" {
		media = "application/octet-stream"
	}
	w.Header().Set("Content-Type", media)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(res.Body)
}

func (d *Deps) handleUserTelegramAvatar(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if strings.TrimSpace(d.TelegramBotToken) == "" {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if !d.loadPublicUser(w, r, userID) {
		return
	}
	// Telegram download parity: without live bot client in Go, mirror Python not-found when unavailable.
	apijson.DetailError(w, http.StatusNotFound, "not found")
}

func (d *Deps) handlePublicUserByID(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	body, err := profile.GetPublicProfile(r.Context(), d.DB.Pool, userID)
	if errors.Is(err, profile.ErrNotFound) {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		d.Logger.Error("public profile", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, body)
}

func (d *Deps) handleUserMovieCardTags(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if !d.loadPublicUser(w, r, userID) {
		return
	}
	limit := queryInt(r, "limit")
	if limit == 0 {
		limit = 200
	}
	page, err := profile.ListMovieCardTags(r.Context(), d.DB.Pool, userID, limit)
	if err != nil {
		d.Logger.Error("movie card tags", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleUserCardCategories(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if !d.loadPublicUser(w, r, userID) {
		return
	}
	page, err := profile.ListCardCategories(r.Context(), d.DB.Pool, userID)
	if err != nil {
		d.Logger.Error("card categories", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleUserCards(w http.ResponseWriter, r *http.Request) {
	viewer, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if !d.loadPublicUser(w, r, userID) {
		return
	}
	params, err := parseListCardsParams(r, userID, viewer.ID)
	if err != nil {
		apijson.DetailError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	page, err := profile.ListUserCards(r.Context(), d.DB.Pool, params)
	if errors.Is(err, profile.ErrInvalidCursor) {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
		return
	}
	if errors.Is(err, profile.ErrInvalidCategoryFilter) {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid category for user")
		return
	}
	if errors.Is(err, profile.ErrInvalidGenreFilter) {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid genre")
		return
	}
	if err != nil {
		d.Logger.Error("list user cards", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func parseListCardsParams(r *http.Request, userID, viewerID uuid.UUID) (profile.ListCardsParams, error) {
	q := r.URL.Query()
	p := profile.ListCardsParams{
		UserID: userID, ViewerID: viewerID,
		Cursor: q.Get("cursor"), Limit: queryInt(r, "limit"),
		FavoritesOnly: q.Get("favorites_only") == "true",
		Sort:          q.Get("sort"), TagsAll: normalizeFilterTags(q["tag"]),
		YearRecapsOnly: q.Get("year_recaps_only") == "true",
	}
	if p.Limit == 0 {
		p.Limit = 20
	}
	if ymin := q.Get("year_min"); ymin != "" {
		v, err := strconv.Atoi(ymin)
		if err != nil {
			return p, errors.New("invalid year_min")
		}
		p.YearMin = &v
	}
	if ymax := q.Get("year_max"); ymax != "" {
		v, err := strconv.Atoi(ymax)
		if err != nil {
			return p, errors.New("invalid year_max")
		}
		p.YearMax = &v
	}
	if p.YearMin != nil && p.YearMax != nil && *p.YearMin > *p.YearMax {
		return p, errors.New("year_min must be <= year_max")
	}
	if c := q.Get("company"); c != "" {
		p.Company = &c
	}
	if v := q.Get("mood_before"); v != "" {
		p.MoodBefore = &v
	}
	if v := q.Get("mood_after"); v != "" {
		p.MoodAfter = &v
	}
	if t := strings.TrimSpace(q.Get("film_title")); t != "" {
		if len(t) > 120 {
			t = t[:120]
		}
		p.FilmTitle = &t
	}
	if cid := q.Get("category_id"); cid != "" {
		v, err := strconv.Atoi(cid)
		if err != nil {
			return p, errors.New("invalid category_id")
		}
		p.CategoryID = &v
	}
	if d := strings.TrimSpace(q.Get("completed_on")); d != "" {
		t, err := time.Parse("2006-01-02", d)
		if err != nil {
			return p, errors.New("invalid completed_on")
		}
		p.CompletedOn = &t
	}
	if v := q.Get("director_kinopoisk_id"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return p, errors.New("invalid director_kinopoisk_id")
		}
		p.DirectorKinopoiskID = &n
	}
	if v := q.Get("actor_kinopoisk_id"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return p, errors.New("invalid actor_kinopoisk_id")
		}
		p.ActorKinopoiskID = &n
	}
	if v := strings.TrimSpace(q.Get("franchise_key")); v != "" {
		p.FranchiseKey = &v
	}
	if g := strings.TrimSpace(q.Get("genre")); g != "" {
		p.GenreSlug = &g
	}
	return p, nil
}

func normalizeFilterTags(raw []string) []string {
	if len(raw) == 0 {
		return nil
	}
	seen := map[string]struct{}{}
	var out []string
	for _, item := range raw {
		s := strings.TrimSpace(item)
		if s == "" || len(s) > 80 {
			continue
		}
		key := strings.ToLower(s)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, s)
		if len(out) >= 8 {
			break
		}
	}
	return out
}

func (d *Deps) handleUserWatchlist(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if !d.loadPublicUser(w, r, userID) {
		return
	}
	page, err := profile.ListUserWatchlist(r.Context(), d.DB.Pool, userID, r.URL.Query().Get("cursor"), queryInt(r, "limit"))
	if errors.Is(err, profile.ErrInvalidCursor) {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
		return
	}
	if err != nil {
		d.Logger.Error("user watchlist", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleUserFeedPosts(w http.ResponseWriter, r *http.Request) {
	viewer, ok := d.loadCurrentUser(w, r)
	if !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if !d.loadPublicUser(w, r, userID) {
		return
	}
	page, err := profile.ListFeedPosts(r.Context(), d.DB.Pool, userID, viewer.ID, r.URL.Query().Get("cursor"), queryInt(r, "limit"))
	if errors.Is(err, profile.ErrInvalidCursor) {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid cursor")
		return
	}
	if err != nil {
		d.Logger.Error("user feed posts", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleUserActivityHeatmap(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if !d.loadPublicUser(w, r, userID) {
		return
	}
	var catID *int
	if raw := r.URL.Query().Get("activity_category_id"); raw != "" {
		v, convErr := strconv.Atoi(raw)
		if convErr != nil {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid activity_category_id")
			return
		}
		catID = &v
	}
	body, err := profile.ActivityHeatmap(r.Context(), d.DB.Pool, userID, catID)
	if errors.Is(err, profile.ErrInvalidCategoryFilter) {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid category for user")
		return
	}
	if err != nil {
		d.Logger.Error("activity heatmap", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, body)
}

func (d *Deps) handleUserCardStats(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if !d.loadPublicUser(w, r, userID) {
		return
	}
	var catID *int
	if raw := r.URL.Query().Get("activity_category_id"); raw != "" {
		v, convErr := strconv.Atoi(raw)
		if convErr != nil {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid activity_category_id")
			return
		}
		catID = &v
	}
	body, err := profile.CardStats(r.Context(), d.DB.Pool, userID, catID)
	if errors.Is(err, profile.ErrInvalidCategoryFilter) {
		apijson.DetailError(w, http.StatusUnprocessableEntity, "invalid category for user")
		return
	}
	if err != nil {
		d.Logger.Error("user stats", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, body)
}

func (d *Deps) handleUserSubscriptions(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	body, err := profile.ListSubscriptions(r.Context(), d.DB.Pool, userID)
	if errors.Is(err, profile.ErrNotFound) {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		d.Logger.Error("subscriptions", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, body)
}

func (d *Deps) handleProfilePinnedCollections(w http.ResponseWriter, r *http.Request) {
	if _, ok := d.loadCurrentUser(w, r); !ok {
		return
	}
	if !d.requireDB(w) {
		return
	}
	userID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	items, err := profile.ListPinnedCollections(r.Context(), d.DB.Pool, userID)
	if errors.Is(err, profile.ErrNotFound) {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		d.Logger.Error("profile collections", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, map[string]any{"items": items})
}
