package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/auth"
	"github.com/filmony/filmony/backend-go/internal/feed"
	"github.com/filmony/filmony/backend-go/internal/sse"
)

func (d *Deps) handleGlobalFeed(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if !d.requireDB(w) {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	var cur *string
	if c := strings.TrimSpace(r.URL.Query().Get("cursor")); c != "" {
		cur = &c
	}
	kind := feed.GlobalKind(r.URL.Query().Get("kind"))
	excludeOwn := strings.EqualFold(r.URL.Query().Get("exclude_own"), "true")
	excludeNewsParam := strings.TrimSpace(r.URL.Query().Get("exclude_news"))
	excludeNews := strings.EqualFold(excludeNewsParam, "true") || excludeNewsParam == "1"
	headVer := 0
	if d.FeedHead != nil {
		headVer = d.FeedHead.Current(r.Context())
	}
	page, err := feed.ListGlobal(r.Context(), d.DB.Pool, id, kind, cur, limit, excludeOwn, excludeNews, headVer)
	if err != nil {
		d.Logger.Error("global feed", "err", err)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	apijson.Write(w, http.StatusOK, page)
}

func (d *Deps) handleGlobalFeedEvents(w http.ResponseWriter, r *http.Request) {
	id, ok := auth.UserID(r)
	if !ok {
		apijson.DetailError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	if d.FeedHead == nil {
		apijson.DetailError(w, http.StatusServiceUnavailable, "feed head unavailable")
		return
	}
	release, err := sse.Acquire(id)
	if err != nil {
		apijson.DetailError(w, http.StatusTooManyRequests, "too many event streams")
		return
	}
	defer release()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	updates, initVer, unsub := d.FeedHead.Subscribe(r.Context())
	defer unsub()

	writeFeedHeadSSE(w, initVer)
	if !sse.FlushResponse(w) {
		return
	}

	pingInterval := 25 * time.Second
	if strings.EqualFold(os.Getenv("ENV"), "test") || strings.EqualFold(os.Getenv("APP_ENV"), "test") {
		pingInterval = 2 * time.Second
	}
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case ver, open := <-updates:
			if !open {
				return
			}
			writeFeedHeadSSE(w, ver)
			sse.FlushResponse(w)
		case <-ticker.C:
			_, _ = w.Write([]byte(": ping\n\n"))
			sse.FlushResponse(w)
		}
	}
}

func writeFeedHeadSSE(w http.ResponseWriter, version int) {
	payload, _ := json.Marshal(map[string]int{"version": version})
	_, _ = fmt.Fprintf(w, "data: %s\n\n", payload)
}
