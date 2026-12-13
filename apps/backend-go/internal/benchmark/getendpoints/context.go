package getendpoints

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/genreslug"
)

// ParamContext holds path parameter replacements for benchmark URLs.
type ParamContext struct {
	Values map[string]string
}

// LoadUserByProfileSlug loads the benchmark subject user.
func LoadUserByProfileSlug(ctx context.Context, pool *pgxpool.Pool, profileSlug string) (uuid.UUID, string, error) {
	var id uuid.UUID
	var username *string
	err := pool.QueryRow(ctx, `
SELECT id, username FROM "user" WHERE profile_slug = $1`, profileSlug).Scan(&id, &username)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("user %q: %w", profileSlug, err)
	}
	name := ""
	if username != nil {
		name = *username
	}
	return id, name, nil
}

// LoadParamContext loads DB facts used to resolve path templates (Python parity).
func LoadParamContext(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (ParamContext, error) {
	vals := map[string]string{
		"user_id":     userID.String(),
		"year":        "2025",
		"month":       "12",
		"period_key":  "2025-W50",
		"media_key":   "benchmark-probe/unlikely",
		"asset_key":   "reactions/benchmark-probe",
	}

	var cardID int
	var filmID, catalogID *int
	err := pool.QueryRow(ctx, `
SELECT uc.id, uc.film_id, uc.catalog_item_id
FROM user_card uc
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE AND uc.rating >= 1
LIMIT 1`, userID).Scan(&cardID, &filmID, &catalogID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return ParamContext{}, err
	}
	if err == nil {
		vals["card_id"] = fmt.Sprintf("%d", cardID)
		if filmID != nil {
			vals["film_id"] = fmt.Sprintf("%d", *filmID)
		}
		if catalogID != nil {
			vals["catalog_item_id"] = fmt.Sprintf("%d", *catalogID)
		}
	}

	var kpID, dirKp *int
	var franchiseKey *string
	var resolvedFilmID *int
	if filmID != nil {
		resolvedFilmID = filmID
	}
	_ = pool.QueryRow(ctx, `
SELECT f.id, f.kinopoisk_id, f.primary_director_kinopoisk_id, f.franchise_key
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE uc.user_id = $1 AND uc.rating >= 1
LIMIT 1`, userID).Scan(&resolvedFilmID, &kpID, &dirKp, &franchiseKey)
	if resolvedFilmID != nil {
		vals["film_id"] = fmt.Sprintf("%d", *resolvedFilmID)
	}
	if kpID != nil {
		vals["kinopoisk_id"] = fmt.Sprintf("%d", *kpID)
	}
	if dirKp != nil {
		vals["director_kinopoisk_id"] = fmt.Sprintf("%d", *dirKp)
	}
	if franchiseKey != nil && *franchiseKey != "" {
		vals["franchise_key"] = *franchiseKey
	}

	var genre0 *string
	_ = pool.QueryRow(ctx, `
SELECT f.genres[1]
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE uc.user_id = $1 AND f.genres IS NOT NULL AND cardinality(f.genres) > 0
LIMIT 1`, userID).Scan(&genre0)
	if genre0 != nil && *genre0 != "" {
		vals["genre_slug"] = genreslug.Slug(*genre0)
	}

	var postID *int
	_ = pool.QueryRow(ctx, `
SELECT id FROM feed_post WHERE user_id = $1 ORDER BY id DESC LIMIT 1`, userID).Scan(&postID)
	if postID != nil {
		vals["post_id"] = fmt.Sprintf("%d", *postID)
	}

	var slug *string
	_ = pool.QueryRow(ctx, `SELECT slug FROM collection WHERE is_active IS TRUE ORDER BY id LIMIT 1`).Scan(&slug)
	if slug != nil {
		vals["slug"] = *slug
	}

	var actorKp *int
	_ = pool.QueryRow(ctx, `
SELECT p.kinopoisk_id
FROM person p
JOIN film_actor fa ON fa.person_id = p.id
JOIN user_card uc ON uc.film_id = fa.film_id
WHERE uc.user_id = $1
LIMIT 1`, userID).Scan(&actorKp)
	if actorKp != nil {
		vals["actor_kinopoisk_id"] = fmt.Sprintf("%d", *actorKp)
	}

	var digestPK *string
	_ = pool.QueryRow(ctx, `
SELECT period_key FROM personal_digest_delivery_state
WHERE user_id = $1 AND period = 'week'
ORDER BY period_key DESC LIMIT 1`, userID).Scan(&digestPK)
	if digestPK != nil {
		vals["period_key"] = *digestPK
	}

	var sessionID *uuid.UUID
	_ = pool.QueryRow(ctx, `
SELECT id FROM taste_quiz_session
WHERE owner_user_id = $1 OR guesser_user_id = $1
ORDER BY created_at DESC LIMIT 1`, userID).Scan(&sessionID)
	if sessionID != nil {
		vals["session_id"] = sessionID.String()
	}

	var inviteTok *string
	_ = pool.QueryRow(ctx, `
SELECT token FROM taste_quiz_invite
WHERE owner_user_id = $1
ORDER BY created_at DESC LIMIT 1`, userID).Scan(&inviteTok)
	if inviteTok != nil {
		vals["token"] = *inviteTok
	}

	var commentID *int
	_ = pool.QueryRow(ctx, `
SELECT c.id FROM card_comment c
JOIN user_card uc ON uc.id = c.card_id
WHERE uc.user_id = $1
ORDER BY c.id DESC LIMIT 1`, userID).Scan(&commentID)
	if commentID != nil {
		vals["comment_id"] = fmt.Sprintf("%d", *commentID)
	}

	if postID != nil {
		var fpCommentID *int
		_ = pool.QueryRow(ctx, `
SELECT id FROM feed_post_comment
WHERE feed_post_id = $1
ORDER BY id DESC LIMIT 1`, *postID).Scan(&fpCommentID)
		if fpCommentID != nil {
			vals["feed_post_comment_id"] = fmt.Sprintf("%d", *fpCommentID)
		}
	}

	if _, ok := vals["catalog_item_id"]; !ok {
		var cid *int
		_ = pool.QueryRow(ctx, `
SELECT ci.id FROM catalog_item ci
JOIN user_card uc ON uc.catalog_item_id = ci.id
WHERE uc.user_id = $1
LIMIT 1`, userID).Scan(&cid)
		if cid != nil {
			vals["catalog_item_id"] = fmt.Sprintf("%d", *cid)
		}
	}

	// Fixed placeholders for routes not tied to user data in short runs.
	vals["party_id"] = "00000000-0000-0000-0000-000000000099"
	vals["invite_slug"] = "benchmark-probe"
	vals["gate_request_id"] = vals["user_id"]
	vals["entry_id"] = "1"
	vals["period"] = "week"
	vals["owner_id"] = vals["user_id"]

	return ParamContext{Values: vals}, nil
}