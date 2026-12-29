package ratingcontrast_test

import (
	"testing"

	"github.com/filmony/filmony/backend-go/internal/ratingcontrast"
)

func f64(v float64) *float64 { return &v }

func TestComputeAgreementAndComparedCount(t *testing.T) {
	ins := ratingcontrast.Compute([]ratingcontrast.Row{
		{UserRating: 8, RatingKinopoisk: f64(7.5), FilmID: 1, FilmTitle: "A", CardID: 1},
		{UserRating: 6, RatingKinopoisk: f64(8), FilmID: 2, FilmTitle: "B", CardID: 2},
		{UserRating: 9, RatingKinopoisk: f64(5), FilmID: 3, FilmTitle: "C", CardID: 3},
	})
	if ins.ComparedCount != 3 {
		t.Fatalf("compared=%d, want 3", ins.ComparedCount)
	}
	if ins.KinopoiskHigherCount != 1 {
		t.Fatalf("higher=%d, want 1", ins.KinopoiskHigherCount)
	}
	if ins.KinopoiskLowerCount != 1 {
		t.Fatalf("lower=%d, want 1", ins.KinopoiskLowerCount)
	}
	if ins.AgreementPercent != 33.3 {
		t.Fatalf("agreement=%v, want 33.3", ins.AgreementPercent)
	}
}

func TestComputeFallsBackToIMDB(t *testing.T) {
	ins := ratingcontrast.Compute([]ratingcontrast.Row{
		{UserRating: 7, RatingIMDB: f64(7), FilmID: 1, FilmTitle: "A", CardID: 1},
	})
	if ins.ComparedCount != 1 {
		t.Fatalf("compared=%d, want 1", ins.ComparedCount)
	}
	if ins.AvgDeltaIMDB == nil || *ins.AvgDeltaIMDB != 0 {
		t.Fatalf("imdb avg=%v, want 0", ins.AvgDeltaIMDB)
	}
}
