package search

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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
	rows, err := db.New(pool).ListFolloweeUserIDs(ctx, pgconv.UUID(viewer))
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, id := range rows {
		ids = append(ids, pgconv.FromUUID(id))
	}
	return ids, nil
}

func mutualCircle(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, limit int) ([]SuggestedUser, error) {
	rows, err := db.New(pool).ListMutualCircleCandidateUserIDs(ctx, db.ListMutualCircleCandidateUserIDsParams{
		FollowerUserID: pgconv.UUID(viewer),
		Limit:          int32(limit),
	})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, id := range rows {
		ids = append(ids, pgconv.FromUUID(id))
	}
	stats, err := movieCardStats(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	return usersByIDsOrdered(ctx, pool, ids, stats)
}

func popularAuthors(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, limit int, exclude map[uuid.UUID]struct{}) ([]SuggestedUser, error) {
	since := time.Now().UTC().Add(-7 * 24 * time.Hour)
	rows, err := db.New(pool).ListPopularAuthorUserIDsSince(ctx, db.ListPopularAuthorUserIDsSinceParams{
		CreatedAt: pgtype.Timestamp{Time: since, Valid: true},
		UserID:    pgconv.UUID(viewer),
		Limit:     int32(limit * 4),
	})
	if err != nil {
		return nil, err
	}
	var ids []uuid.UUID
	for _, r := range rows {
		id := pgconv.FromUUID(r.UserID)
		if _, skip := exclude[id]; skip {
			continue
		}
		ids = append(ids, id)
		if len(ids) >= limit {
			break
		}
	}
	stats, err := movieCardStats(ctx, pool, ids)
	if err != nil {
		return nil, err
	}
	return usersByIDsOrdered(ctx, pool, ids, stats)
}

func randomWithCards(ctx context.Context, pool *pgxpool.Pool, viewer uuid.UUID, limit int, exclude map[uuid.UUID]struct{}) ([]SuggestedUser, error) {
	rows, err := db.New(pool).ListRandomUserIDsWithCards(ctx, db.ListRandomUserIDsWithCardsParams{
		ID:    pgconv.UUID(viewer),
		Limit: int32(limit * 4),
	})
	if err != nil {
		return nil, err
	}
	var ids []uuid.UUID
	for _, id := range rows {
		uid := pgconv.FromUUID(id)
		if _, skip := exclude[uid]; skip {
			continue
		}
		ids = append(ids, uid)
		if len(ids) >= limit {
			break
		}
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
	rows, err := db.New(pool).ListUserCardStatsByUserIDs(ctx, pgconv.UUIDs(userIDs))
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		id := pgconv.FromUUID(r.UserID)
		n := int(r.Count)
		var rounded *float64
		if n > 0 {
			v := math.Round(r.Avg*100) / 100
			rounded = &v
		}
		out[id] = struct {
			count int
			avg   *float64
		}{count: n, avg: rounded}
	}
	return out, nil
}

func usersByIDsOrdered(ctx context.Context, pool *pgxpool.Pool, ids []uuid.UUID, stats map[uuid.UUID]struct {
	count int
	avg   *float64
}) ([]SuggestedUser, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := db.New(pool).ListSuggestedUsersByIDs(ctx, pgconv.UUIDs(ids))
	if err != nil {
		return nil, err
	}
	byID := map[uuid.UUID]SuggestedUser{}
	for _, r := range rows {
		byID[pgconv.FromUUID(r.ID)] = SuggestedUser{
			ID:          pgconv.FromUUID(r.ID),
			ProfileSlug: r.ProfileSlug,
			Username:    pgconv.TextPtr(r.Username),
			DisplayName: pgconv.TextPtr(r.DisplayName),
			PhotoURL:    pgconv.TextPtr(r.PhotoUrl),
		}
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
