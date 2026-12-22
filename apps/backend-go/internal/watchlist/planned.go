package watchlist

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// PlannedCardResponse matches PlannedUserCardResponse.
type PlannedCardResponse struct {
	UserCardID int    `json:"user_card_id"`
	Company    string `json:"company"`
	CategoryID int    `json:"category_id"`
	WatchNote  string `json:"watch_note"`
}

// GetPlannedCard returns planned card metadata for prefill when rating from «Позже».
func GetPlannedCard(
	ctx context.Context,
	pool *pgxpool.Pool,
	userID uuid.UUID,
	cardID *string,
	filmID *int,
	catalogItemID *int,
) (*PlannedCardResponse, error) {
	queries := db.New(pool)
	uid := pgconv.UUID(userID)
	var (
		userCardID int
		company    string
		categoryID int
		watchNote  string
		err        error
	)
	if filmID != nil && catalogItemID != nil {
		f4, convErr := int4FromIntPtr(filmID)
		if convErr != nil {
			return nil, convErr
		}
		c4, convErr := int4FromIntPtr(catalogItemID)
		if convErr != nil {
			return nil, convErr
		}
		row, qerr := queries.GetPlannedUserCardFieldsByFilmOrCatalog(ctx, db.GetPlannedUserCardFieldsByFilmOrCatalogParams{
			UserID:        uid,
			FilmID:        f4,
			CatalogItemID: c4,
		})
		err = qerr
		if err == nil {
			userCardID, company, categoryID, watchNote = int(row.ID), row.Company, int(row.UserCardCategoryID), row.WatchNote
		}
	} else if filmID != nil {
		f4, convErr := int4FromIntPtr(filmID)
		if convErr != nil {
			return nil, convErr
		}
		row, qerr := queries.GetPlannedUserCardFieldsByFilmID(ctx, db.GetPlannedUserCardFieldsByFilmIDParams{
			UserID: uid,
			FilmID: f4,
		})
		err = qerr
		if err == nil {
			userCardID, company, categoryID, watchNote = int(row.ID), row.Company, int(row.UserCardCategoryID), row.WatchNote
		}
	} else if catalogItemID != nil {
		c4, convErr := int4FromIntPtr(catalogItemID)
		if convErr != nil {
			return nil, convErr
		}
		row, qerr := queries.GetPlannedUserCardFieldsByCatalogItemID(ctx, db.GetPlannedUserCardFieldsByCatalogItemIDParams{
			UserID:        uid,
			CatalogItemID: c4,
		})
		err = qerr
		if err == nil {
			userCardID, company, categoryID, watchNote = int(row.ID), row.Company, int(row.UserCardCategoryID), row.WatchNote
		}
	} else if cardID != nil {
		err = queryPlannedByCardID(ctx, pool, userID, *cardID, &userCardID, &company, &categoryID, &watchNote)
	} else {
		return nil, nil
	}
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if company == "" {
		company = "alone"
	}
	return &PlannedCardResponse{
		UserCardID: userCardID,
		Company:    company,
		CategoryID: categoryID,
		WatchNote:  watchNote,
	}, nil
}

func queryPlannedByCardID(
	ctx context.Context,
	pool *pgxpool.Pool,
	userID uuid.UUID,
	cardID string,
	userCardID *int,
	company *string,
	categoryID *int,
	watchNote *string,
) error {
	queries := db.New(pool)
	uid := pgconv.UUID(userID)
	scan := func(rowID int32, rowCompany string, rowCategoryID int32, rowWatchNote string) {
		*userCardID = int(rowID)
		*company = rowCompany
		*categoryID = int(rowCategoryID)
		*watchNote = rowWatchNote
	}
	switch {
	case strings.HasPrefix(cardID, "kp:"):
		externalID := strings.TrimPrefix(cardID, "kp:")
		row, err := queries.GetPlannedUserCardFieldsByKinopoiskExternal(ctx, db.GetPlannedUserCardFieldsByKinopoiskExternalParams{
			UserID: uid, ExternalID: pgtype.Text{String: externalID, Valid: true},
		})
		if err != nil {
			return err
		}
		scan(row.ID, row.Company, row.UserCardCategoryID, row.WatchNote)
		return nil
	case strings.HasPrefix(cardID, "rawg:"):
		externalID := strings.TrimPrefix(cardID, "rawg:")
		row, err := queries.GetPlannedUserCardFieldsByRawgExternal(ctx, db.GetPlannedUserCardFieldsByRawgExternalParams{
			UserID: uid, ExternalID: pgtype.Text{String: externalID, Valid: true},
		})
		if err != nil {
			return err
		}
		scan(row.ID, row.Company, row.UserCardCategoryID, row.WatchNote)
		return nil
	case strings.HasPrefix(cardID, "custom:"):
		row, err := queries.GetPlannedUserCardFieldsBySourceURL(ctx, db.GetPlannedUserCardFieldsBySourceURLParams{
			UserID: uid, SourceUrl: pgtype.Text{String: cardID, Valid: true},
		})
		if err != nil {
			return err
		}
		scan(row.ID, row.Company, row.UserCardCategoryID, row.WatchNote)
		return nil
	case strings.HasPrefix(cardID, "youtube:"):
		externalID := strings.TrimPrefix(cardID, "youtube:")
		row, err := queries.GetPlannedUserCardFieldsByYoutubeExternal(ctx, db.GetPlannedUserCardFieldsByYoutubeExternalParams{
			UserID: uid, ExternalID: pgtype.Text{String: externalID, Valid: true},
		})
		if err != nil {
			return err
		}
		scan(row.ID, row.Company, row.UserCardCategoryID, row.WatchNote)
		return nil
	default:
		return pgx.ErrNoRows
	}
}
