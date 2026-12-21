package search

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SuggestedUser struct {
	ID              uuid.UUID `json:"id"`
	ProfileSlug     string    `json:"profile_slug"`
	Username        *string   `json:"username"`
	DisplayName     *string   `json:"display_name"`
	PhotoURL        *string   `json:"photo_url"`
	MovieCardsCount int       `json:"movie_cards_count"`
	AverageRating   *float64  `json:"average_rating"`
}

type SuggestionsResult struct {
	MutualCircle    []SuggestedUser `json:"mutual_circle"`
	PopularAuthors  []SuggestedUser `json:"popular_authors"`
	RandomWithCards []SuggestedUser `json:"random_with_cards"`
}

// UserSuggestions matches SearchUserSuggestionsService.
func UserSuggestions(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID) (SuggestionsResult, error) {
	followees, err := followeeIDs(ctx, pool, viewerID)
	if err != nil {
		return SuggestionsResult{}, err
	}
	exclude := map[uuid.UUID]struct{}{viewerID: {}}
	for _, id := range followees {
		exclude[id] = struct{}{}
	}

	mutual, err := mutualCircle(ctx, pool, viewerID, 3)
	if err != nil {
		return SuggestionsResult{}, err
	}
	for _, u := range mutual {
		exclude[u.ID] = struct{}{}
	}

	popular, err := popularAuthors(ctx, pool, viewerID, 3, exclude)
	if err != nil {
		return SuggestionsResult{}, err
	}
	for _, u := range popular {
		exclude[u.ID] = struct{}{}
	}

	random, err := randomWithCards(ctx, pool, viewerID, 3, exclude)
	if err != nil {
		return SuggestionsResult{}, err
	}

	return SuggestionsResult{
		MutualCircle:    orEmpty(mutual),
		PopularAuthors:  orEmpty(popular),
		RandomWithCards: orEmpty(random),
	}, nil
}

func orEmpty(s []SuggestedUser) []SuggestedUser {
	if s == nil {
		return []SuggestedUser{}
	}
	return s
}

func followeeIDs(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID) ([]uuid.UUID, error) {
	const q = `SELECT following_user_id FROM user_subscription WHERE follower_user_id = $1`
	rows, err := pool.Query(ctx, q, viewer)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func mutualCircle(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, limit int) ([]SuggestedUser, error) {
	const q = `
SELECT cand.follower_user_id
FROM user_subscription cand
WHERE cand.following_user_id IN (
  SELECT following_user_id FROM user_subscription WHERE follower_user_id = $1
)
AND cand.follower_user_id <> $1
AND NOT EXISTS (
  SELECT 1 FROM user_subscription us
  WHERE us.follower_user_id = $1 AND us.following_user_id = cand.follower_user_id
)
GROUP BY cand.follower_user_id
ORDER BY COUNT(*) DESC, cand.follower_user_id ASC
LIMIT $2`
	rows, err := pool.Query(ctx, q, viewer, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	stats, err := movieCardStats(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	return usersByIDsOrdered(ctx, pool, ids, stats)
}

func popularAuthors(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, limit int, exclude map[uuid.UUID]struct{}) ([]SuggestedUser, error) {
	since := time.Now().UTC().Add(-7 * 24 * time.Hour)
	const q = `
SELECT uc.user_id, COUNT(*) AS cnt
FROM user_card uc
WHERE uc.created_at >= $1
  AND uc.user_id <> $2
GROUP BY uc.user_id
ORDER BY cnt DESC, uc.user_id ASC
LIMIT $3`
	rows, err := pool.Query(ctx, q, since, viewer, limit*4)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		var cnt int64
		if err := rows.Scan(&id, &cnt); err != nil {
			return nil, err
		}
		if _, skip := exclude[id]; skip {
			continue
		}
		ids = append(ids, id)
		if len(ids) >= limit {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	stats, err := movieCardStats(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	return usersByIDsOrdered(ctx, pool, ids, stats)
}

func randomWithCards(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, limit int, exclude map[uuid.UUID]struct{}) ([]SuggestedUser, error) {
	const q = `
SELECT u.id FROM "user" u
WHERE u.id <> $1
  AND EXISTS (SELECT 1 FROM user_card uc WHERE uc.user_id = u.id)
ORDER BY RANDOM()
LIMIT $2`
	rows, err := pool.Query(ctx, q, viewer, limit*4)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		if _, skip := exclude[id]; skip {
			continue
		}
		ids = append(ids, id)
		if len(ids) >= limit {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	stats, err := movieCardStats(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	return usersByIDsOrdered(ctx, pool, ids, stats)
}

func movieCardStats(ctx context.Context, pool *pgxpool.Pool, userIDs []uuid.UUID) (map[uuid.UUID]struct {
	count int
	avg   *float64
}, error) {
	out := map[uuid.UUID]struct {
		count int
		avg   *float64
	}{}
	if len(userIDs) == 0 {
		return out, nil
	}
	const q = `
SELECT user_id, COUNT(*), AVG(rating)
FROM user_card
WHERE user_id = ANY($1::uuid[]) AND is_planned IS FALSE
GROUP BY user_id`
	rows, err := pool.Query(ctx, q, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var cnt int64
		var avg *float64
		if err := rows.Scan(&id, &cnt, &avg); err != nil {
			return nil, err
		}
		n := int(cnt)
		var rounded *float64
		if avg != nil && n > 0 {
			r := math.Round(*avg*100) / 100
			rounded = &r
		}
		out[id] = struct {
			count int
			avg   *float64
		}{count: n, avg: rounded}
	}
	return out, rows.Err()
}

func usersByIDsOrdered(ctx context.Context, pool *pgxpool.Pool, ids []uuid.UUID, stats map[uuid.UUID]struct {
	count int
	avg   *float64
}) ([]SuggestedUser, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	const q = `SELECT id, profile_slug, username, display_name, photo_url FROM "user" WHERE id = ANY($1::uuid[])`
	rows, err := pool.Query(ctx, q, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byID := map[uuid.UUID]SuggestedUser{}
	for rows.Next() {
		var u SuggestedUser
		if err := rows.Scan(&u.ID, &u.ProfileSlug, &u.Username, &u.DisplayName, &u.PhotoURL); err != nil {
			return nil, err
		}
		byID[u.ID] = u
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []SuggestedUser
	for _, id := range ids {
		u, ok := byID[id]
		if !ok {
			continue
		}
		st := stats[id]
		u.MovieCardsCount = st.count
		u.AverageRating = st.avg
		out = append(out, u)
	}
	return out, nil
}
