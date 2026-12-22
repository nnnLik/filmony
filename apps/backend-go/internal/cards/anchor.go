package cards

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// ErrNotFound when a user card id does not exist.
var ErrNotFound = errors.New("movie card not found")

func loadTitleAnchor(ctx context.Context, queries *db.Queries, cardID int) (*int, *int, error) {
	cid, err := safeint.Int32FromInt(cardID)
	if err != nil {
		return nil, nil, err
	}
	row, err := queries.GetUserCardTitleAnchorByID(ctx, cid)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	return pgconv.Int4Ptr(row.FilmID), pgconv.Int4Ptr(row.CatalogItemID), nil
}

// ListFollowingRatingsForCard returns following ratings for the card's film or catalog item.
func ListFollowingRatingsForCard(ctx context.Context, pool *pgxpool.Pool, queries *db.Queries, viewerID uuid.UUID, cardID int) (FollowingRatingsList, error) {
	filmID, catalogID, err := loadTitleAnchor(ctx, queries, cardID)
	if err != nil {
		return FollowingRatingsList{}, err
	}
	return ListFollowingRatingsForTitle(ctx, queries, viewerID, filmID, catalogID)
}
