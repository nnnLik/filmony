package gamification

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
)

// RatedDirectorItem matches RatedDirectorItemResponse.
type RatedDirectorItem struct {
	KinopoiskID int    `json:"kinopoisk_id"`
	Name        string `json:"name"`
	Count       int    `json:"count"`
}

// RatedDirectorsList matches RatedDirectorsListResponse.
type RatedDirectorsList struct {
	Items []RatedDirectorItem `json:"items"`
}

// ListRatedDirectors mirrors ListUserRatedDirectorsService.
func ListRatedDirectors(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (RatedDirectorsList, error) {
	sqlRows, err := db.New(pool).ListUserRatedDirectorCounts(ctx, pgconv.UUID(userID))
	if err != nil {
		return RatedDirectorsList{}, err
	}
	var items []RatedDirectorItem
	for _, row := range sqlRows {
		if !row.PrimaryDirectorKinopoiskID.Valid {
			continue
		}
		item := RatedDirectorItem{
			KinopoiskID: int(row.PrimaryDirectorKinopoiskID.Int32),
			Count:       int(row.Count),
		}
		if row.PrimaryDirectorName.Valid {
			item.Name = row.PrimaryDirectorName.String
		}
		items = append(items, item)
	}
	if items == nil {
		items = []RatedDirectorItem{}
	}
	return RatedDirectorsList{Items: items}, nil
}
