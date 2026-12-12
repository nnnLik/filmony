package yearrecap

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BuildNative aggregates the viewer's rated cards for the year and stores a snapshot.
func BuildNative(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, year int) (Snapshot, error) {
	ok, err := IsEligible(ctx, pool, userID, year)
	if err != nil {
		return Snapshot{}, err
	}
	if !ok {
		return Snapshot{}, ErrNotFound
	}
	var cards int
	err = pool.QueryRow(ctx, `
SELECT COUNT(*)::int FROM user_card
WHERE user_id = $1 AND is_planned IS FALSE AND rating >= 1
  AND EXTRACT(YEAR FROM COALESCE(completed_at, created_at)) = $2`, userID, year).Scan(&cards)
	if err != nil {
		return Snapshot{}, err
	}
	type filmRow struct {
		CardID int
		FilmID *int
		Title  string
		Poster *string
		Rating float64
		Year   *int
	}
	rows, err := pool.Query(ctx, `
SELECT uc.id, uc.film_id, COALESCE(f.title, uc.display_title, ''), f.poster_url, uc.rating, f.year
FROM user_card uc
LEFT JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE AND uc.rating >= 1
  AND EXTRACT(YEAR FROM COALESCE(uc.completed_at, uc.created_at)) = $2
ORDER BY uc.rating DESC, uc.id DESC
LIMIT 10`, userID, year)
	if err != nil {
		return Snapshot{}, err
	}
	defer rows.Close()
	top := make([]map[string]any, 0)
	var avg float64
	n := 0
	for rows.Next() {
		var fr filmRow
		if err := rows.Scan(&fr.CardID, &fr.FilmID, &fr.Title, &fr.Poster, &fr.Rating, &fr.Year); err != nil {
			return Snapshot{}, err
		}
		avg += fr.Rating
		n++
		top = append(top, map[string]any{
			"card_id": fr.CardID, "film_id": fr.FilmID, "catalog_item_id": nil,
			"title": fr.Title, "poster_url": fr.Poster, "rating": fr.Rating, "year": fr.Year,
		})
	}
	if err := rows.Err(); err != nil {
		return Snapshot{}, err
	}
	if n > 0 {
		avg = avg / float64(n)
	}
	bars := make([]map[string]any, 12)
	for m := 1; m <= 12; m++ {
		bars[m-1] = map[string]any{"month": m, "count": 0}
	}
	payload := map[string]any{
		"user_id": userID.String(), "year": year, "is_final": false,
		"generated_at": time.Now().UTC().Format(time.RFC3339), "payload_version": PayloadVersion,
		"features": map[string]any{},
		"activity": map[string]any{
			"cards_year": cards, "ratings_year": cards, "comments_year": 0, "reactions_year": 0,
			"posts_year": 0, "coview_year": 0, "quiz_sessions_year": 0, "active_months": 0,
			"monthly_bars": bars, "peak_month": nil, "max_day_cards": 0, "burst_days": 0,
			"backfill_share": 0, "night_share": 0, "weekend_share": 0, "longest_streak": 0,
		},
		"archive": map[string]any{
			"total_cards": cards, "film_cards": cards, "game_cards": 0, "youtube_cards": 0, "manual_cards": 0,
			"archive_min_year": nil, "archive_max_year": nil, "decade_count": 0, "country_count": 0,
			"oldest_film": nil, "newest_film": nil,
		},
		"taste": map[string]any{
			"genre_breakdown": []any{}, "decade_breakdown": []any{}, "country_breakdown": []any{},
			"tag_breakdown": []any{}, "mood_breakdown": []any{}, "company_breakdown": []any{},
		},
		"people": map[string]any{
			"director_breakdown": []any{}, "actor_breakdown": []any{}, "franchise_breakdown": []any{},
		},
		"contrast": map[string]any{
			"avg_user_rating": avg, "avg_kinopoisk": nil, "avg_imdb": nil,
			"delta_kinopoisk": nil, "delta_imdb": nil, "most_underrated": nil, "most_overrated": nil,
		},
		"top": map[string]any{
			"top_films_year": top, "top_films_all_time": top, "top_games": []any{}, "top_youtube": []any{},
		},
		"firsts": map[string]any{
			"first_card_ever": nil, "first_card_year": nil, "first_rating_10": nil, "first_rating_1": nil,
			"first_country": nil, "first_director": nil, "first_game": nil, "first_youtube": nil,
		},
		"achievements": map[string]any{
			"marathons": []any{}, "collections": []any{}, "achievements": []any{}, "stamps": []any{}, "rarest_achievement": nil,
		},
		"social":     map[string]any{"taste_match_top": []any{}, "quiz_knowledge": nil, "controversy": nil, "top_companion": nil},
		"community":  map[string]any{"most_added_film_year": nil, "highest_rated_film_year": nil, "community_avg_rating": nil, "percentiles": map[string]any{}},
		"archetype":  map[string]any{"id": "steady", "title": "Ровный год", "description": "Год в оценках", "matched_features": map[string]any{}},
		"theme":      map[string]any{"accent": "#7C5CFF", "accent_secondary": "#1B1B1F", "texture": "grain", "icon": "film"},
		"soundtrack": map[string]any{"id": "", "url": "", "title": "", "mood": ""},
		"slides": []any{
			map[string]any{"kind": "activity", "eyebrow": "Год", "big_value": cards, "headline": "Оценки за год", "twist": "", "data": map[string]any{}},
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return Snapshot{}, err
	}
	if err := SeedSnapshot(ctx, pool, userID, year, raw, false); err != nil {
		return Snapshot{}, err
	}
	return Snapshot{UserID: userID, Year: year, Payload: raw, PayloadVersion: PayloadVersion}, nil
}
