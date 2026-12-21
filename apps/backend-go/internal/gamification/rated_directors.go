package gamification

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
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
	rows, err := pool.Query(ctx, `
SELECT f.primary_director_kinopoisk_id, f.primary_director_name, COUNT(uc.id)
FROM user_card uc
JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned = false AND uc.rating >= 1
  AND f.primary_director_kinopoisk_id IS NOT NULL
GROUP BY f.primary_director_kinopoisk_id, f.primary_director_name
ORDER BY COUNT(uc.id) DESC, f.primary_director_name ASC`, userID)
	if err != nil {
		return RatedDirectorsList{}, err
	}
	defer rows.Close()
	var items []RatedDirectorItem
	for rows.Next() {
		var item RatedDirectorItem
		var name *string
		if err := rows.Scan(&item.KinopoiskID, &name, &item.Count); err != nil {
			return RatedDirectorsList{}, err
		}
		if name != nil {
			item.Name = *name
		}
		items = append(items, item)
	}
	if items == nil {
		items = []RatedDirectorItem{}
	}
	return RatedDirectorsList{Items: items}, rows.Err()
}
