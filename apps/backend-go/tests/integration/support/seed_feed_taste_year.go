package support

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/yearrecap"
)

// SeedFeedPost inserts a feed post and returns its id.
func SeedFeedPost(t *testing.T, pool *pgxpool.Pool, userID uuid.UUID, body string) int {
	t.Helper()
	var id int
	err := pool.QueryRow(context.Background(), `
INSERT INTO feed_post (user_id, body, created_at) VALUES ($1, $2, $3) RETURNING id`,
		userID, body, time.Now().UTC()).Scan(&id)
	if err != nil {
		t.Fatalf("seed feed post: %v", err)
	}
	return id
}

// SeedFeedPostComment inserts a comment on a post.
func SeedFeedPostComment(t *testing.T, pool *pgxpool.Pool, postID int, userID uuid.UUID, text string, parent *int) int {
	t.Helper()
	var id int
	err := pool.QueryRow(context.Background(), `
INSERT INTO feed_post_comment (feed_post_id, user_id, text, parent_comment_id, created_at)
VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		postID, userID, text, parent, time.Now().UTC()).Scan(&id)
	if err != nil {
		t.Fatalf("seed feed post comment: %v", err)
	}
	return id
}

// SeedYearRecapSnapshot stores a JSON payload for year recap reads.
func SeedYearRecapSnapshot(t *testing.T, pool *pgxpool.Pool, userID uuid.UUID, year int, hidden bool) {
	t.Helper()
	payload, _ := json.Marshal(map[string]any{
		"archetype": map[string]any{"title": "Test Archetype"},
		"top": map[string]any{
			"top_films_year": []map[string]any{{"title": "Film A", "rating": 9.5}},
		},
	})
	if err := yearrecap.SeedSnapshot(context.Background(), pool, userID, year, payload, hidden); err != nil {
		t.Fatalf("seed year recap: %v", err)
	}
}

// SeedTasteQuizSession inserts an active session with one card.
func SeedTasteQuizSession(t *testing.T, pool *pgxpool.Pool, guesserID, ownerID uuid.UUID) uuid.UUID {
	t.Helper()
	sessionID := uuid.New()
	sessionCardID := uuid.New()
	filmID := SeedFilm(t, pool, 994001, "Session Film", []string{"драма"}, 994001, "Dir")
	userCardID := SeedUserCardRating(t, pool, ownerID, filmID, 994001, 8.0)
	_, err := pool.Exec(context.Background(), `
INSERT INTO taste_quiz_session (id, guesser_user_id, owner_user_id, status, round_points, started_at)
VALUES ($1, $2, $3, 'active', 0, $4)`,
		sessionID, guesserID, ownerID, time.Now().UTC())
	if err != nil {
		t.Fatalf("seed taste quiz session: %v", err)
	}
	_, err = pool.Exec(context.Background(), `
INSERT INTO taste_quiz_session_card (
  id, session_id, card_id, order_index, snapshot_title, snapshot_company, snapshot_mood_before,
  snapshot_owner_rating, snapshot_mood_after, snapshot_watch_note
) VALUES ($1, $2, $3, 0, 'Title', 'alone', 'neutral', 8, 'enjoyed', '')`,
		sessionCardID, sessionID, userCardID)
	if err != nil {
		t.Fatalf("seed taste quiz session card: %v", err)
	}
	return sessionID
}

// SeedTasteQuizInvite inserts a non-expired invite token.
func SeedTasteQuizInvite(t *testing.T, pool *pgxpool.Pool, ownerID uuid.UUID, token string) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
INSERT INTO taste_quiz_invite (id, owner_user_id, token, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5)`,
		uuid.New(), ownerID, token, time.Now().UTC().Add(24*time.Hour), time.Now().UTC())
	if err != nil {
		t.Fatalf("seed taste quiz invite: %v", err)
	}
}

// SeedRatedCards inserts count rated cards for taste quiz gate.
func SeedRatedCards(t *testing.T, pool *pgxpool.Pool, ownerID uuid.UUID, count int, baseKinopoisk int) {
	t.Helper()
	for i := 0; i < count; i++ {
		kp := baseKinopoisk + i
		filmID := SeedFilm(t, pool, kp, "Quiz Film", []string{"драма"}, kp, "Dir")
		SeedUserCardRating(t, pool, ownerID, filmID, kp, 7.0)
	}
}
