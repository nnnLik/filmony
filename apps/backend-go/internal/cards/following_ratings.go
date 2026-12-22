package cards

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// TopLimit for following ratings rows.
const TopLimit = 5

// ErrInvalidTitleRef when film_id and catalog_item_id are not XOR.
var ErrInvalidTitleRef = errors.New("invalid title ref")

// FollowingRatingEntry matches FollowingRatingEntryResponse.
type FollowingRatingEntry struct {
	UserID      uuid.UUID `json:"user_id"`
	MovieCardID int       `json:"movie_card_id"`
	ProfileSlug string    `json:"profile_slug"`
	Username    *string   `json:"username"`
	FirstName   *string   `json:"first_name"`
	LastName    *string   `json:"last_name"`
	PhotoURL    *string   `json:"photo_url"`
	DisplayName *string   `json:"display_name"`
	Rating      *float64  `json:"rating"`
	IsPlanned   bool      `json:"is_planned"`
}

// FollowingRatingsList matches FollowingRatingsListResponse.
type FollowingRatingsList struct {
	ViewerRating *FollowingRatingEntry  `json:"viewer_rating"`
	Items        []FollowingRatingEntry `json:"items"`
}

// ListFollowingRatingsForTitle returns following users' ratings for a film or catalog item.
func ListFollowingRatingsForTitle(
	ctx context.Context,
	queries *db.Queries,
	viewerUserID uuid.UUID,
	filmID *int,
	catalogItemID *int,
) (FollowingRatingsList, error) {
	if filmID == nil && catalogItemID == nil {
		return FollowingRatingsList{ViewerRating: nil, Items: []FollowingRatingEntry{}}, nil
	}

	viewerRow, err := loadViewerRow(ctx, queries, viewerUserID, filmID, catalogItemID)
	if err != nil {
		return FollowingRatingsList{}, err
	}

	items, err := listFollowingRows(ctx, queries, viewerUserID, filmID, catalogItemID)
	if err != nil {
		return FollowingRatingsList{}, err
	}
	return FollowingRatingsList{ViewerRating: viewerRow, Items: items}, nil
}

func listFollowingRows(
	ctx context.Context,
	queries *db.Queries,
	viewerUserID uuid.UUID,
	filmID, catalogItemID *int,
) ([]FollowingRatingEntry, error) {
	uid := pgconv.UUID(viewerUserID)
	switch {
	case filmID != nil && catalogItemID != nil:
		f4, err := pgInt4(*filmID)
		if err != nil {
			return nil, err
		}
		c4, err := pgInt4(*catalogItemID)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListFollowingRatingsByFilmOrCatalog(ctx, db.ListFollowingRatingsByFilmOrCatalogParams{
			FollowerUserID: uid,
			FilmID:         f4,
			CatalogItemID:  c4,
		})
		if err != nil {
			return nil, err
		}
		return mapFollowingRows(rows, func(i int) viewerParts {
			r := rows[i]
			return followingPartsFromRow(pgconv.FromUUID(r.ID), r.ProfileSlug, r.Username, r.FirstName, r.LastName, r.PhotoUrl, r.DisplayName, r.ID_2, r.Rating, r.IsPlanned)
		}), nil
	case filmID != nil:
		f4, err := pgInt4(*filmID)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListFollowingRatingsByFilmID(ctx, db.ListFollowingRatingsByFilmIDParams{
			FollowerUserID: uid,
			FilmID:         f4,
		})
		if err != nil {
			return nil, err
		}
		return mapFollowingRows(rows, func(i int) viewerParts {
			r := rows[i]
			return followingPartsFromRow(pgconv.FromUUID(r.ID), r.ProfileSlug, r.Username, r.FirstName, r.LastName, r.PhotoUrl, r.DisplayName, r.ID_2, r.Rating, r.IsPlanned)
		}), nil
	default:
		c4, err := pgInt4(*catalogItemID)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListFollowingRatingsByCatalogItemID(ctx, db.ListFollowingRatingsByCatalogItemIDParams{
			FollowerUserID: uid,
			CatalogItemID:  c4,
		})
		if err != nil {
			return nil, err
		}
		return mapFollowingRows(rows, func(i int) viewerParts {
			r := rows[i]
			return followingPartsFromRow(pgconv.FromUUID(r.ID), r.ProfileSlug, r.Username, r.FirstName, r.LastName, r.PhotoUrl, r.DisplayName, r.ID_2, r.Rating, r.IsPlanned)
		}), nil
	}
}

