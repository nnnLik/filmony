package profile

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
	"time"
)

func TestMovieCardsToCSVBytes_emptyHasBOMAndHeader(t *testing.T) {
	t.Parallel()
	data, err := movieCardsToCSVBytes(nil, map[int][]string{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("\xef\xbb\xbf")) {
		t.Fatal("expected utf-8 bom")
	}
	rows, err := csv.NewReader(strings.NewReader(string(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0][0] != "card_id" {
		t.Fatalf("header %+v", rows[0])
	}
}

func TestCsvSafeFormulaPrefix(t *testing.T) {
	t.Parallel()
	data, err := movieCardsToCSVBytes([]exportCardRow{{
		cardRow: cardRow{
			id: 1, provider: "kinopoisk", filmTitle: strPtr("=SUM(A1)"), watch: "+evil", rating: 8,
		},
		updatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}}, map[int][]string{1: {"tag"}})
	if err != nil {
		t.Fatal(err)
	}
	text := string(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if !strings.Contains(text, "'=SUM(A1)") || !strings.Contains(text, "'+evil") {
		t.Fatalf("csv %q", text)
	}
}

func strPtr(s string) *string { return &s }
