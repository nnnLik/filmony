package catalog

import (
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var (
	ErrBadKinopoiskURL = errors.New("kinopoisk url")
	kpID               = regexp.MustCompile(`/(?:film|series)/(\d+)(?:/|$)`)
	kpHosts            = map[string]struct{}{
		"kinopoisk.ru": {}, "www.kinopoisk.ru": {}, "m.kinopoisk.ru": {},
	}
)

// ParseKinopoiskFilmID extracts a title id from a kinopoisk.ru film URL.
func ParseKinopoiskFilmID(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, ErrBadKinopoiskURL
	}
	u, err := url.Parse(raw)
	if err != nil {
		return 0, ErrBadKinopoiskURL
	}
	host := strings.ToLower(u.Hostname())
	if _, ok := kpHosts[host]; !ok {
		return 0, ErrBadKinopoiskURL
	}
	m := kpID.FindStringSubmatch(u.Path)
	if m == nil {
		return 0, ErrBadKinopoiskURL
	}
	id, err := strconv.Atoi(m[1])
	if err != nil || id < 1 {
		return 0, ErrBadKinopoiskURL
	}
	return id, nil
}
