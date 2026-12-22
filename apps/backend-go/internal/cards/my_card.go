package cards

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// MyCardIDForLinkedFilm returns the viewer's card id for a film, if any.
func MyCardIDForLinkedFilm(ctx context.Context, queries *db.Queries, userID uuid.UUID, filmID int) (*int, error) {
	filmID32, err := safeint.Int32FromInt(filmID)
	if err != nil {
		return nil, err
	}
	id, err := queries.GetUserCardIDByUserAndFilmID(ctx, db.GetUserCardIDByUserAndFilmIDParams{
		UserID: pgconv.UUID(userID),
		FilmID: pgtype.Int4{Int32: filmID32, Valid: true},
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
	catalogID32, err := safeint.Int32FromInt(catalogItemID)
	if err != nil {
		return nil, err
	}
	id, err := queries.GetUserCardIDByUserAndCatalogItemNonPlanned(ctx, db.GetUserCardIDByUserAndCatalogItemNonPlannedParams{
		UserID:        pgconv.UUID(userID),
		CatalogItemID: pgtype.Int4{Int32: catalogID32, Valid: true},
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
