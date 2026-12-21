//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/platform/kinopoisk"
	"github.com/filmony/filmony/backend-go/internal/platform/rawg"
	"github.com/filmony/filmony/backend-go/tests/integration/support"
)

func mockKinopoiskServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	return httptest.NewServer(handler)
}

func mockRAWGServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	return httptest.NewServer(handler)
}

func newCatalogHarness(t *testing.T, kpHandler, rawgHandler http.HandlerFunc) *support.Harness {
	t.Helper()
	kpSrv := mockKinopoiskServer(t, kpHandler)
	rawgSrv := mockRAWGServer(t, rawgHandler)
	t.Cleanup(kpSrv.Close)
	t.Cleanup(rawgSrv.Close)
	kp := kinopoisk.NewClient(kpSrv.URL, "test-kp-key")
	rg := rawg.NewClient(rawgSrv.URL, "test-rawg-key")
	return support.New(t, support.WithCatalogProviderClients(kp, rg))
}

func TestCatalogSearchRequiresAuth(t *testing.T) {
	h := newCatalogHarness(t,
		func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) },
		func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) },
	)
	resp := h.GET(t, "/api/catalog/search?provider=kinopoisk&q=abc", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestCatalogSearchKinopoiskQueryTooShort(t *testing.T) {
	h := newCatalogHarness(t,
		func(w http.ResponseWriter, _ *http.Request) { t.Fatal("kp should not be called") },
		func(w http.ResponseWriter, _ *http.Request) {},
	)
	_, tok := h.InsertUser(t, 96001)
	resp := h.GET(t, "/api/catalog/search?provider=kinopoisk&q=ab", tok)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestCatalogSearchRawgQueryTooShort(t *testing.T) {
	h := newCatalogHarness(t,
		func(w http.ResponseWriter, _ *http.Request) {},
		func(w http.ResponseWriter, _ *http.Request) { t.Fatal("rawg should not be called") },
	)
	_, tok := h.InsertUser(t, 96002)
	resp := h.GET(t, "/api/catalog/search?provider=rawg&q=abc", tok)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body map[string]string
	decodeJSON(t, resp.Body, &body)
	if body["detail"] != "Query must contain at least 4 non-whitespace characters for RAWG search" {
		t.Fatalf("detail %q", body["detail"])
	}
}

func TestCatalogSearchKinopoiskLocalFilm(t *testing.T) {
	h := newCatalogHarness(t,
		func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keyword":                "cryoapikp",
				"pagesCount":             1,
				"searchFilmsCountResult": 0,
				"films":                  []any{},
			})
		},
		func(w http.ResponseWriter, _ *http.Request) {},
	)
	_, tok := h.InsertUser(t, 96003)
	_, err := h.Pool.Exec(context.Background(), `
INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name)
VALUES (713051, 'CryoApiKp Solo Film Alpha', 2015, '{}', 1, 'Dir')`)
	if err != nil {
		t.Fatalf("seed film: %v", err)
	}

	resp := h.GET(t, "/api/catalog/search?provider=kinopoisk&q=CryoApiKp&limit=10", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			Provider   string `json:"provider"`
			Kind       string `json:"kind"`
			ExternalID string `json:"external_id"`
			Source     string `json:"source"`
		} `json:"items"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Items) < 1 {
		t.Fatal("expected local hit")
	}
	if body.Items[0].ExternalID != "713051" || body.Items[0].Source != "local" {
		t.Fatalf("item %+v", body.Items[0])
	}
}

func TestCatalogSearchKinopoiskRemotePersists(t *testing.T) {
	var seenKeyword string
	h := newCatalogHarness(t,
		func(w http.ResponseWriter, r *http.Request) {
			seenKeyword = r.URL.Query().Get("keyword")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keyword":                "xyz abc",
				"pagesCount":             1,
				"searchFilmsCountResult": 1,
				"films": []map[string]any{
					{
						"filmId":    713099,
						"nameRu":    "Cryo Kp Remote API",
						"year":      "2019",
						"posterUrl": "https://example.com/kp-remote.jpg",
						"type":      "FILM",
					},
				},
			})
		},
		func(w http.ResponseWriter, _ *http.Request) {},
	)
	_, tok := h.InsertUser(t, 96004)
	resp := h.GET(t, "/api/catalog/search?provider=kinopoisk&q=%20%20XyZ%20%20%20AbC%20&limit=5", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if seenKeyword != "xyz abc" {
		t.Fatalf("keyword %q", seenKeyword)
	}
	var filmID int
	err := h.Pool.QueryRow(context.Background(), `
SELECT ci.film_id FROM catalog_item ci WHERE ci.provider = 'kinopoisk' AND ci.external_id = '713099'`).Scan(&filmID)
	if err != nil {
		t.Fatalf("catalog row: %v", err)
	}
}

func TestCatalogSearchRawgRemotePersists(t *testing.T) {
	var seenSearch string
	h := newCatalogHarness(t,
		func(w http.ResponseWriter, _ *http.Request) {},
		func(w http.ResponseWriter, r *http.Request) {
			seenSearch = r.URL.Query().Get("search")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"count": 1, "next": nil, "previous": nil,
				"results": []map[string]any{
					{
						"id": 913002, "slug": "cryo-remote", "name": "Cryo Remote Shard",
						"background_image": "https://example.com/rawg-cover.jpg",
					},
				},
			})
		},
	)
	_, tok := h.InsertUser(t, 96005)
	resp := h.GET(t, "/api/catalog/search?provider=rawg&q=CryoRemoteQwerty&limit=5", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if seenSearch != "cryoremoteqwerty" {
		t.Fatalf("search %q", seenSearch)
	}
	var gameID *int
	err := h.Pool.QueryRow(context.Background(), `
