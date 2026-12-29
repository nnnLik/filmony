package mediaproxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxPosterBytes = 10 << 20

var ErrDisallowedHost = errors.New("disallowed poster host")

var allowedPosterHosts = map[string]struct{}{
	"kinopoiskapiunofficial.tech":     {},
	"www.kinopoiskapiunofficial.tech": {},
	"st.kp.yandex.net":                {},
	"www.st.kp.yandex.net":            {},
	"avatars.mds.yandex.net":          {},
	"www.avatars.mds.yandex.net":      {},
}

// AllowedPosterHost reports whether host is permitted for poster proxy fetches.
func AllowedPosterHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if i := strings.Index(h, ":"); i >= 0 {
		h = h[:i]
	}
	_, ok := allowedPosterHosts[h]
	return ok
}

// ParsePosterSource validates src is an https URL on an allowlisted host.
func ParsePosterSource(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty src")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "https" {
		return nil, fmt.Errorf("https required")
	}
	if u.User != nil {
		return nil, fmt.Errorf("userinfo not allowed")
	}
	if !AllowedPosterHost(u.Hostname()) {
		return nil, ErrDisallowedHost
	}
	if strings.TrimSpace(u.Host) == "" {
		return nil, fmt.Errorf("missing host")
	}
	return u, nil
}

func validateRedirectURL(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return errors.New("too many redirects")
	}
	if req.URL.Scheme != "https" {
		return fmt.Errorf("redirect not https")
	}
	if !AllowedPosterHost(req.URL.Hostname()) {
		return ErrDisallowedHost
	}
	return nil
}

var defaultPosterClient = &http.Client{
	Timeout:       15 * time.Second,
	CheckRedirect: validateRedirectURL,
}

// DefaultPosterClient returns the shared outbound client for poster fetches.
func DefaultPosterClient() *http.Client {
	return defaultPosterClient
}

// FetchPoster downloads bytes from an already-validated poster URL.
func FetchPoster(ctx context.Context, client *http.Client, u *url.URL) ([]byte, string, error) {
	if client == nil {
		client = DefaultPosterClient()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, "", err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("upstream status %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxPosterBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(body) > maxPosterBytes {
		return nil, "", fmt.Errorf("poster too large")
	}
	ct := strings.TrimSpace(res.Header.Get("Content-Type"))
	if ct == "" {
		ct = "application/octet-stream"
	}
	return body, ct, nil
}
