package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/developer"
	"github.com/filmony/filmony/backend-go/internal/feedposts"
	platforms3 "github.com/filmony/filmony/backend-go/internal/platform/s3"
	"github.com/filmony/filmony/backend-go/internal/tastequiz"
	"github.com/filmony/filmony/backend-go/internal/user"
	"github.com/filmony/filmony/backend-go/internal/yearrecap"
)

func (d *Deps) requireYearRecapForMe(w http.ResponseWriter, r *http.Request) (user.Profile, bool) {
	profile, ok := d.loadCurrentUser(w, r)
	if !ok {
		return user.Profile{}, false
	}
	if !developer.YearRecapEnabledForViewer(r.Context(), d.DB.Pool, &profile, d.Flags) {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return user.Profile{}, false
	}
	return profile, true
}

func parseRecapYear(raw string) (int, bool) {
	year, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, false
	}
	if year < 2000 || year > 2100 {
		return 0, false
	}
	return year, true
}

func (d *Deps) handleMyYearRecapBanners(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.requireYearRecapForMe(w, r)
	if !ok {
		return
	}
	resp, err := yearrecap.MyBanners(r.Context(), d.DB.Pool, profile.ID)
	if err != nil {
		d.Logger.Error("year recap banners", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleMyYearRecapLatest(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.requireYearRecapForMe(w, r)
	if !ok {
		return
	}
	resp, err := yearrecap.MyLatest(r.Context(), d.DB.Pool, profile.ID)
	if err != nil {
		if errors.Is(err, yearrecap.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "year recap not found")
			return
		}
		d.Logger.Error("year recap latest", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleMyYearRecapByYear(w http.ResponseWriter, r *http.Request) {
	profile, ok := d.requireYearRecapForMe(w, r)
	if !ok {
		return
	}
	year, ok := parseRecapYear(chi.URLParam(r, "year"))
	if !ok {
		apijson.DetailError(w, http.StatusNotFound, "year recap not found")
		return
	}
	resp, err := yearrecap.GetOrBuild(r.Context(), d.DB.Pool, profile.ID, year)
	if err != nil {
		if errors.Is(err, yearrecap.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "year recap not found")
			return
		}
		d.Logger.Error("year recap by year", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, yearrecap.Response{
		Year:     resp.Year,
		IsFinal:  resp.IsFinal,
		IsHidden: resp.IsHidden,
		Payload:  resp.Payload,
	})
}

func (d *Deps) optionalViewerProfile(w http.ResponseWriter, r *http.Request) (*user.Profile, bool) {
	if !d.requireDB(w) {
		return nil, false
	}
	prof, err := developer.OptionalProfileFromRequest(r.Context(), d.DB.Pool, d.optionalViewerID(r))
	if err != nil {
		if errors.Is(err, user.ErrNotFound) {
			apijson.DetailError(w, http.StatusUnauthorized, "user not found")
			return nil, false
		}
		d.Logger.Error("optional viewer profile", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return nil, false
	}
	return prof, true
}

func (d *Deps) servePublicYearRecap(w http.ResponseWriter, r *http.Request, targetID uuid.UUID, year *int) {
	viewer, ok := d.optionalViewerProfile(w, r)
	if !ok {
		return
	}
	if !developer.YearRecapPublicEnabledForViewer(r.Context(), d.DB.Pool, viewer, d.Flags) {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	if !d.loadPublicUser(w, r, targetID) {
		return
	}
	allowHidden := developer.DeveloperPreviewEnabled(r.Context(), d.DB.Pool, viewer)
	var (
		resp yearrecap.Response
		err  error
	)
	if year == nil {
		resp, err = yearrecap.PublicLatest(r.Context(), d.DB.Pool, targetID, allowHidden)
	} else {
		resp, err = yearrecap.PublicByYear(r.Context(), d.DB.Pool, targetID, *year, allowHidden)
	}
	if err != nil {
		if errors.Is(err, yearrecap.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "year recap not found")
			return
		}
		d.Logger.Error("public year recap", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleUserYearRecapLatest(w http.ResponseWriter, r *http.Request) {
	targetID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	d.servePublicYearRecap(w, r, targetID, nil)
}

func (d *Deps) handleUserYearRecapByYear(w http.ResponseWriter, r *http.Request) {
	targetID, err := uuid.Parse(chi.URLParam(r, "user_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "user not found")
		return
	}
	year, ok := parseRecapYear(chi.URLParam(r, "year"))
	if !ok {
		apijson.DetailError(w, http.StatusNotFound, "year recap not found")
		return
	}
	d.servePublicYearRecap(w, r, targetID, &year)
}

func parseMusicKinopoiskID(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimSuffix(raw, ".mp3")
	id, err := strconv.Atoi(raw)
	if err != nil || id < 1 {
		return 0, false
	}
	return id, true
}

func (d *Deps) handleYearRecapMusic(w http.ResponseWriter, r *http.Request) {
	if !d.requireDB(w) {
		return
	}
	if !developer.YearRecapMusicEnabled(r.Context(), d.DB.Pool, nil, d.Flags) {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	kinopoiskID, ok := parseMusicKinopoiskID(chi.URLParam(r, "kinopoisk_id"))
	if !ok {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	key, ok := yearrecap.MusicAssetKey(kinopoiskID)
	if !ok {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	getter := d.reactionObjectGetter()
	if getter == nil {
		apijson.DetailError(w, http.StatusServiceUnavailable, "music storage not configured")
		return
	}
	result, err := getter.GetObject(r.Context(), key)
	if err != nil {
		if errors.Is(err, platforms3.ErrNotConfigured) {
			apijson.DetailError(w, http.StatusServiceUnavailable, "music storage not configured")
			return
		}
		if errors.Is(err, platforms3.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "not found")
			return
		}
		if errors.Is(err, platforms3.ErrUnreachable) {
			apijson.DetailError(w, http.StatusBadGateway, "storage unreachable")
			return
		}
		d.Logger.Error("year recap music", "err", err)
		apijson.DetailError(w, http.StatusBadGateway, "storage unreachable")
		return
	}
	ct := strings.TrimSpace(result.ContentType)
	if ct == "" {
		ct = "audio/mpeg"
	}
	w.Header().Set("Cache-Control", yearrecap.MusicCacheControl)
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(result.Body)
}

func (d *Deps) handleTasteQuizCanPlay(w http.ResponseWriter, r *http.Request) {
	guesserID, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	ownerRaw := strings.TrimSpace(r.URL.Query().Get("owner_id"))
	ownerID, err := uuid.Parse(ownerRaw)
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "owner not found")
		return
	}
	var inviteTok *string
	if t := strings.TrimSpace(r.URL.Query().Get("invite_token")); t != "" {
		inviteTok = &t
	}
	resp, err := tastequiz.CheckCanPlay(r.Context(), d.DB.Queries, guesserID, ownerID, inviteTok)
	if err != nil {
		if errors.Is(err, tastequiz.ErrSelfPlay) {
			apijson.DetailError(w, http.StatusUnprocessableEntity, "cannot play against yourself")
			return
		}
		if errors.Is(err, tastequiz.ErrOwnerNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "owner not found")
			return
		}
		d.Logger.Error("taste quiz can play", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleTasteQuizSession(w http.ResponseWriter, r *http.Request) {
	guesserID, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	sessionID, err := uuid.Parse(chi.URLParam(r, "session_id"))
	if err != nil {
		apijson.DetailError(w, http.StatusNotFound, "session not found")
		return
	}
	resp, err := tastequiz.GetSession(r.Context(), d.DB.Queries, guesserID, sessionID)
	if err != nil {
		if errors.Is(err, tastequiz.ErrSessionNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "session not found")
			return
		}
		if errors.Is(err, tastequiz.ErrForbidden) {
			apijson.DetailError(w, http.StatusForbidden, "forbidden")
			return
		}
		d.Logger.Error("taste quiz session", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleTasteQuizKnowledge(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	direction := tastequiz.KnowledgeDirection(r.URL.Query().Get("direction"))
	if direction != tastequiz.KnowledgeToThem && direction != tastequiz.KnowledgeToMe {
		direction = tastequiz.KnowledgeToThem
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	var cursor *string
	if c := strings.TrimSpace(r.URL.Query().Get("cursor")); c != "" {
		cursor = &c
	}
	resp, err := tastequiz.ListKnowledge(r.Context(), d.DB.Queries, viewerID, direction, cursor, limit)
	if err != nil {
		d.Logger.Error("taste quiz knowledge", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleTasteQuizInvite(w http.ResponseWriter, r *http.Request) {
	guesserID, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	token := chi.URLParam(r, "token")
	resp, err := tastequiz.ResolveInvite(r.Context(), d.DB.Queries, token, &guesserID)
	if err != nil {
		if errors.Is(err, tastequiz.ErrInviteNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "invite not found")
			return
		}
		d.Logger.Error("taste quiz invite", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, resp)
}

func (d *Deps) handleFeedPostByID(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	postID, err := strconv.Atoi(chi.URLParam(r, "post_id"))
	if err != nil || postID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "feed post not found")
		return
	}
	item, err := feedposts.GetFeedItem(r.Context(), d.DB.Pool, postID, viewerID)
	if err != nil {
		if errors.Is(err, feedposts.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "feed post not found")
			return
		}
		d.Logger.Error("feed post", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, item)
}

func (d *Deps) handleFeedPostComments(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	postID, err := strconv.Atoi(chi.URLParam(r, "post_id"))
	if err != nil || postID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "feed post not found")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	var cursor *int
	if c := strings.TrimSpace(r.URL.Query().Get("cursor")); c != "" {
		n, err := strconv.Atoi(c)
		if err == nil && n >= 1 {
			cursor = &n
		}
	}
	page, err := feedposts.ListComments(r.Context(), d.DB.Pool, viewerID, postID, nil, cursor, limit, true)
	if err != nil {
		if errors.Is(err, feedposts.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "feed post not found")
			return
		}
		d.Logger.Error("feed post comments", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleFeedPostCommentReplies(w http.ResponseWriter, r *http.Request) {
	viewerID, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	postID, err := strconv.Atoi(chi.URLParam(r, "post_id"))
	if err != nil || postID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "feed post not found")
		return
	}
	commentID, err := strconv.Atoi(chi.URLParam(r, "comment_id"))
	if err != nil || commentID < 1 {
		apijson.DetailError(w, http.StatusNotFound, "comment not found")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	var cursor *int
	if c := strings.TrimSpace(r.URL.Query().Get("cursor")); c != "" {
		n, err := strconv.Atoi(c)
		if err == nil && n >= 1 {
			cursor = &n
		}
	}
	page, err := feedposts.ListComments(r.Context(), d.DB.Pool, viewerID, postID, &commentID, cursor, limit, false)
	if err != nil {
		if errors.Is(err, feedposts.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "feed post not found")
			return
		}
		if errors.Is(err, feedposts.ErrCommentNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "comment not found")
			return
		}
		d.Logger.Error("feed post comment replies", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleFeedPostMedia(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimPrefix(chi.URLParam(r, "*"), "/")
	if !feedposts.IsSafeMediaKey(raw) {
		apijson.DetailError(w, http.StatusNotFound, "not found")
		return
	}
	getter := d.reactionObjectGetter()
	if getter == nil {
		apijson.DetailError(w, http.StatusServiceUnavailable, "media proxy not configured")
		return
	}
	result, err := getter.GetObject(r.Context(), strings.TrimLeft(raw, "/"))
	if err != nil {
		if errors.Is(err, platforms3.ErrNotConfigured) {
			apijson.DetailError(w, http.StatusServiceUnavailable, "media proxy not configured")
			return
		}
		if errors.Is(err, platforms3.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "not found")
			return
		}
		if errors.Is(err, platforms3.ErrUnreachable) {
			apijson.DetailError(w, http.StatusBadGateway, "storage unreachable")
			return
		}
		d.Logger.Error("feed post media", "err", err)
		apijson.DetailError(w, http.StatusBadGateway, "storage unreachable")
		return
	}
	ct := strings.TrimSpace(result.ContentType)
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(result.Body)
}
