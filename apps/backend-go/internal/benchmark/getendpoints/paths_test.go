package getendpoints

import (
	"strings"
	"testing"
)

func TestCollectGETPathTemplates_includesAPIAndHealth(t *testing.T) {
	paths := CollectGETPathTemplates()
	if len(paths) < 10 {
		t.Fatalf("expected many paths, got %d", len(paths))
	}
	hasHello := false
	hasHealth := false
	for _, p := range paths {
		if strings.HasSuffix(p, "/hello") || p == "/api/hello" {
			hasHello = true
		}
		if p == "/health/ready" {
			hasHealth = true
		}
		if strings.Contains(p, "FROM feed_post fp AND") {
			t.Fatalf("bad path %q", p)
		}
	}
	if !hasHello {
		t.Fatal("missing hello route")
	}
	if !hasHealth {
		t.Fatal("missing /health/ready")
	}
}

func TestIterationsShortProfile(t *testing.T) {
	if got := IterationsForPath("/api/me/bootstrap", "short", 50); got != 3 {
		t.Fatalf("bootstrap %d", got)
	}
	if got := IterationsForPath("/api/cards/1/comments", "short", 50); got != 5 {
		t.Fatalf("comments %d", got)
	}
	if got := IterationsForPath("/api/hello", "short", 50); got != 15 {
		t.Fatalf("hello %d", got)
	}
}
