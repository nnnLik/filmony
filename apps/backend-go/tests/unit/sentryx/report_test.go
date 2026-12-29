package sentryx_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/filmony/filmony/backend-go/internal/platform/sentryx"
)

func TestShouldReport(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"canceled", context.Canceled, false},
		{"deadline", context.DeadlineExceeded, false},
		{"wrapped canceled", fmt.Errorf("query: %w", context.Canceled), false},
		{"other", errors.New("db unavailable"), true},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := sentryx.ShouldReport(tc.err); got != tc.want {
				t.Fatalf("ShouldReport(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
