package profile

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

const maxUserCardCategoryNameLen = 120

var (
	ErrDuplicateCategory = errors.New("duplicate category")
	ErrInvalidCategory   = errors.New("invalid category")
	ErrCategoryNotOwned  = errors.New("category not owned")
)

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// EnsureDefaultUserCardCategory guarantees at least one shelf (Основная) for the owner.
func EnsureDefaultUserCardCategory(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) error {
	q := db.New(pool)
	_, err := q.GetFirstUserCardCategoryID(ctx, pgconv.UUID(userID))
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	_, err = q.InsertDefaultUserCardCategory(ctx, pgconv.UUID(userID))
	if err != nil && isUniqueViolation(err) {
		return nil
	}
	return err
}

func normalizeCategoryName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", fmt.Errorf("%w: empty name", ErrInvalidCategory)
	}
	if utf8.RuneCountInString(trimmed) > maxUserCardCategoryNameLen {
		return "", fmt.Errorf("%w: name too long", ErrInvalidCategory)
	}
	return trimmed, nil
}

// RenameCardCategory updates a shelf name for the owner.
func RenameCardCategory(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, categoryID int, name string) (CategoryItem, error) {
	normalized, err := normalizeCategoryName(name)
	if err != nil {
		return CategoryItem{}, err
	}
	var item CategoryItem
	err = pool.QueryRow(ctx, `
UPDATE user_card_category SET name = $3
WHERE id = $1 AND user_id = $2
RETURNING id, name, created_at`, categoryID, userID, normalized).Scan(&item.ID, &item.Name, &item.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CategoryItem{}, pgx.ErrNoRows
		}
		if isUniqueViolation(err) {
			return CategoryItem{}, ErrDuplicateCategory
		}
		return CategoryItem{}, err
	}
	return item, nil
}

// CreateCardCategory inserts a new shelf for the owner.
func CreateCardCategory(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, name string) (CategoryItem, error) {
	normalized, err := normalizeCategoryName(name)
	if err != nil {
		return CategoryItem{}, err
	}
	row, err := db.New(pool).InsertUserCardCategory(ctx, db.InsertUserCardCategoryParams{
		UserID: pgconv.UUID(userID),
		Name:   normalized,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return CategoryItem{}, ErrDuplicateCategory
		}
		return CategoryItem{}, err
	}
	return CategoryItem{ID: int(row.ID), Name: row.Name, CreatedAt: row.CreatedAt.Time}, nil
}

// ResolveCategoryIDForOwner picks an explicit shelf or the default/first shelf for new cards.
func ResolveCategoryIDForOwner(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, categoryID *int) (int, error) {
	if categoryID != nil && *categoryID > 0 {
		ok, err := categoryOwned(ctx, pool, userID, *categoryID)
		if err != nil {
			return 0, err
		}
		if !ok {
			return 0, ErrCategoryNotOwned
		}
		return *categoryID, nil
	}
	if err := EnsureDefaultUserCardCategory(ctx, pool, userID); err != nil {
		return 0, err
	}
	id, err := db.New(pool).GetFirstUserCardCategoryID(ctx, pgconv.UUID(userID))
	if err != nil {
		return 0, err
	}
	return int(id), nil
}
