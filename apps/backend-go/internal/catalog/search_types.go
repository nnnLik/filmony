package catalog

// SearchHit is one catalog search row for GET /catalog/search.
type SearchHit struct {
	Provider      string  `json:"provider"`
	ExternalID    string  `json:"external_id"`
	Kind          string  `json:"kind"`
	Title         string  `json:"title"`
	Subtitle      *string `json:"subtitle,omitempty"`
	CoverURL      *string `json:"cover_url,omitempty"`
	CatalogItemID *int    `json:"catalog_item_id,omitempty"`
	FilmID        *int    `json:"film_id,omitempty"`
	Source        string  `json:"source"`
}

// SearchResponse wraps search hits.
type SearchResponse struct {
	Items   []SearchHit `json:"items"`
	HasMore bool        `json:"has_more"`
}

// CandidateHit is one mixed candidate row.
type CandidateHit struct {
	CandidateID   string  `json:"candidate_id"`
	Provider      string  `json:"provider"`
	ExternalID    string  `json:"external_id"`
	Kind          string  `json:"kind"`
	KindHint      *string `json:"kind_hint,omitempty"`
	Title         string  `json:"title"`
	Subtitle      *string `json:"subtitle,omitempty"`
	CoverURL      *string `json:"cover_url,omitempty"`
	CatalogItemID *int    `json:"catalog_item_id,omitempty"`
	FilmID        *int    `json:"film_id,omitempty"`
	Source        string  `json:"source"`
	Degraded      *bool   `json:"degraded,omitempty"`
}

// CandidatesMeta carries degraded provider ids.
type CandidatesMeta struct {
	DegradedSources []string `json:"degraded_sources"`
}

// CandidatesResponse is GET /catalog/candidates body.
type CandidatesResponse struct {
	Items   []CandidateHit `json:"items"`
	HasMore bool           `json:"has_more"`
	Meta    CandidatesMeta `json:"meta"`
}
