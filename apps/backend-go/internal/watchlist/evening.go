package watchlist

import (
	"context"
	"crypto/sha256"
	"errors"
	"math/rand"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// ErrPartnerNotMutual when partner is not in the mutual partner set.
var ErrPartnerNotMutual = errors.New("not_mutual")

// ErrNoEveningPick when no eligible shared watchlist film exists.
var ErrNoEveningPick = errors.New("no_evening_pick")

// EveningPickResponse matches EveningForTwoPickResponse.
type EveningPickResponse struct {
	EntryID   int            `json:"entry_id"`
	FilmID    int            `json:"film_id"`
	Title     string         `json:"title"`
	PosterURL *string        `json:"poster_url"`
	Partner   OverlapPartner `json:"partner"`
}

// PickEveningForTwo picks a shared watchlist film for two members who have not rated it.
func PickEveningForTwo(ctx context.Context, pool *pgxpool.Pool, actorUserID, partnerUserID uuid.UUID) (EveningPickResponse, error) {
	mutualSet := map[uuid.UUID]struct{}{}
	mutualIDs, err := loadOtherUserIDs(ctx, pool, actorUserID)
	if err != nil {
		return EveningPickResponse{}, err
	}
	for _, id := range mutualIDs {
		mutualSet[id] = struct{}{}
	}
	if _, ok := mutualSet[partnerUserID]; !ok {
		return EveningPickResponse{}, ErrPartnerNotMutual
	}

	page, err := ListOverlaps(ctx, pool, actorUserID, 50)
	if err != nil {
		return EveningPickResponse{}, err
	}

	var candidates []OverlapItem
	for _, item := range page.Items {
		if item.FilmID == nil {
			continue
		}
		for _, p := range item.Partners {
			if p.UserID == partnerUserID {
				candidates = append(candidates, item)
				break
			}
		}
	}
	if len(candidates) == 0 {
		return EveningPickResponse{}, ErrNoEveningPick
	}

	filmIDs := make([]int32, len(candidates))
	for i, c := range candidates {
		filmIDs[i] = int32(*c.FilmID)
	}
	queries := db.New(pool)
	rated, err := loadMeaningfulRatedFilmIDs(ctx, queries, []uuid.UUID{actorUserID, partnerUserID}, filmIDs)
	if err != nil {
		return EveningPickResponse{}, err
	}
	var eligible []OverlapItem
	for _, item := range candidates {
		if item.FilmID != nil && !rated[*item.FilmID] {
			eligible = append(eligible, item)
		}
	}
	if len(eligible) == 0 {
		return EveningPickResponse{}, ErrNoEveningPick
	}

	picked := pickOverlapItem(eligible, actorUserID, partnerUserID)
	var partner OverlapPartner
	for _, p := range picked.Partners {
		if p.UserID == partnerUserID {
			partner = p
			break
		}
	}
	if partner.UserID == uuid.Nil || picked.FilmID == nil {
		return EveningPickResponse{}, ErrNoEveningPick
	}

	return EveningPickResponse{
		EntryID:   picked.EntryID,
		FilmID:    *picked.FilmID,
		Title:     picked.Title,
		PosterURL: picked.PosterURL,
		Partner:   partner,
	}, nil
}

func loadMeaningfulRatedFilmIDs(ctx context.Context, queries *db.Queries, userIDs []uuid.UUID, filmIDs []int32) (map[int]bool, error) {
	out := map[int]bool{}
	if len(userIDs) == 0 || len(filmIDs) == 0 {
		return out, nil
	}
	fidRows, err := queries.ListDistinctMeaningfulRatedFilmIDsForUsers(ctx, db.ListDistinctMeaningfulRatedFilmIDsForUsersParams{
		Column1: pgconv.UUIDs(userIDs),
		Column2: filmIDs,
	})
	if err != nil {
		return nil, err
	}
	for _, fid := range fidRows {
		if fid.Valid {
			out[int(fid.Int32)] = true
		}
	}
	return out, nil
}

func pickOverlapItem(items []OverlapItem, actorUserID, partnerUserID uuid.UUID) OverlapItem {
	if len(items) == 1 {
		return items[0]
	}
	seedMaterial := actorUserID.String() + ":" + partnerUserID.String()
	sum := sha256.Sum256([]byte(seedMaterial))
	seedInt := int64(0)
	for i := 0; i < 8; i++ {
		seedInt = (seedInt << 8) | int64(sum[i])
	}
	rng := rand.New(rand.NewSource(seedInt))
	return items[rng.Intn(len(items))]
}
