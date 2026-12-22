package cards

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

// ListWatchedInlinePicker searches the viewer's rated cards for ⟦c{id}⟧ pickers.
func ListWatchedInlinePicker(ctx context.Context, queries *db.Queries, userID uuid.UUID, query string, limit int) (WatchedPickerPage, error) {
	if limit < 1 {
		limit = 30
	}
	if limit > 80 {
		limit = 80
	}
	q := strings.TrimSpace(query)
	uid := pgconv.UUID(userID)
	limit32, err := safeint.Int32FromInt(limit)
	if err != nil {
		return WatchedPickerPage{}, err
	}
	items := make([]WatchedPickerRow, 0)
	if q != "" {
		like := "%" + escapeILIKE(q) + "%"
		rows, err := queries.ListWatchedPickerByUserWithQuery(ctx, db.ListWatchedPickerByUserWithQueryParams{
			UserID:     uid,
			LikeEscape: []byte(like),
			Limit:      limit32,
		})
		if err != nil {
			return WatchedPickerPage{}, err
		}
		for _, row := range rows {
			items = append(items, WatchedPickerRow{
				MovieCardID: int(row.ID),
				FilmTitle:   fmt.Sprint(row.FilmTitle),
				FilmYear:    pgconv.Int4Ptr(row.Year),
			})
		}
	} else {
		rows, err := queries.ListWatchedPickerByUser(ctx, db.ListWatchedPickerByUserParams{
			UserID: uid,
			Limit:  limit32,
		})
		if err != nil {
			return WatchedPickerPage{}, err
		}
		for _, row := range rows {
			items = append(items, WatchedPickerRow{
				MovieCardID: int(row.ID),
				FilmTitle:   fmt.Sprint(row.FilmTitle),
				FilmYear:    pgconv.Int4Ptr(row.Year),
			})
		}
	}
	if items == nil {
		items = []WatchedPickerRow{}
	}
	return WatchedPickerPage{Items: items}, nil
}

func escapeILIKE(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}
