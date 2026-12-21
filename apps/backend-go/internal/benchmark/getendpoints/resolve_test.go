package getendpoints

import "testing"

func TestResolvePath_genreSlug(t *testing.T) {
	ctx := ParamContext{Values: map[string]string{
		"genre_slug": "multfilmy",
		"slug":       "collection-slug",
	}}
	got, reason := ResolvePath("/api/genres/{slug}", ctx)
	if reason != "" || got != "/api/genres/multfilmy" {
		t.Fatalf("got %q reason %q", got, reason)
	}
}

func TestResolvePath_missingParam(t *testing.T) {
	_, reason := ResolvePath("/api/cards/{card_id}", ParamContext{Values: map[string]string{}})
	if reason == "" {
		t.Fatal("expected skip reason")
	}
}
