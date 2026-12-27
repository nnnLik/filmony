package feedprefs

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/feed"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

var (
	// ErrUnknownSource when media RSS source slug is missing.
	ErrUnknownSource = errors.New("unknown feed source")
	// ErrUnknownDismissTarget when cluster or target is missing.
	ErrUnknownDismissTarget = errors.New("unknown dismiss target")
	// ErrInvalidDismissType when target_type is not allowed.
	ErrInvalidDismissType = errors.New("invalid dismiss target_type")
)

// HideFeedSource records that the viewer should not see items from source_slug.
func HideFeedSource(ctx context.Context, queries *db.Queries, userID uuid.UUID, sourceSlug string) error {
	exists, err := queries.MediaRSSSourceExistsBySlug(ctx, sourceSlug)
	if err != nil {
		return err
	}
	if !exists {
		return ErrUnknownSource
	}
	return queries.InsertHiddenFeedSource(ctx, db.InsertHiddenFeedSourceParams{
		UserID:     pgconv.UUID(userID),
		SourceSlug: sourceSlug,
	})
}

// DismissFeedItem hides a single feed item for the viewer (idempotent).
func DismissFeedItem(ctx context.Context, queries *db.Queries, userID uuid.UUID, targetType string, targetID int) error {
	if !feed.ValidDismissTarget(targetType) {
		return ErrInvalidDismissType
	}
	exists, err := queries.MediaNewsClusterExists(ctx, int32(targetID))
	if err != nil {
		return err
	}
	if !exists {
		return ErrUnknownDismissTarget
	}
	return queries.InsertFeedDismissal(ctx, db.InsertFeedDismissalParams{
		UserID:     pgconv.UUID(userID),
		TargetType: targetType,
		TargetID:   int32(targetID),
	})
}

// PutTrailerReminder stores a per-user trailer reminder for a film.
func PutTrailerReminder(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, filmID int) error {
	queries := db.New(pool)
	exists, err := queries.FilmExistsByID(ctx, int32(filmID))
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("film not found")
	}
	return queries.UpsertTrailerReminder(ctx, db.UpsertTrailerReminderParams{
		UserID: pgconv.UUID(userID),
		FilmID: int32(filmID),
	})
}
