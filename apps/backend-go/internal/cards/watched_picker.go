package cards

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListWatchedInlinePicker searches the viewer's rated cards for ⟦c{id}⟧ pickers.
func ListWatchedInlinePicker(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, query string, limit int) (WatchedPickerPage, error) {
	if limit < 1 {
		limit = 30
	}
	if limit > 80 {
		limit = 80
	}
	q := strings.TrimSpace(query)
	base := `
SELECT uc.id, COALESCE(NULLIF(f.title, ''), NULLIF(uc.display_title, ''), 'Untitled'), f.year
FROM user_card uc
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE`
	args := []any{userID}
	if q != "" {
		like := "%" + escapeILIKE(q) + "%"
		base += ` AND (f.title ILIKE $2 ESCAPE '\' OR uc.display_title ILIKE $2 ESCAPE '\')`
		args = append(args, like)
	}
	base += ` ORDER BY uc.completed_at DESC NULLS LAST, uc.id DESC LIMIT ` + fmt.Sprintf("%d", limit)

	rows, err := pool.Query(ctx, base, args...)
	if err != nil {
		return WatchedPickerPage{}, err
	}
	defer rows.Close()
	items := make([]WatchedPickerRow, 0)
	for rows.Next() {
		var row WatchedPickerRow
		if err := rows.Scan(&row.MovieCardID, &row.FilmTitle, &row.FilmYear); err != nil {
			return WatchedPickerPage{}, err
		}
		items = append(items, row)
	}
	if items == nil {
		items = []WatchedPickerRow{}
	}
	return WatchedPickerPage{Items: items}, rows.Err()
}

func escapeILIKE(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}
