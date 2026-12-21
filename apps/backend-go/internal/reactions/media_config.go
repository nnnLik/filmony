package reactions

import "sync"

var (
	mediaMu     sync.RWMutex
	mediaPublic string
	mediaRustfs string
)

// ConfigureMedia sets URL resolution inputs used after Load (matches catalog / asset proxy).
func ConfigureMedia(publicBaseURL, rustfsInternalBaseURL string) {
	mediaMu.Lock()
	defer mediaMu.Unlock()
	mediaPublic = publicBaseURL
	mediaRustfs = rustfsInternalBaseURL
}

func resolveConfigured() (public, rustfs string) {
	mediaMu.RLock()
	defer mediaMu.RUnlock()
	return mediaPublic, mediaRustfs
}

// WithResolvedImageURLs rewrites count image_url fields like ListCatalogGrouped.
func (s Summary) WithResolvedImageURLs() Summary {
	public, rustfs := resolveConfigured()
	if public == "" && rustfs == "" {
		return s
	}
	for i := range s.Counts {
		c := &s.Counts[i]
		var ak *string
		if k := c.AssetKey; k != "" {
			ak = &k
		}
		c.ImageURL = ResolveMediaURL(ak, c.ImageURL, public, rustfs)
	}
	return s
}