func mapFollowingRows[T any](rows []T, at func(int) viewerParts) []FollowingRatingEntry {
	out := make([]FollowingRatingEntry, 0, len(rows))
	for i := range rows {
		out = append(out, *entryFromParts(at(i)))
	}
	if out == nil {
		out = []FollowingRatingEntry{}
	}
	return out
}

func loadViewerRow(
	ctx context.Context,
	queries *db.Queries,
	viewerUserID uuid.UUID,
	filmID *int,
	catalogItemID *int,
) (*FollowingRatingEntry, error) {
	if filmID == nil && catalogItemID == nil {
		return nil, nil
	}
	uid := pgconv.UUID(viewerUserID)
	var raw []viewerParts
	switch {
	case filmID != nil && catalogItemID != nil:
		f4, err := pgInt4(*filmID)
		if err != nil {
			return nil, err
		}
		c4, err := pgInt4(*catalogItemID)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListViewerUserCardsForFollowingByFilmOrCatalog(ctx, db.ListViewerUserCardsForFollowingByFilmOrCatalogParams{
			UserID:        uid,
			FilmID:        f4,
			CatalogItemID: c4,
		})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			raw = append(raw, followingPartsFromRow(pgconv.FromUUID(r.ID), r.ProfileSlug, r.Username, r.FirstName, r.LastName, r.PhotoUrl, r.DisplayName, r.ID_2, r.Rating, r.IsPlanned))
		}
	case filmID != nil:
		f4, err := pgInt4(*filmID)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListViewerUserCardsForFollowingByFilmID(ctx, db.ListViewerUserCardsForFollowingByFilmIDParams{
			UserID: uid,
			FilmID: f4,
		})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			raw = append(raw, followingPartsFromRow(pgconv.FromUUID(r.ID), r.ProfileSlug, r.Username, r.FirstName, r.LastName, r.PhotoUrl, r.DisplayName, r.ID_2, r.Rating, r.IsPlanned))
		}
	default:
		c4, err := pgInt4(*catalogItemID)
		if err != nil {
			return nil, err
		}
		rows, err := queries.ListViewerUserCardsForFollowingByCatalogItemID(ctx, db.ListViewerUserCardsForFollowingByCatalogItemIDParams{
			UserID:        uid,
			CatalogItemID: c4,
		})
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			raw = append(raw, followingPartsFromRow(pgconv.FromUUID(r.ID), r.ProfileSlug, r.Username, r.FirstName, r.LastName, r.PhotoUrl, r.DisplayName, r.ID_2, r.Rating, r.IsPlanned))
		}
	}
	picked := pickViewerCard(raw)
	if picked == nil {
		return nil, nil
	}
	return entryFromParts(*picked), nil
}

type viewerParts struct {
	userID      uuid.UUID
	profileSlug string
	username    *string
	firstName   *string
	lastName    *string
	photoURL    *string
	displayName *string
	cardID      int
	rating      float64
	isPlanned   bool
}

func pickViewerCard(rows []viewerParts) *viewerParts {
	for i := range rows {
		r := rows[i]
		if !r.isPlanned && r.rating >= 1 {
			return &rows[i]
		}
	}
	for i := range rows {
		if rows[i].isPlanned {
			return &rows[i]
		}
	}
	return nil
}

func entryFromParts(p viewerParts) *FollowingRatingEntry {
	plannedOnly := p.isPlanned || p.rating < 1
	var rating *float64
	if !plannedOnly {
		r := p.rating
		rating = &r
	}
	return &FollowingRatingEntry{
		UserID:      p.userID,
		MovieCardID: p.cardID,
		ProfileSlug: p.profileSlug,
		Username:    p.username,
		FirstName:   p.firstName,
		LastName:    p.lastName,
		PhotoURL:    p.photoURL,
		DisplayName: p.displayName,
		IsPlanned:   plannedOnly,
		Rating:      rating,
	}
}

func pgInt4(n int) (pgtype.Int4, error) {
	v, err := safeint.Int32FromInt(n)
	if err != nil {
		return pgtype.Int4{}, err
	}
	return pgtype.Int4{Int32: v, Valid: true}, nil
}
