package kinopoisk

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// TransportError wraps Kinopoisk HTTP or parse failures.
type TransportError struct {
	Msg string
}

func (e *TransportError) Error() string {
	return e.Msg
}

// Client calls Kinopoisk unofficial API (search-by-keyword).
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// NewClient builds a client with default timeout.
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

// FilmSearchItem is one row from keyword search.
type FilmSearchItem struct {
	KinopoiskID int
	NameRU      *string
	NameEN      *string
	NameOrig    *string
	FilmKind    *string
	Year        *string
	Description *string
	PosterURL   *string
}

// DisplayTitle picks the best localized title.
func (f FilmSearchItem) DisplayTitle() string {
	for _, s := range []*string{f.NameRU, f.NameOrig, f.NameEN} {
		if s != nil && strings.TrimSpace(*s) != "" {
			return strings.TrimSpace(*s)
		}
	}
	return ""
}

// YearInt parses a four-digit year when present.
func (f FilmSearchItem) YearInt() *int {
	if f.Year == nil {
		return nil
	}
	chunk := strings.TrimSpace(strings.SplitN(*f.Year, "-", 2)[0])
	if len(chunk) == 4 {
		if y, err := strconv.Atoi(chunk); err == nil {
			return &y
		}
	}
	return nil
}

// FilmSearchResponse is GET /v2.1/films/search-by-keyword.
type FilmSearchResponse struct {
	Keyword                string
	PagesCount             int
	SearchFilmsCountResult int
	Films                  []FilmSearchItem
}

// SearchFilmsByKeyword queries Kinopoisk search API.
func (c *Client) SearchFilmsByKeyword(keyword string, page int) (FilmSearchResponse, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return FilmSearchResponse{Keyword: kw}, nil
	}
	if page < 1 {
		page = 1
	}
	u, err := url.Parse(c.baseURL + "/v2.1/films/search-by-keyword")
	if err != nil {
		return FilmSearchResponse{}, &TransportError{Msg: err.Error()}
	}
	q := u.Query()
	q.Set("keyword", kw)
	q.Set("page", strconv.Itoa(page))
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return FilmSearchResponse{}, &TransportError{Msg: err.Error()}
	}
	req.Header.Set("X-API-KEY", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return FilmSearchResponse{}, &TransportError{Msg: err.Error()}
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return FilmSearchResponse{Keyword: kw}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return FilmSearchResponse{}, &TransportError{
			Msg: fmt.Sprintf("unexpected status %d", resp.StatusCode),
		}
	}

	var doc struct {
		Keyword                string           `json:"keyword"`
		PagesCount             int              `json:"pagesCount"`
		SearchFilmsCountResult int              `json:"searchFilmsCountResult"`
		Films                  []map[string]any `json:"films"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return FilmSearchResponse{}, &TransportError{Msg: "invalid json response"}
	}
	out := FilmSearchResponse{
		Keyword:                doc.Keyword,
		PagesCount:             doc.PagesCount,
		SearchFilmsCountResult: doc.SearchFilmsCountResult,
	}
	for _, row := range doc.Films {
		item, err := parseFilmSearchItem(row)
		if err != nil {
			continue
		}
		out.Films = append(out.Films, item)
	}
	if out.Keyword == "" {
		out.Keyword = kw
	}
	return out, nil
}

func parseFilmSearchItem(d map[string]any) (FilmSearchItem, error) {
	idRaw, ok := d["filmId"]
	if !ok {
		return FilmSearchItem{}, fmt.Errorf("missing filmId")
	}
	var kpID int
	switch v := idRaw.(type) {
	case float64:
		kpID = int(v)
	case json.Number:
		n, _ := v.Int64()
		kpID = int(n)
	default:
		return FilmSearchItem{}, fmt.Errorf("bad filmId")
	}
	return FilmSearchItem{
		KinopoiskID: kpID,
		NameRU:      optionalString(d, "nameRu"),
		NameEN:      optionalString(d, "nameEn"),
		NameOrig:    optionalString(d, "nameOriginal"),
		FilmKind:    optionalString(d, "type"),
		Year:        optionalString(d, "year"),
		Description: optionalString(d, "description"),
		PosterURL:   optionalString(d, "posterUrl"),
	}, nil
}

func optionalString(d map[string]any, key string) *string {
	v, ok := d[key]
	if !ok || v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		return nil
	}
	return &s
}
