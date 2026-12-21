package api

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/filmony/filmony/backend-go/internal/apijson"
)

func (d *Deps) handleSentryTunnel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ingest, ok := d.frontendSentryIngestURL()
	if !ok {
		apijson.DetailError(w, http.StatusServiceUnavailable, "sentry tunnel not configured")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		apijson.DetailError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if len(body) == 0 {
		apijson.DetailError(w, http.StatusBadRequest, "empty body")
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, ingest, strings.NewReader(string(body)))
	if err != nil {
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return
	}
	req.Header.Set("Content-Type", r.Header.Get("Content-Type"))
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/x-sentry-envelope")
	}
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		apijson.DetailError(w, http.StatusBadGateway, "sentry ingest unreachable")
		return
	}
	defer resp.Body.Close()
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, io.LimitReader(resp.Body, 2<<20))
}

func sentryIngestEnvelopeURL(dsn string) (string, bool) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return "", false
	}
	u, err := url.Parse(dsn)
	if err != nil || u.Host == "" {
		return "", false
	}
	projectID := strings.Trim(strings.TrimPrefix(u.Path, "/"), "/")
	if projectID == "" {
		return "", false
	}
	key := ""
	if u.User != nil {
		key = u.User.Username()
	}
	if key == "" {
		return "", false
	}
	scheme := u.Scheme
	if scheme == "" {
		scheme = "https"
	}
	return scheme + "://" + u.Host + "/api/" + projectID + "/envelope/?sentry_version=7&sentry_key=" + url.QueryEscape(key), true
}
