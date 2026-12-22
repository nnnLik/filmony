package watchlist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

var ErrWatchlistEntryNotFound = errors.New("watchlist entry not found")

// PatchEntryInput updates a watchlist row and its planned user_card metadata.
type PatchEntryInput struct {
	UserID           uuid.UUID
	EntryID          int
	Company          string
	WatchNote        string
	CategoryID       *int
	WatchWithUserIDs []uuid.UUID
	WatchTag         string
}

// PatchEntry applies editable watchlist / planned-card fields.
func PatchEntry(ctx context.Context, pool *pgxpool.Pool, in PatchEntryInput) error {
	queries := db.New(pool)
	entryID32, err := safeint.Int32FromInt(in.EntryID)
	if err != nil {
		return err
	}
	row, err := queries.GetWatchlistEntryByUserAndID(ctx, db.GetWatchlistEntryByUserAndIDParams{
		UserID: pgconv.UUID(in.UserID),
		ID:     entryID32,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrWatchlistEntryNotFound
		}
		return err
	}
	plannedByKey, err := LoadPlannedUserCardIDsByKey(ctx, pool, in.UserID)
	if err != nil {
		return err
	}
	plannedID, ok := plannedByKey[row.CardID]
	if !ok {
		return fmt.Errorf("planned card missing for entry")
	}
	catID, err := resolveCategoryIDForPatch(ctx, pool, in.UserID, in.CategoryID)
	if err != nil {
		return err
	}
	company := strings.TrimSpace(in.Company)
	if company == "" {
		company = "alone"
	}
	watchWith := in.WatchWithUserIDs
	if watchWith == nil {
		watchWith = []uuid.UUID{}
	}
	watchJSON, err := json.Marshal(watchWith)
	if err != nil {
		return err
	}
	plannedID32, err := safeint.Int32FromInt(plannedID)
	if err != nil {
		return err
	}
	catID32, err := safeint.Int32FromInt(catID)
	if err != nil {
		return err
	}
	if err := queries.UpdatePlannedUserCardMeta(ctx, db.UpdatePlannedUserCardMetaParams{
		ID:                 plannedID32,
		Company:            company,
		UserCardCategoryID: catID32,
		WatchNote:          strings.TrimSpace(in.WatchNote),
	}); err != nil {
		return err
	}
	tag := strings.TrimSpace(in.WatchTag)
	if err := queries.UpdateWatchlistEntrySocial(ctx, db.UpdateWatchlistEntrySocialParams{
		ID:               entryID32,
		UserID:           pgconv.UUID(in.UserID),
		Column3:          tag,
		WatchWithUserIds: watchJSON,
	}); err != nil {
		return err
	}
	return nil
}

func resolveCategoryIDForPatch(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, categoryID *int) (int, error) {
	if categoryID != nil && *categoryID > 0 {
		categoryID32, err := safeint.Int32FromInt(*categoryID)
		if err != nil {
			return 0, err
		}
		_, err = db.New(pool).UserCardCategoryOwnedByUser(ctx, db.UserCardCategoryOwnedByUserParams{
			UserID: pgconv.UUID(userID),
			ID:     categoryID32,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return 0, ErrCategoryNotOwned
			}
			return 0, err
		}
		return *categoryID, nil
	}
	return resolveCategoryID(ctx, pool, userID, categoryID)
}
