package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// InlineQuery is the subset of a Telegram inline query we handle.
type InlineQuery struct {
	ID    string `json:"id"`
	Query string `json:"query"`
	From  struct {
		ID int64 `json:"id"`
	} `json:"from"`
}

// Update is a Telegram webhook payload.
type Update struct {
	InlineQuery *InlineQuery `json:"inline_query"`
}

type inlineFilm struct {
	FilmID    int
	Title     string
	Year      *int
	PosterURL *string
	Rating    *float64
}

type inlineArticle struct {
	Type                string         `json:"type"`
	ID                  string         `json:"id"`
	Title               string         `json:"title"`
	Description         string         `json:"description"`
	ThumbnailURL        string         `json:"thumbnail_url,omitempty"`
	InputMessageContent map[string]any `json:"input_message_content"`
	ReplyMarkup         map[string]any `json:"reply_markup"`
}

// In-memory rate limit: 20 inline queries per user per minute.
type inlineLimiter struct {
	mu   sync.Mutex
	hits map[int64][]time.Time
}

var defaultInlineLimiter = &inlineLimiter{hits: map[int64][]time.Time{}}

func (l *inlineLimiter) allow(userID int64, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	windowStart := now.Add(-time.Minute)
	kept := l.hits[userID][:0]
	for _, ts := range l.hits[userID] {
		if ts.After(windowStart) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= 20 {
		l.hits[userID] = kept
		return false
	}
	l.hits[userID] = append(kept, now)
	return true
}

// BuildInlineResults returns up to 10 personal film cards for an inline query.
func BuildInlineResults(ctx context.Context, pool *pgxpool.Pool, telegramUserID int64, query, botUsername string) ([]inlineArticle, error) {
	if pool == nil {
		return []inlineArticle{}, nil
	}
	var userID uuid.UUID
	err := pool.QueryRow(ctx, `SELECT id FROM "user" WHERE telegram_user_id = $1`, telegramUserID).Scan(&userID)
	if err != nil {
		return []inlineArticle{}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()

	q := strings.TrimSpace(query)
	var films []inlineFilm
	if q == "" {
		films, err = listRecentRatedFilms(ctx, pool, userID, 5)
	} else {
		films, err = searchFilmsForInline(ctx, pool, userID, q, 10)
	}
	if err != nil {
		if ctx.Err() != nil {
			return []inlineArticle{}, nil
		}
		return nil, err
	}
	if len(films) > 10 {
		films = films[:10]
	}

	out := make([]inlineArticle, 0, len(films))
	for _, film := range films {
		out = append(out, articleFromFilm(film, botUsername))
	}
	return out, nil
}

func listRecentRatedFilms(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, limit int) ([]inlineFilm, error) {
	rows, err := pool.Query(ctx, `
SELECT f.id, f.title, f.year, f.poster_url, uc.rating
FROM user_card uc
JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1
  AND uc.is_planned IS FALSE
  AND uc.rating >= 1
  AND uc.film_id IS NOT NULL
ORDER BY uc.completed_at DESC NULLS LAST, uc.id DESC
LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanInlineFilms(rows)
}

func searchFilmsForInline(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, query string, limit int) ([]inlineFilm, error) {
	pattern := "%" + strings.ReplaceAll(strings.ReplaceAll(query, "%", ""), "_", "") + "%"
	rows, err := pool.Query(ctx, `
SELECT f.id, f.title, f.year, f.poster_url, uc.rating
FROM film f
LEFT JOIN user_card uc
  ON uc.film_id = f.id
 AND uc.user_id = $1
 AND uc.is_planned IS FALSE
 AND uc.rating >= 1
WHERE f.title ILIKE $2
ORDER BY f.title ASC, f.id DESC
LIMIT $3`, userID, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanInlineFilms(rows)
}

func scanInlineFilms(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) ([]inlineFilm, error) {
	items := []inlineFilm{}
	for rows.Next() {
		var item inlineFilm
		if err := rows.Scan(&item.FilmID, &item.Title, &item.Year, &item.PosterURL, &item.Rating); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func articleFromFilm(film inlineFilm, botUsername string) inlineArticle {
	yearLabel := ""
	if film.Year != nil {
		yearLabel = fmt.Sprintf(" (%d)", *film.Year)
	}
	ratingText := "Ещё не оценено"
	id := fmt.Sprintf("%d", film.FilmID)
	score := "—"
	if film.Rating != nil {
		ratingText = fmt.Sprintf("Твоя оценка: %g", *film.Rating)
		id = fmt.Sprintf("%d:%g", film.FilmID, *film.Rating)
		score = fmt.Sprintf("%g", *film.Rating)
	}
	thumb := ""
	if film.PosterURL != nil && strings.HasPrefix(*film.PosterURL, "https://") {
		thumb = *film.PosterURL
	}
	start := miniAppURL(botUsername, fmt.Sprintf("film_%d", film.FilmID))
	return inlineArticle{
		Type:         "article",
		ID:           id,
		Title:        film.Title + yearLabel,
		Description:  ratingText,
		ThumbnailURL: thumb,
		InputMessageContent: map[string]any{
			"message_text": fmt.Sprintf("%s%s — %s/10. Смотреть в Filmony", film.Title, yearLabel, score),
		},
		ReplyMarkup: map[string]any{
			"inline_keyboard": [][]map[string]any{{
				{
					"text": "Смотреть в Filmony",
					"web_app": map[string]string{
						"url": start,
					},
				},
			}},
		},
	}
}

// AnswerInlineQuery posts answerInlineQuery to Telegram.
func AnswerInlineQuery(ctx context.Context, apiBase, botToken, inlineID string, results []inlineArticle) error {
	if strings.TrimSpace(botToken) == "" || inlineID == "" {
		return nil
	}
	if apiBase == "" {
		apiBase = "https://api.telegram.org"
	}
	payload := map[string]any{
		"inline_query_id": inlineID,
		"results":         results,
		"cache_time":      30,
		"is_personal":     true,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(apiBase, "/")+"/bot"+botToken+"/answerInlineQuery", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("answerInlineQuery status %d", resp.StatusCode)
	}
	return nil
}

// AllowInlineQuery applies the in-memory 20/min limit.
func AllowInlineQuery(telegramUserID int64) bool {
	return defaultInlineLimiter.allow(telegramUserID, time.Now())
}
