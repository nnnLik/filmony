package getendpoints

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/genreslug"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// ParamContext holds path parameter replacements for benchmark URLs.
type ParamContext struct {
	Values map[string]string
}

// LoadUserByProfileSlug loads the benchmark subject user.
func LoadUserByProfileSlug(ctx context.Context, pool *pgxpool.Pool, profileSlug string) (uuid.UUID, string, error) {
	row, err := db.New(pool).GetUserIDAndUsernameByProfileSlug(ctx, profileSlug)
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("user %q: %w", profileSlug, err)
	}
	name := ""
	if row.Username.Valid {
		name = row.Username.String
	}
	return pgconv.FromUUID(row.ID), name, nil
}

// LoadParamContext loads DB facts used to resolve path templates (Python parity).
func LoadParamContext(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (ParamContext, error) {
	vals := map[string]string{
		"user_id":    userID.String(),
		"year":       "2025",
		"month":      "12",
		"period_key": "2025-W50",
		"media_key":  "benchmark-probe/unlikely",
		"asset_key":  "reactions/benchmark-probe",
	}
	q := db.New(pool)
	uid := pgconv.UUID(userID)

	if row, err := q.GetBenchmarkRatedUserCardSample(ctx, uid); err == nil {
		vals["card_id"] = fmt.Sprintf("%d", row.ID)
		if row.FilmID.Valid {
			vals["film_id"] = fmt.Sprintf("%d", row.FilmID.Int32)
		}
		if row.CatalogItemID.Valid {
			vals["catalog_item_id"] = fmt.Sprintf("%d", row.CatalogItemID.Int32)
		}
	} else if err != nil && err != pgx.ErrNoRows {
		return ParamContext{}, err
	}

	if row, err := q.GetBenchmarkFilmFromUserRatedCard(ctx, uid); err == nil {
		vals["film_id"] = fmt.Sprintf("%d", row.ID)
		if row.KinopoiskID != 0 {
			vals["kinopoisk_id"] = fmt.Sprintf("%d", row.KinopoiskID)
		}
		if row.PrimaryDirectorKinopoiskID.Valid {
			vals["director_kinopoisk_id"] = fmt.Sprintf("%d", row.PrimaryDirectorKinopoiskID.Int32)
		}
		if row.FranchiseKey.Valid && row.FranchiseKey.String != "" {
			vals["franchise_key"] = row.FranchiseKey.String
		}
	}

	if genre, err := q.GetBenchmarkFirstGenreFromUserRatedFilm(ctx, uid); err == nil {
		if s, ok := genre.(string); ok && s != "" {
			vals["genre_slug"] = genreslug.Slug(s)
		}
	}

	if postID, err := q.GetLatestFeedPostIDByUser(ctx, uid); err == nil {
		vals["post_id"] = fmt.Sprintf("%d", postID)
		if fpCommentID, err := q.GetLatestFeedPostCommentID(ctx, postID); err == nil {
			vals["feed_post_comment_id"] = fmt.Sprintf("%d", fpCommentID)
		}
	}

	if slug, err := q.GetFirstActiveCollectionSlug(ctx); err == nil {
		vals["slug"] = slug
	}

	if actorKp, err := q.GetBenchmarkActorKinopoiskIDForUser(ctx, uid); err == nil && actorKp != 0 {
		vals["actor_kinopoisk_id"] = fmt.Sprintf("%d", actorKp)
	}

	if pk, err := q.GetLatestPersonalDigestWeekPeriodKey(ctx, uid); err == nil {
		vals["period_key"] = pk
	}

	if sessionID, err := q.GetLatestTasteQuizSessionIDForUser(ctx, uid); err == nil {
		vals["session_id"] = pgconv.FromUUID(sessionID).String()
	}

	if tok, err := q.GetLatestTasteQuizInviteTokenForOwner(ctx, uid); err == nil {
		vals["token"] = tok
	}

	if commentID, err := q.GetLatestUserCardCommentIDForUser(ctx, uid); err == nil {
		vals["comment_id"] = fmt.Sprintf("%d", commentID)
	}

	if _, ok := vals["catalog_item_id"]; !ok {
		if cid, err := q.GetBenchmarkCatalogItemIDForUser(ctx, uid); err == nil {
			vals["catalog_item_id"] = fmt.Sprintf("%d", cid)
		}
	}

	vals["party_id"] = "00000000-0000-0000-0000-000000000099"
	vals["invite_slug"] = "benchmark-probe"
	vals["gate_request_id"] = vals["user_id"]
	vals["entry_id"] = "1"
	vals["period"] = "week"
	vals["owner_id"] = vals["user_id"]

	return ParamContext{Values: vals}, nil
}
