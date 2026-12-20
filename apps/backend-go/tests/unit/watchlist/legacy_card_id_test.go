package watchlist_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/watchlist"
)

func TestParseLegacyCatalogItemCardID(t *testing.T) {
	tests := []struct {
		name    string
		cardID  string
		wantID  int
		wantOK  bool
	}{
		{"legacy catalog id", "642", 642, true},
		{"canonical kinopoisk", "kp:326", 0, false},
		{"rawg prefix", "rawg:123", 0, false},
		{"empty", "", 0, false},
		{"non numeric suffix", "64a2", 0, false},
		{"zero invalid", "0", 0, false},
		{"negative string invalid", "-1", 0, false},
		{"whitespace trimmed", "  99  ", 99, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotID, gotOK := watchlist.ParseLegacyCatalogItemCardID(tt.cardID)
			if gotOK != tt.wantOK || gotID != tt.wantID {
				t.Fatalf("ParseLegacyCatalogItemCardID(%q) = (%d, %v), want (%d, %v)", tt.cardID, gotID, gotOK, tt.wantID, tt.wantOK)
			}
		})
	}
}

func TestLegacyResolutionPlannedLookupKey(t *testing.T) {
	provider := "kinopoisk"
	externalID := "326"
	key := watchlist.PlannedLookupKey(&provider, &externalID, nil)
	if key != "kp:326" {
		t.Fatalf("PlannedLookupKey = %q, want kp:326", key)
	}
	canonical := watchlist.CardIDForKinopoisk(326)
	if canonical != key {
		t.Fatalf("canonical card_id %q should match planned lookup key %q", canonical, key)
	}
}