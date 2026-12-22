package cards_test

import (
	"strings"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/cards"
)

func TestNormalizeCustomTagsTrimsDedupsAndCaps(t *testing.T) {
	_, err := cards.NormalizeCustomTags([]string{"  A ", "a", "B", "", "c", "d", "e", "f"})
	if err == nil {
		t.Fatal("expected error for >5 tags")
	}
	long := strings.Repeat("x", 41)
	_, err = cards.NormalizeCustomTags([]string{long})
	if err == nil {
		t.Fatal("expected error for long tag")
	}
	got, err := cards.NormalizeCustomTags([]string{"  Wow ", "wow", "Nice"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "Wow" || got[1] != "Nice" {
		t.Fatalf("got %#v", got)
	}
}
