package ratingcontrast

import "math"

// Row is one user rating against optional external scores.
type Row struct {
	UserRating      float64
	RatingKinopoisk *float64
	RatingIMDB      *float64
	FilmID          int
	FilmTitle       string
	CardID          int
}

// Outlier is the largest positive or negative gap for one source.
type Outlier struct {
	CardID         int     `json:"card_id"`
	FilmID         int     `json:"film_id"`
	FilmTitle      string  `json:"film_title"`
	UserRating     float64 `json:"user_rating"`
	ExternalRating float64 `json:"external_rating"`
	Delta          float64 `json:"delta"`
}

// BiggestGap is the largest absolute gap across Kinopoisk and IMDb.
type BiggestGap struct {
	FilmTitle string  `json:"film_title"`
	FilmID    *int    `json:"film_id"`
	CardID    int     `json:"card_id"`
	Gap       float64 `json:"gap"`
}

// Insights is the full contrast summary used by profile stats.
type Insights struct {
	KinopoiskComparedCount   int
	KinopoiskHigherCount     int
	KinopoiskLowerCount      int
	KinopoiskBiggestPositive *Outlier
	KinopoiskBiggestNegative *Outlier
	IMDBComparedCount        int
	IMDBHigherCount          int
	IMDBLowerCount           int
	IMDBBiggestPositive      *Outlier
	IMDBBiggestNegative      *Outlier
	AvgDeltaKinopoisk        *float64
	AvgDeltaIMDB             *float64
	BiggestGap               *BiggestGap
	AgreementPercent         float64
	ContrarianCount          int
	ComparedCount            int
}

const (
	contrastThreshold   = 1.0
	agreementThreshold  = 1.0
	contrarianThreshold = 4.0
)

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

// Compute builds contrast insights from rated rows.
func Compute(rows []Row) Insights {
	ins := Insights{}
	kpCompared, kpHigher, kpLower, kpPos, kpNeg := analyzeSource(rows, func(r Row) *float64 { return r.RatingKinopoisk })
	imdbCompared, imdbHigher, imdbLower, imdbPos, imdbNeg := analyzeSource(rows, func(r Row) *float64 { return r.RatingIMDB })
	ins.KinopoiskComparedCount = kpCompared
	ins.KinopoiskHigherCount = kpHigher
	ins.KinopoiskLowerCount = kpLower
	ins.KinopoiskBiggestPositive = kpPos
	ins.KinopoiskBiggestNegative = kpNeg
	ins.IMDBComparedCount = imdbCompared
	ins.IMDBHigherCount = imdbHigher
	ins.IMDBLowerCount = imdbLower
	ins.IMDBBiggestPositive = imdbPos
	ins.IMDBBiggestNegative = imdbNeg
	ins.ComparedCount = kpCompared
	if ins.ComparedCount == 0 {
		ins.ComparedCount = imdbCompared
	}
	var kpDeltas, imdbDeltas []float64
	for _, row := range rows {
		if row.RatingKinopoisk != nil {
			kpDeltas = append(kpDeltas, round1(row.UserRating-*row.RatingKinopoisk))
		}
		if row.RatingIMDB != nil {
			imdbDeltas = append(imdbDeltas, round1(row.UserRating-*row.RatingIMDB))
		}
	}
	ins.AvgDeltaKinopoisk = averageDelta(kpDeltas)
	ins.AvgDeltaIMDB = averageDelta(imdbDeltas)
	ins.BiggestGap = biggestGap(rows)
	ref := kpDeltas
	if len(ref) == 0 {
		ref = imdbDeltas
	}
	if len(ref) > 0 {
		agree := 0
		contrarian := 0
		for _, d := range ref {
			if math.Abs(d) <= agreementThreshold {
				agree++
			}
			if math.Abs(d) >= contrarianThreshold {
				contrarian++
			}
		}
		ins.AgreementPercent = round1(100 * float64(agree) / float64(len(ref)))
		ins.ContrarianCount = contrarian
	}
	return ins
}

func analyzeSource(rows []Row, get func(Row) *float64) (compared, higher, lower int, pos, neg *Outlier) {
	for _, row := range rows {
		ext := get(row)
		if ext == nil {
			continue
		}
		compared++
		delta := row.UserRating - *ext
		if delta >= contrastThreshold {
			higher++
		} else if delta <= -contrastThreshold {
			lower++
		}
		out := Outlier{
			CardID: row.CardID, FilmID: row.FilmID, FilmTitle: row.FilmTitle,
			UserRating: row.UserRating, ExternalRating: *ext, Delta: round1(delta),
		}
		if delta > 0 && (pos == nil || out.Delta > pos.Delta) {
			copy := out
			pos = &copy
		}
		if delta < 0 && (neg == nil || out.Delta < neg.Delta) {
			copy := out
			neg = &copy
		}
	}
	return compared, higher, lower, pos, neg
}

func averageDelta(deltas []float64) *float64 {
	if len(deltas) == 0 {
		return nil
	}
	sum := 0.0
	for _, d := range deltas {
		sum += d
	}
	v := round1(sum / float64(len(deltas)))
	return &v
}

func biggestGap(rows []Row) *BiggestGap {
	var best *BiggestGap
	bestAbs := 0.0
	for _, row := range rows {
		for _, ext := range []*float64{row.RatingKinopoisk, row.RatingIMDB} {
			if ext == nil {
				continue
			}
			gap := round1(row.UserRating - *ext)
			abs := math.Abs(gap)
			if abs > bestAbs {
				bestAbs = abs
				fid := row.FilmID
				best = &BiggestGap{
					FilmTitle: row.FilmTitle,
					FilmID:    &fid,
					CardID:    row.CardID,
					Gap:       gap,
				}
			}
		}
	}
	return best
}
