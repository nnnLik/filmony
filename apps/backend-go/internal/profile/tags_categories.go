package profile

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// ListMovieCardTags returns tag frequency for profile filters.
func ListMovieCardTags(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, limit int) (TagStatsPage, error) {
	if limit < 1 {
		limit = 200
	}
	if limit > 500 {
		limit = 500
	}
	limit32, err := safeint.Int32FromInt(limit)
	if err != nil {
		return TagStatsPage{}, err
	}
	rows, err := db.New(pool).ListMovieCardTagStatsByUser(ctx, db.ListMovieCardTagStatsByUserParams{
		UserID: pgconv.UUID(userID),
		Limit:  limit32,
	})
	if err != nil {
		return TagStatsPage{}, err
	}
	items := make([]TagStatItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, TagStatItem{Tag: row.Tag, UseCount: int(row.Column2)})
	}
	return TagStatsPage{Items: items}, nil
}

// ListCardCategories lists shelves for public profile filter UI.
func ListCardCategories(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (CategoryListResponse, error) {
	rows, err := db.New(pool).ListUserCardCategoriesByUser(ctx, pgconv.UUID(userID))
	if err != nil {
		return CategoryListResponse{}, err
	}
	items := make([]CategoryItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, CategoryItem{ID: int(row.ID), Name: row.Name, CreatedAt: row.CreatedAt.Time})
	}
	return CategoryListResponse{Items: items}, nil
}

// CategoryOwnedByUser reports whether the shelf belongs to the user.
func CategoryOwnedByUser(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, categoryID int) (bool, error) {
	return categoryOwned(ctx, pool, userID, categoryID)
}

func categoryOwned(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, categoryID int) (bool, error) {
	categoryID32, err := safeint.Int32FromInt(categoryID)
	if err != nil {
		return false, err
	}
	_, err = db.New(pool).UserCardCategoryOwnedByUser(ctx, db.UserCardCategoryOwnedByUserParams{
		ID: categoryID32, UserID: pgconv.UUID(userID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
