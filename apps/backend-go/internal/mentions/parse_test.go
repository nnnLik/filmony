package mentions

import "testing"

func TestSlugPattern(t *testing.T) {
	if !slugRE.MatchString("u83128ffb7116") {
		t.Fatal("expected valid slug")
	}
	if slugRE.MatchString("") || slugRE.MatchString("bad space") {
		t.Fatal("expected invalid slug")
	}
}