SELECT game_id FROM catalog_item WHERE provider = 'rawg' AND external_id = '913002'`).Scan(&gameID)
	if err != nil || gameID == nil {
		t.Fatalf("game catalog: %v", err)
	}
}

func TestCatalogSearchRawgTransportFailure502(t *testing.T) {
	h := newCatalogHarness(t,
		func(w http.ResponseWriter, _ *http.Request) {},
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		},
	)
	_, tok := h.InsertUser(t, 96006)
	resp := h.GET(t, "/api/catalog/search?provider=rawg&q=CryoRawgFail&limit=5", tok)
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("status %d", resp.StatusCode)
	}
}

func TestCatalogCandidatesMixed(t *testing.T) {
	h := newCatalogHarness(t,
		func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keyword": "mixedcandidates", "pagesCount": 1, "searchFilmsCountResult": 1,
				"films": []map[string]any{
					{"filmId": 714101, "nameRu": "Mixed Candidate Film", "year": "2020", "type": "FILM"},
				},
			})
		},
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("search") != "mixedcandidates" {
				t.Fatalf("search %q", r.URL.Query().Get("search"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"count": 1, "next": nil, "previous": nil,
				"results": []map[string]any{
					{"id": 714102, "name": "Mixed Candidate Game", "released": "2021-01-01",
						"background_image": "https://example.com/game.jpg"},
				},
			})
		},
	)
	_, tok := h.InsertUser(t, 96007)
	resp := h.GET(t, "/api/catalog/candidates?q=MixedCandidates&limit=10", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []struct {
			CandidateID string `json:"candidate_id"`
			Kind        string `json:"kind"`
			KindHint    string `json:"kind_hint"`
			ExternalID  string `json:"external_id"`
		} `json:"items"`
		Meta struct {
			DegradedSources []string `json:"degraded_sources"`
		} `json:"meta"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Meta.DegradedSources) != 0 {
		t.Fatalf("degraded %+v", body.Meta.DegradedSources)
	}
	if len(body.Items) != 2 {
		t.Fatalf("items %+v", body.Items)
	}
	kinds := map[string]bool{}
	for _, it := range body.Items {
		kinds[it.Kind] = true
		if it.KindHint != it.Kind {
			t.Fatalf("kind_hint %+v", it)
		}
		if it.CandidateID == "" {
			t.Fatal("empty candidate_id")
		}
	}
	if !kinds["film"] || !kinds["game"] {
		t.Fatalf("kinds %+v", kinds)
	}
	ids := map[string]bool{}
	for _, it := range body.Items {
		if it.ExternalID == "714101" || it.ExternalID == "714102" {
			ids[it.ExternalID] = true
		}
	}
	if !ids["714101"] || !ids["714102"] {
		t.Fatalf("external ids %+v", ids)
	}
}

func TestCatalogCandidatesQueryTooShortEmpty(t *testing.T) {
	h := newCatalogHarness(t,
		func(w http.ResponseWriter, _ *http.Request) { t.Fatal("no kp") },
		func(w http.ResponseWriter, _ *http.Request) { t.Fatal("no rawg") },
	)
	_, tok := h.InsertUser(t, 96008)
	resp := h.GET(t, "/api/catalog/candidates?q=%20%20ab%20", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Items []any `json:"items"`
		Meta  struct {
			DegradedSources []string `json:"degraded_sources"`
		} `json:"meta"`
		HasMore bool `json:"has_more"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Items) != 0 || body.HasMore {
		t.Fatalf("body %+v", body)
	}
	if len(body.Meta.DegradedSources) != 0 {
		t.Fatalf("degraded %+v", body.Meta.DegradedSources)
	}
}

func TestCatalogCandidatesOneSourceDegraded(t *testing.T) {
	h := newCatalogHarness(t,
		func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keyword": "degradedone", "pagesCount": 1, "searchFilmsCountResult": 0, "films": []any{},
			})
		},
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		},
	)
	_, tok := h.InsertUser(t, 96009)
	resp := h.GET(t, "/api/catalog/candidates?q=DegradedOne&limit=5", tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body struct {
		Meta struct {
			DegradedSources []string `json:"degraded_sources"`
		} `json:"meta"`
	}
	decodeJSON(t, resp.Body, &body)
	if len(body.Meta.DegradedSources) != 1 || body.Meta.DegradedSources[0] != "rawg" {
		t.Fatalf("degraded %+v", body.Meta.DegradedSources)
	}
}

func TestCatalogSearchKinopoiskNormalizedPassesToAPI(t *testing.T) {
	var page string
	h := newCatalogHarness(t,
		func(w http.ResponseWriter, r *http.Request) {
			page = r.URL.Query().Get("page")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keyword": "test", "pagesCount": 1, "searchFilmsCountResult": 0, "films": []any{},
			})
		},
		func(w http.ResponseWriter, _ *http.Request) {},
	)
	_, tok := h.InsertUser(t, 96010)
	resp := h.GET(t, "/api/catalog/search?provider=kinopoisk&q=foo&page="+strconv.Itoa(2), tok)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if page != "2" {
		t.Fatalf("page %q", page)
	}
}
