package collections

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// RefreshProgressForFilm updates progress for every collection containing the film.
func RefreshProgressForFilm(ctx context.Context, queries *db.Queries, userID uuid.UUID, filmID int, unlockAchievements bool) error {
	collectionIDs, err := queries.ListCollectionIDsByFilmID(ctx, int32(filmID))
	if err != nil {
		return err
	}
	for _, collectionID := range collectionIDs {
		if err := refreshUserCollectionProgress(ctx, queries, userID, int(collectionID), unlockAchievements); err != nil {
			return err
		}
	}
	return nil
}

func refreshUserCollectionProgress(ctx context.Context, queries *db.Queries, userID uuid.UUID, collectionID int, unlockAchievements bool) error {
	cid := int32(collectionID)
	uid := pgconv.UUID(userID)

	total, err := queries.CountCollectionFilmsForProgress(ctx, cid)
	if err != nil {
		return err
	}
	rated, err := queries.CountRatedFilmsInCollectionForUser(ctx, db.CountRatedFilmsInCollectionForUserParams{
		CollectionID: cid,
		UserID:       uid,
	})
	if err != nil {
		return err
	}

	var existingCompleted *time.Time
	completedAtRow, err := queries.GetUserCollectionProgressCompletedAt(ctx, db.GetUserCollectionProgressCompletedAtParams{
		UserID:       uid,
		CollectionID: cid,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil {
		existingCompleted = pgconv.TimestamptzPtr(completedAtRow)
	}

	now := time.Now().UTC()
	completedAt := resolveCompletedAt(int(rated), int(total), existingCompleted, now)
	newlyCompleted := existingCompleted == nil && completedAt != nil

	err = queries.UpsertUserCollectionProgress(ctx, db.UpsertUserCollectionProgressParams{
		UserID:       uid,
		CollectionID: cid,
		RatedCount:   rated,
		TotalCount:   total,
		CompletedAt:  pgconv.TimestamptzFromPtr(completedAt),
	})
	if err != nil {
		return err
	}

	_ = newlyCompleted
	_ = unlockAchievements
	return nil
}

func resolveCompletedAt(rated, total int, existing *time.Time, now time.Time) *time.Time {
	if existing != nil {
		return existing
	}
	if total > 0 && rated >= total {
		return &now
	}
	return nil
}
