package getendpoints

import "strings"

// Short-profile iteration counts (match infra/scripts/prod_benchmark_get_endpoints.py).
var (
	heavyPathSubstrings = []string{
		"/media/",
		".mp3",
		"/bootstrap",
		"community-cards",
		"/comments",
		"/search",
	}
	superHeavyExact = map[string]struct{}{
		"/api/cards/feed":     {},
		"/api/me/bootstrap": {},
	}
)

const requestTimeoutSeconds = 45

// IterationsForPath returns iteration count for a path template.
func IterationsForPath(template, profile string, defaultIter int) int {
	if profile == "short" {
		if _, ok := superHeavyExact[template]; ok {
			return 3
		}
		for _, sub := range heavyPathSubstrings {
			if strings.Contains(template, sub) {
				return 5
			}
		}
		if strings.Contains(template, "/feed") || strings.Contains(template, "year-recap") {
			return 5
		}
		return 15
	}
	return defaultIter
}