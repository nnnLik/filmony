package profile_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/profile"
)

func TestMatchPercentFromJaccardRoundsSimilarity(t *testing.T) {
	if got := profile.MatchPercentFromJaccard(1.0 / 3.0); got != 33 {
		t.Fatalf("1/3 -> %d, want 33", got)
	}
	if got := profile.MatchPercentFromJaccard(0); got != 0 {
		t.Fatalf("0 -> %d, want 0", got)
	}
	if got := profile.MatchPercentFromJaccard(1); got != 100 {
		t.Fatalf("1 -> %d, want 100", got)
	}
}

func TestTitleKeyJaccardFromKeysSharedOverUnion(t *testing.T) {
	sim, shared := profile.TitleKeyJaccardFromKeys(
		[]string{"c:1", "c:2"},
		[]string{"c:1", "c:3"},
	)
	if shared != 1 {
		t.Fatalf("shared %d, want 1", shared)
	}
	if sim != 1.0/3.0 {
		t.Fatalf("similarity %v, want 1/3", sim)
	}
	if got := profile.MatchPercentFromJaccard(sim); got != 33 {
		t.Fatalf("percent %d, want 33", got)
	}
}

func TestTitleKeyJaccardFromKeysEmptyOverlapIsZero(t *testing.T) {
	sim, shared := profile.TitleKeyJaccardFromKeys([]string{"c:1"}, []string{"c:2"})
	if shared != 0 || sim != 0 {
		t.Fatalf("similarity %v shared %d, want 0 0", sim, shared)
	}
}
