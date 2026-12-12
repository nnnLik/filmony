package profile

import (
	"context"
	"math"
	"sort"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type cardSnap struct {
	filmID    *int
	catalogID *int
	rating    float64
	favorite  bool
	tags      map[string]struct{}
}

// TastePeers ranks other members by shared titles, tags, ratings, and favorites.
func TastePeers(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]TastePeerItem, error) {
	mine, err := loadSnaps(ctx, pool, userID)
	if err != nil || len(mine) < 3 {
		return []TastePeerItem{}, err
	}
	rows, err := pool.Query(ctx, `SELECT id, profile_slug, display_name, photo_url FROM "user" WHERE id <> $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type peerRow struct {
		id    uuid.UUID
		slug  string
		name  *string
		photo *string
	}
	var peers []peerRow
	for rows.Next() {
		var p peerRow
		if err := rows.Scan(&p.id, &p.slug, &p.name, &p.photo); err != nil {
			return nil, err
		}
		peers = append(peers, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]TastePeerItem, 0)
	for _, p := range peers {
		theirs, err := loadSnaps(ctx, pool, p.id)
		if err != nil || len(theirs) < 3 {
			continue
		}
		item, ok := scorePeer(p.id, p.slug, p.name, p.photo, mine, theirs)
		if ok {
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ScoreV2 > out[j].ScoreV2 })
	if len(out) > 5 {
		out = out[:5]
	}
	return out, nil
}

func loadSnaps(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]cardSnap, error) {
	rows, err := pool.Query(ctx, `
SELECT film_id, catalog_item_id, rating, COALESCE(is_favorite, false)
FROM user_card
WHERE user_id = $1 AND is_planned IS FALSE AND rating >= 1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []cardSnap
	var ids []int
	for rows.Next() {
		var s cardSnap
		if err := rows.Scan(&s.filmID, &s.catalogID, &s.rating, &s.favorite); err != nil {
			return nil, err
		}
		s.tags = map[string]struct{}{}
		out = append(out, s)
		ids = append(ids, len(out))
	}
	_ = ids
	return out, rows.Err()
}

func titleKey(s cardSnap) string {
	if s.catalogID != nil {
		return "c:" + itoa(*s.catalogID)
	}
	if s.filmID != nil {
		return "f:" + itoa(*s.filmID)
	}
	return ""
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

func scorePeer(id uuid.UUID, slug string, name, photo *string, mine, theirs []cardSnap) (TastePeerItem, bool) {
	a, b := map[string]float64{}, map[string]float64{}
	af, bf := map[string]struct{}{}, map[string]struct{}{}
	for _, s := range mine {
		if k := titleKey(s); k != "" {
			a[k] = s.rating
			if s.favorite {
				af[k] = struct{}{}
			}
		}
	}
	for _, s := range theirs {
		if k := titleKey(s); k != "" {
			b[k] = s.rating
			if s.favorite {
				bf[k] = struct{}{}
			}
		}
	}
	shared := 0
	var deltas float64
	for k, ra := range a {
		if rb, ok := b[k]; ok {
			shared++
			deltas += math.Abs(ra - rb)
		}
	}
	if shared == 0 {
		return TastePeerItem{}, false
	}
	union := len(a)
	for k := range b {
		if _, ok := a[k]; !ok {
			union++
		}
	}
	j := 0.0
	if union > 0 {
		j = float64(shared) / float64(union)
	}
	agree := 0.0
	if shared >= 3 {
		agree = math.Max(0, 1-deltas/float64(shared)/9)
	}
	fav := jaccard(af, bf)
	score := round3(0.35*j + 0.25*agree + 0.15*fav)
	return TastePeerItem{
		ID: id, ProfileSlug: slug, DisplayName: name, PhotoURL: photo,
		SimilarityScore: round3(j), SharedFilmsCount: shared, ScoreV2: score,
		Breakdown: TasteMatchBreakdown{SharedTitles: round3(j), RatingAgreement: round3(agree), SharedFavorites: round3(fav)},
	}, true
}

func jaccard(a, b map[string]struct{}) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	inter := 0
	for k := range a {
		if _, ok := b[k]; ok {
			inter++
		}
	}
	union := len(a)
	for k := range b {
		if _, ok := a[k]; !ok {
			union++
		}
	}
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}
