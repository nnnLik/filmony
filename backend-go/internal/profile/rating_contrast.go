package profile

import "math"

type contrastRow struct {
	userRating       float64
	ratingKinopoisk  *float64
	ratingIMDB       *float64
	filmID           int
	filmTitle        string
	cardID           int
}

const (
	contrastThreshold   = 1.0
	agreementThreshold  = 1.0
	contrarianThreshold = 4.0
)

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func computeRatingContrast(rows []contrastRow) RatingContrastInsights {
	ins := RatingContrastInsights{}
	kpCompared, kpHigher, kpLower, kpPos, kpNeg := analyzeSource(rows, func(r contrastRow) *float64 { return r.ratingKinopoisk })
	imdbCompared, imdbHigher, imdbLower, imdbPos, imdbNeg := analyzeSource(rows, func(r contrastRow) *float64 { return r.ratingIMDB })
	ins.KinopoiskComparedCount = kpCompared
	ins.KinopoiskHigherCount = kpHigher
	ins.KinopoiskLowerCount = kpLower
	ins.KinopoiskBiggestPositive = outlierPtr(kpPos)
	ins.KinopoiskBiggestNegative = outlierPtr(kpNeg)
	ins.IMDBComparedCount = imdbCompared
	ins.IMDBHigherCount = imdbHigher
	ins.IMDBLowerCount = imdbLower
	ins.IMDBBiggestPositive = outlierPtr(imdbPos)
	ins.IMDBBiggestNegative = outlierPtr(imdbNeg)
	ins.ComparedCount = kpCompared
	if ins.ComparedCount == 0 {
		ins.ComparedCount = imdbCompared
	}
	var kpDeltas, imdbDeltas []float64
	for _, row := range rows {
		if row.ratingKinopoisk != nil {
			kpDeltas = append(kpDeltas, round1(row.userRating-*row.ratingKinopoisk))
		}
		if row.ratingIMDB != nil {
			imdbDeltas = append(imdbDeltas, round1(row.userRating-*row.ratingIMDB))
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

func analyzeSource(rows []contrastRow, get func(contrastRow) *float64) (compared, higher, lower int, pos, neg *RatingContrastOutlier) {
	for _, row := range rows {
		ext := get(row)
		if ext == nil {
			continue
		}
		compared++
		delta := row.userRating - *ext
		if delta >= contrastThreshold {
			higher++
		} else if delta <= -contrastThreshold {
			lower++
		}
		out := RatingContrastOutlier{
			CardID: row.cardID, FilmID: row.filmID, FilmTitle: row.filmTitle,
			UserRating: row.userRating, ExternalRating: *ext, Delta: round1(delta),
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

func outlierPtr(o *RatingContrastOutlier) *RatingContrastOutlier {
	if o == nil {
		return nil
	}
	return o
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

func biggestGap(rows []contrastRow) *RatingContrastBiggestGap {
	var best *RatingContrastBiggestGap
	bestAbs := 0.0
	for _, row := range rows {
		for _, ext := range []*float64{row.ratingKinopoisk, row.ratingIMDB} {
			if ext == nil {
				continue
			}
			gap := round1(row.userRating - *ext)
			abs := math.Abs(gap)
			if abs > bestAbs {
				bestAbs = abs
				fid := row.filmID
				best = &RatingContrastBiggestGap{
					FilmTitle: row.filmTitle,
					FilmID:    &fid,
					CardID:    row.cardID,
					Gap:       gap,
				}
			}
		}
	}
	return best
}