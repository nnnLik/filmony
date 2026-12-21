package reactions_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/reactions"
)

func TestIsSafeAssetKey(t *testing.T) {
	tests := []struct {
		key  string
		want bool
	}{
		{"reactions/pepe", false},
		{"reactions/unknown/cat.png", false},
		{"reactions/pepe/9137-gasp.png", true},
		{"reactions/pepe/../secret.png", false},
		{"reactions/pepe/file.exe", false},
	}
	for _, tc := range tests {
		if got := reactions.IsSafeAssetKey(tc.key); got != tc.want {
			t.Errorf("IsSafeAssetKey(%q) = %v, want %v", tc.key, got, tc.want)
		}
	}
}
