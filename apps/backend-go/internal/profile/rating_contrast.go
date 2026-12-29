package profile

import (
	"math"

	"github.com/filmony/filmony/backend-go/internal/ratingcontrast"
)

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

type contrastRow struct {
	userRating      float64
	ratingKinopoisk *float64
	ratingIMDB      *float64
	filmID          int
	filmTitle       string
	cardID          int
}

func computeRatingContrast(rows []contrastRow) RatingContrastInsights {
	in := make([]ratingcontrast.Row, 0, len(rows))
	for _, row := range rows {
		in = append(in, ratingcontrast.Row{
			UserRating:      row.userRating,
			RatingKinopoisk: row.ratingKinopoisk,
			RatingIMDB:      row.ratingIMDB,
			FilmID:          row.filmID,
			FilmTitle:       row.filmTitle,
			CardID:          row.cardID,
		})
	}
	ins := ratingcontrast.Compute(in)
	return RatingContrastInsights{
		KinopoiskComparedCount:   ins.KinopoiskComparedCount,
		KinopoiskHigherCount:     ins.KinopoiskHigherCount,
		KinopoiskLowerCount:      ins.KinopoiskLowerCount,
		KinopoiskBiggestPositive: mapOutlier(ins.KinopoiskBiggestPositive),
		KinopoiskBiggestNegative: mapOutlier(ins.KinopoiskBiggestNegative),
		IMDBComparedCount:        ins.IMDBComparedCount,
		IMDBHigherCount:          ins.IMDBHigherCount,
		IMDBLowerCount:           ins.IMDBLowerCount,
		IMDBBiggestPositive:      mapOutlier(ins.IMDBBiggestPositive),
		IMDBBiggestNegative:      mapOutlier(ins.IMDBBiggestNegative),
		AvgDeltaKinopoisk:        ins.AvgDeltaKinopoisk,
		AvgDeltaIMDB:             ins.AvgDeltaIMDB,
		BiggestGap:               mapBiggestGap(ins.BiggestGap),
		AgreementPercent:         ins.AgreementPercent,
		ContrarianCount:          ins.ContrarianCount,
		ComparedCount:            ins.ComparedCount,
	}
}

func mapOutlier(o *ratingcontrast.Outlier) *RatingContrastOutlier {
	if o == nil {
		return nil
	}
	return &RatingContrastOutlier{
		CardID: o.CardID, FilmID: o.FilmID, FilmTitle: o.FilmTitle,
		UserRating: o.UserRating, ExternalRating: o.ExternalRating, Delta: o.Delta,
	}
}

func mapBiggestGap(g *ratingcontrast.BiggestGap) *RatingContrastBiggestGap {
	if g == nil {
		return nil
	}
	return &RatingContrastBiggestGap{
		FilmTitle: g.FilmTitle,
		FilmID:    g.FilmID,
		CardID:    g.CardID,
		Gap:       g.Gap,
	}
}
