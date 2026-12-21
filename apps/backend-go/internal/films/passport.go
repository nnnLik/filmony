package films

import (
	"encoding/json"
	"strconv"
	"strings"
)

// RecommendationItem matches FilmRecommendationItemResponse.
type RecommendationItem struct {
	Title     string `json:"title"`
	FilmID    *int   `json:"film_id"`
	InCatalog bool   `json:"in_catalog"`
}

func extractYouTubeTrailerURL(snapshot []byte) *string {
	if len(snapshot) == 0 {
		return nil
	}
	var root map[string]any
	if err := json.Unmarshal(snapshot, &root); err != nil {
		return nil
	}
	videos, _ := root["videos"].(map[string]any)
	if videos == nil {
		return nil
	}
	results, _ := videos["results"].([]any)
	if results == nil {
		return nil
	}
	var trailers []map[string]any
	for _, item := range results {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if m["site"] != "YouTube" || m["type"] != "Trailer" {
			continue
		}
		key, _ := m["key"].(string)
		if strings.TrimSpace(key) == "" {
			continue
		}
		trailers = append(trailers, m)
	}
	if len(trailers) == 0 {
		return nil
	}
	selected := trailers[0]
	for _, t := range trailers {
		if t["official"] == true {
			selected = t
			break
		}
	}
	keyRaw, _ := selected["key"].(string)
	key := strings.TrimSpace(keyRaw)
	if key == "" {
		return nil
	}
	url := "https://www.youtube.com/watch?v=" + key
	return &url
}

func extractRUWatchProviderNames(snapshot []byte) []string {
	if len(snapshot) == 0 {
		return []string{}
	}
	var root map[string]any
	if err := json.Unmarshal(snapshot, &root); err != nil {
		return []string{}
	}
	watchProviders, _ := root["watch/providers"].(map[string]any)
	if watchProviders == nil {
		return []string{}
	}
	results, _ := watchProviders["results"].(map[string]any)
	if results == nil {
		return []string{}
	}
	ru, _ := results["RU"].(map[string]any)
	if ru == nil {
		return []string{}
	}
	buckets := []string{"flatrate", "rent", "buy"}
	seen := map[string]struct{}{}
	var names []string
	for _, bucket := range buckets {
		entries, _ := ru[bucket].([]any)
		for _, e := range entries {
			m, ok := e.(map[string]any)
			if !ok {
				continue
			}
			name, _ := m["provider_name"].(string)
			name = strings.TrimSpace(name)
			if name == "" {
				continue
			}
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			names = append(names, name)
		}
	}
	if names == nil {
		return []string{}
	}
	return names
}

type tmdbRecEntry struct {
	title  string
	tmdbID *int
}

func extractTmdbRecommendationEntries(snapshot []byte, limit int) []tmdbRecEntry {
	if len(snapshot) == 0 {
		return nil
	}
	var root map[string]any
	if err := json.Unmarshal(snapshot, &root); err != nil {
		return nil
	}
	recs, _ := root["recommendations"].(map[string]any)
	if recs == nil {
		return nil
	}
	results, _ := recs["results"].([]any)
	var entries []tmdbRecEntry
	for _, item := range results {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		title, _ := m["title"].(string)
		title = strings.TrimSpace(title)
		if title == "" {
			continue
		}
		var tmdbID *int
		switch id := m["id"].(type) {
		case float64:
			v := int(id)
			tmdbID = &v
		case string:
			// parse digits only handled below
		}
		if tmdbID == nil {
			if s, ok := m["id"].(string); ok {
				if v, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
					tmdbID = &v
				}
			}
		}
		entries = append(entries, tmdbRecEntry{title: title, tmdbID: tmdbID})
		if len(entries) >= limit {
			break
		}
	}
	return entries
}
