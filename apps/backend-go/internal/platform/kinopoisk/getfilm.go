package kinopoisk

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// FilmPayload is GET /v2.2/films/{id}.
type FilmPayload struct {
	KinopoiskID      int
	Title            string
	Year             *int
	PosterURL        *string
	Genres           []string
	ShortDescription *string
	Description      *string
	ImdbID           *string
}

// GetFilm loads one title from Kinopoisk.
func (c *Client) GetFilm(kinopoiskID int) (FilmPayload, error) {
	if c == nil || c.apiKey == "" || c.baseURL == "" {
		return FilmPayload{}, &TransportError{Msg: "kinopoisk is not configured"}
	}
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/v2.2/films/%d", c.baseURL, kinopoiskID), nil)
	if err != nil {
		return FilmPayload{}, &TransportError{Msg: "failed to fetch kinopoisk film"}
	}
	req.Header.Set("X-API-KEY", c.apiKey)
	resp, err := c.http.Do(req)
	if err != nil {
		return FilmPayload{}, &TransportError{Msg: "failed to fetch kinopoisk film"}
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return FilmPayload{}, &TransportError{Msg: fmt.Sprintf("kinopoisk returned %d", resp.StatusCode)}
	}
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return FilmPayload{}, &TransportError{Msg: "invalid kinopoisk response"}
	}
	title := firstString(raw, "nameRu", "nameOriginal", "nameEn")
	if title == "" {
		return FilmPayload{}, &TransportError{Msg: "kinopoisk title is missing"}
	}
	var year *int
	switch y := raw["year"].(type) {
	case float64:
		yi := int(y)
		year = &yi
	case string:
		if n, err := strconv.Atoi(y); err == nil {
			year = &n
		}
	}
	return FilmPayload{
		KinopoiskID:      kinopoiskID,
		Title:            title,
		Year:             year,
		PosterURL:        strPtr(firstString(raw, "posterUrl")),
		Genres:           nameList(raw["genres"]),
		ShortDescription: strPtr(firstString(raw, "shortDescription")),
		Description:      strPtr(firstString(raw, "description")),
		ImdbID:           strPtr(firstString(raw, "imdbId")),
	}, nil
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

func nameList(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		row, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if name, ok := row["genre"].(string); ok && name != "" {
			out = append(out, name)
		}
	}
	return out
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
