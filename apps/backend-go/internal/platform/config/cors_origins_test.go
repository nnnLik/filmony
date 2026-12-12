package config

import (
	"reflect"
	"testing"
)

func TestParseCORSAllowOriginsJSONList(t *testing.T) {
	got := parseCORSAllowOrigins(`["https://filmony.admin-garbata.lol","https://filmony.rslmakhmudov.workers.dev"]`)
	want := []string{"https://filmony.admin-garbata.lol", "https://filmony.rslmakhmudov.workers.dev"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v", got)
	}
}

func TestParseCORSAllowOriginsEmptyUsesDefaults(t *testing.T) {
	got := parseCORSAllowOrigins("")
	if len(got) < 2 {
		t.Fatalf("expected defaults, got %#v", got)
	}
	found := false
	for _, o := range got {
		if o == "https://filmony.admin-garbata.lol" {
			found = true
		}
	}
	if !found {
		t.Fatalf("prod SPA origin missing: %#v", got)
	}
}
