package cards

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/filmjson"
)

// ApplyFilmGenresFromCreate updates film.genres when the client sends genres with a rated card.
func ApplyFilmGenresFromCreate(ctx context.Context, pool *pgxpool.Pool, filmID *int, genres []string) error {
	if filmID == nil || *filmID <= 0 || len(genres) == 0 {
		return nil
	}
	raw, err := filmjson.MarshalStringArray(genres)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `UPDATE film SET genres = $2::json WHERE id = $1`, *filmID, raw)
	return err
}
