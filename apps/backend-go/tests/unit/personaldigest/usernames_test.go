package personaldigest_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/personaldigest"
)

func TestParseOnlyUsernames(t *testing.T) {
	t.Parallel()
	got := personaldigest.ParseOnlyUsernames("makhm_ra,Other")
	if len(got) != 2 || got[0] != "makhm_ra" {
		t.Fatalf("unexpected parse: %#v", got)
	}
	if personaldigest.ParseOnlyUsernames("  ") != nil {
		t.Fatal("expected nil for blank env")
	}
}

func TestMergeOnlyUsernames(t *testing.T) {
	t.Parallel()
	got := personaldigest.MergeOnlyUsernames([]string{"from_flag"}, "a,b")
	if len(got) != 3 {
		t.Fatalf("expected 3 entries, got %#v", got)
	}
}
