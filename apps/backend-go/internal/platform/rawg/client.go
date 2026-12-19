package rawg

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

// TransportError wraps RAWG HTTP or parse failures with a safe message.
type TransportError struct {
	Msg string
}

func (e *TransportError) Error() string {
	return e.Msg
}

// Client calls RAWG REST API.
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

// GameListItem is a minimal RAWG game row from search.
type GameListItem struct {
	ID              int
	Slug            *string
	Name            string
	Released        *string
	BackgroundImage *string
}

// GamesSearchResponse is GET /games list body.
type GamesSearchResponse struct {
	Count    int
	NextURL  *string
	Results  []GameListItem
}

// GamesSearchParams mirrors search query params used by catalog search.
type GamesSearchParams struct {
	Search   string
	Page     int
	PageSize int
}

// SearchGames performs GET /games with search filters.
func (c *Client) SearchGames(params GamesSearchParams) (GamesSearchResponse, error) {
	u, err := url.Parse(c.baseURL + "/games")
	if err != nil {
		return GamesSearchResponse{}, &TransportError{Msg: err.Error()}
	}
	q := u.Query()
	q.Set("key", c.apiKey)
	if params.Search != "" {
		q.Set("search", params.Search)
	}
	if params.Page > 0 {
		q.Set("page", strconv.Itoa(params.Page))
	}
	if params.PageSize > 0 {
		q.Set("page_size", strconv.Itoa(params.PageSize))
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return GamesSearchResponse{}, &TransportError{Msg: err.Error()}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return GamesSearchResponse{}, &TransportError{Msg: fmt.Sprintf("RAWG games search: upstream request failed (%T)", err)}
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return GamesSearchResponse{}, &TransportError{
			Msg: fmt.Sprintf("RAWG games search: unexpected status %d", resp.StatusCode),
		}
	}

	var doc struct {
		Count    int              `json:"count"`
		Next     *string          `json:"next"`
		Previous *string          `json:"previous"`
		Results  []map[string]any `json:"results"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return GamesSearchResponse{}, &TransportError{Msg: "RAWG games search: invalid json response"}
	}
	out := GamesSearchResponse{Count: doc.Count, NextURL: doc.Next}
	for _, row := range doc.Results {
		item, err := parseGameListItem(row)
		if err != nil {
			return GamesSearchResponse{}, &TransportError{
				Msg: fmt.Sprintf("RAWG games search: failed to parse RAWG games search response (%v)", err),
			}
		}
		out.Results = append(out.Results, item)
	}
	return out, nil
}

func parseGameListItem(d map[string]any) (GameListItem, error) {
	idRaw, ok := d["id"]
	if !ok {
		return GameListItem{}, fmt.Errorf("missing id")
	}
	var id int
	switch v := idRaw.(type) {
	case float64:
		id = int(v)
	case json.Number:
		n, _ := v.Int64()
		id = int(n)
	default:
		return GameListItem{}, fmt.Errorf("bad id")
	}
	name, _ := d["name"].(string)
	return GameListItem{
		ID:              id,
		Slug:            optionalString(d, "slug"),
		Name:            name,
		Released:        optionalString(d, "released"),
		BackgroundImage: optionalString(d, "background_image"),
	}, nil
}

// GameDetail is GET /games/{id} for persisted catalog enrichment.
type GameDetail struct {
	ID              int
	Description     *string
	DescriptionRaw  *string
}

// GetGame fetches a single game by RAWG id.
func (c *Client) GetGame(rawgID int) (GameDetail, error) {
	u, err := url.Parse(fmt.Sprintf("%s/games/%d", c.baseURL, rawgID))
	if err != nil {
		return GameDetail{}, &TransportError{Msg: err.Error()}
	}
	q := u.Query()
	q.Set("key", c.apiKey)
	u.RawQuery = q.Encode()
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return GameDetail{}, &TransportError{Msg: err.Error()}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return GameDetail{}, &TransportError{Msg: fmt.Sprintf("RAWG game detail: upstream request failed (%T)", err)}
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return GameDetail{}, &TransportError{
			Msg: fmt.Sprintf("RAWG game detail: unexpected status %d", resp.StatusCode),
		}
	}
	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		return GameDetail{}, &TransportError{Msg: "RAWG game detail: invalid json response"}
	}
	idRaw, ok := doc["id"]
	if !ok {
		return GameDetail{}, &TransportError{Msg: "RAWG game detail: missing id"}
	}
	var id int
	switch v := idRaw.(type) {
	case float64:
		id = int(v)
	case json.Number:
		n, _ := v.Int64()
		id = int(n)
	default:
		return GameDetail{}, &TransportError{Msg: "RAWG game detail: bad id"}
	}
	detail := GameDetail{ID: id, Description: optionalString(doc, "description"), DescriptionRaw: optionalString(doc, "description_raw")}
	return detail, nil
}

// PreferredDescription returns plain text preferring description_raw over HTML description.
func (g GameDetail) PreferredDescription() *string {
	if g.DescriptionRaw != nil && strings.TrimSpace(*g.DescriptionRaw) != "" {
		s := strings.TrimSpace(*g.DescriptionRaw)
		return &s
	}
	if g.Description != nil && strings.TrimSpace(*g.Description) != "" {
		s := strings.TrimSpace(*g.Description)
		return &s
	}
	return nil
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