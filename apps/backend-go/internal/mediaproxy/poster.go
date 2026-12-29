package mediaproxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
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

var cgnatNet = func() *net.IPNet {
	_, n, err := net.ParseCIDR("100.64.0.0/10")
	if err != nil {
		panic(err)
	}
	return n
}()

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
	if req.URL == nil {
		return fmt.Errorf("redirect missing url")
	}
	if req.URL.User != nil {
		return fmt.Errorf("userinfo not allowed")
	}
	if req.URL.Scheme != "https" {
		return fmt.Errorf("redirect not https")
	}
	if !AllowedPosterHost(req.URL.Hostname()) {
		return ErrDisallowedHost
	}
	return nil
}

func isBlockedPosterIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	if v4 := ip.To4(); v4 != nil && cgnatNet.Contains(v4) {
		return true
	}
	return false
}

func posterDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	if ip := net.ParseIP(host); ip != nil {
		if !AllowedPosterHost(host) {
			return nil, ErrDisallowedHost
		}
		if isBlockedPosterIP(ip) {
			return nil, fmt.Errorf("blocked poster address")
		}
		var d net.Dialer
		return d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
	}
	if !AllowedPosterHost(host) {
		return nil, ErrDisallowedHost
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("no addresses for poster host")
	}
	for _, resolved := range ips {
		if isBlockedPosterIP(resolved.IP) {
			return nil, fmt.Errorf("blocked poster address")
		}
	}
	var d net.Dialer
	return d.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
}

var defaultPosterClient = &http.Client{
	Timeout:       15 * time.Second,
	CheckRedirect: validateRedirectURL,
	Transport:     posterTransport(),
}

func posterTransport() *http.Transport {
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return &http.Transport{DialContext: posterDialContext}
	}
	t := base.Clone()
	t.DialContext = posterDialContext
	return t
}

// DefaultPosterClient returns the shared outbound client for poster fetches.
func DefaultPosterClient() *http.Client {
	return defaultPosterClient
}

func safePosterRequestURL(u *url.URL) (*url.URL, error) {
	if u == nil {
		return nil, fmt.Errorf("nil poster url")
	}
	safe, err := ParsePosterSource(u.String())
	if err != nil {
		return nil, err
	}
	return &url.URL{
		Scheme:   "https",
		Host:     safe.Host,
		Path:     safe.Path,
		RawPath:  safe.RawPath,
		RawQuery: safe.RawQuery,
	}, nil
}

// FetchPoster downloads bytes from an already-validated poster URL.
func FetchPoster(ctx context.Context, client *http.Client, u *url.URL) ([]byte, string, error) {
	safeURL, err := safePosterRequestURL(u)
	if err != nil {
		return nil, "", err
	}
	if client == nil {
		client = DefaultPosterClient()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, safeURL.String(), nil)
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
