package cards

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
	pool *pgxpool.Pool,
	viewerUserID uuid.UUID,
	filmID *int,
	catalogItemID *int,
) (FollowingRatingsList, error) {
	if filmID == nil && catalogItemID == nil {
		return FollowingRatingsList{ViewerRating: nil, Items: []FollowingRatingEntry{}}, nil
	}

	viewerRow, err := loadViewerRow(ctx, pool, viewerUserID, filmID, catalogItemID)
	if err != nil {
		return FollowingRatingsList{}, err
	}

	matchSQL, titleArgs := titleMatchSQL(filmID, catalogItemID, 2)
	args := append([]any{viewerUserID}, titleArgs...)

	q := fmt.Sprintf(`
SELECT u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
       uc.id, uc.rating, uc.is_planned
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
JOIN user_subscription us ON us.following_user_id = u.id AND us.follower_user_id = $1
WHERE %s
  AND uc.user_id != $1
  AND uc.is_planned IS FALSE
  AND uc.rating >= 1
ORDER BY uc.rating DESC, uc.id DESC
LIMIT %d`, matchSQL, TopLimit)

	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return FollowingRatingsList{}, err
	}
	defer rows.Close()

	items, err := scanFollowingRows(rows)
	if err != nil {
		return FollowingRatingsList{}, err
	}
	return FollowingRatingsList{ViewerRating: viewerRow, Items: items}, nil
}

func titleMatchSQL(filmID, catalogItemID *int, argStart int) (string, []any) {
	switch {
	case filmID != nil && catalogItemID != nil:
		return fmt.Sprintf(`(uc.film_id = $%d OR uc.catalog_item_id = $%d)`, argStart, argStart+1), []any{*filmID, *catalogItemID}
	case filmID != nil:
		return fmt.Sprintf(`uc.film_id = $%d`, argStart), []any{*filmID}
	default:
		return fmt.Sprintf(`uc.catalog_item_id = $%d`, argStart), []any{*catalogItemID}
	}
}

func loadViewerRow(
	ctx context.Context,
	pool *pgxpool.Pool,
	viewerUserID uuid.UUID,
	filmID *int,
	catalogItemID *int,
) (*FollowingRatingEntry, error) {
	if filmID == nil && catalogItemID == nil {
		return nil, nil
	}
	matchSQL, titleArgs := titleMatchSQL(filmID, catalogItemID, 2)
	q := fmt.Sprintf(`
SELECT u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
       uc.id, uc.rating, uc.is_planned
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
WHERE %s AND uc.user_id = $1
ORDER BY uc.id DESC`, matchSQL)
	args := append([]any{viewerUserID}, titleArgs...)

	rows, err := pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var raw []viewerParts
	for rows.Next() {
		var r viewerParts
		if err := rows.Scan(
			&r.userID, &r.profileSlug, &r.username, &r.firstName, &r.lastName, &r.photoURL, &r.displayName,
			&r.cardID, &r.rating, &r.isPlanned,
		); err != nil {
			return nil, err
		}
		raw = append(raw, r)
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

func scanFollowingRows(rows pgx.Rows) ([]FollowingRatingEntry, error) {
	var out []FollowingRatingEntry
	for rows.Next() {
		var uid uuid.UUID
		var slug string
		var username, firstName, lastName, photoURL, displayName *string
		var cardID int
		var rating float64
		var isPlanned bool
		if err := rows.Scan(&uid, &slug, &username, &firstName, &lastName, &photoURL, &displayName, &cardID, &rating, &isPlanned); err != nil {
			return nil, err
		}
		out = append(out, *entryFromParts(viewerParts{
			userID: uid, profileSlug: slug, username: username, firstName: firstName, lastName: lastName,
			photoURL: photoURL, displayName: displayName, cardID: cardID, rating: rating, isPlanned: isPlanned,
		}))
	}
	if out == nil {
		out = []FollowingRatingEntry{}
	}
	return out, rows.Err()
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
