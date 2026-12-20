package medianews_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/medianews"
)

func TestExtractAnchorsFromGuillemets(t *testing.T) {
	got := medianews.ExtractAnchors(`Вышел трейлер «Дюна 3»`)
	if len(got) != 1 || got[0] != "дюна 3" {
		t.Fatalf("ExtractAnchors = %#v, want [дюна 3]", got)
	}
}

func TestShouldClusterQuotedTitleVariants(t *testing.T) {
	a := `Премьера «Мстители: Доктор Дум»`
	b := `"Мстители: Доктор Дум" выходит в прокат`
	if !medianews.ShouldCluster(a, b) {
		t.Fatalf("ShouldCluster(%q, %q) = false, want true", a, b)
	}
}

func TestShouldClusterUnrelatedTitles(t *testing.T) {
	a := `Новый постер «Дюна 3»`
	b := `Фестиваль в Каннах объявил программу`
	if medianews.ShouldCluster(a, b) {
		t.Fatalf("ShouldCluster(%q, %q) = true, want false", a, b)
	}
}

func TestJaccardIdenticalTokens(t *testing.T) {
	tokens := []string{"мстители", "доктор"}
	if got := medianews.Jaccard(tokens, tokens); got != 1 {
		t.Fatalf("Jaccard identical = %v, want 1", got)
	}
}
