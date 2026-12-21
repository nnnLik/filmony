package cards

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// MyCardIDForLinkedFilm returns the viewer's card id for a film, if any.
func MyCardIDForLinkedFilm(ctx context.Context, queries *db.Queries, userID uuid.UUID, filmID int) (*int, error) {
	id, err := queries.GetUserCardIDByUserAndFilmID(ctx, db.GetUserCardIDByUserAndFilmIDParams{
		UserID: pgconv.UUID(userID),
		FilmID: pgtype.Int4{Int32: int32(filmID), Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := int(id)
	return &out, nil
}

// MyCardIDForCatalogItem returns the viewer's non-planned card for a catalog item.
func MyCardIDForCatalogItem(ctx context.Context, queries *db.Queries, userID uuid.UUID, catalogItemID int) (*int, error) {
	id, err := queries.GetUserCardIDByUserAndCatalogItemNonPlanned(ctx, db.GetUserCardIDByUserAndCatalogItemNonPlannedParams{
		UserID:        pgconv.UUID(userID),
		CatalogItemID: pgtype.Int4{Int32: int32(catalogItemID), Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := int(id)
	return &out, nil
}
