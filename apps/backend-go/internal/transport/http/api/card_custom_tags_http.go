package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/filmony/filmony/backend-go/internal/achievements"
	"github.com/filmony/filmony/backend-go/internal/apijson"
	"github.com/filmony/filmony/backend-go/internal/cards"
)

func isUserCardUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return true
	}
	return false
}

func parseCustomTagsField(body map[string]any) ([]string, bool, error) {
	raw, ok := body["custom_tags"]
	if !ok {
		return nil, false, nil
	}
	if raw == nil {
		return []string{}, true, nil
	}
	arr, ok := raw.([]any)
	if !ok {
		return nil, true, fmt.Errorf("custom_tags must be an array of strings")
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		s, ok := item.(string)
		if !ok {
			return nil, true, fmt.Errorf("custom_tags must be an array of strings")
		}
		out = append(out, s)
	}
	return out, true, nil
}

func (d *Deps) writeCardDetailOK(w http.ResponseWriter, r *http.Request, cardID int, viewerID uuid.UUID, unlocked []achievements.UnlockedAchievement) bool {
	detail, err := cards.GetDetail(r.Context(), d.DB.Pool, d.DB.Queries, cardID, viewerID)
	if err != nil {
		if errors.Is(err, cards.ErrNotFound) {
			apijson.DetailError(w, http.StatusNotFound, "not found")
			return false
		}
		d.Logger.Error("card detail", "err", err, "card_id", cardID)
		apijson.DetailError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	if len(unlocked) > 0 {
		items, err := achievements.CreateUnlockedFromEvaluation(r.Context(), d.DB.Queries, viewerID, unlocked)
		if err != nil {
			d.Logger.Error("create unlocked achievements", "err", err)
		} else {
			detail.NewlyUnlockedAchievements = items
		}
	}
	apijson.Write(w, http.StatusOK, detail)
	return true
}

func (d *Deps) replaceCardCustomTags(ctx context.Context, cardID int, tags []string) error {
	return cards.ReplaceCustomTags(ctx, d.DB.Queries, cardID, tags)
}

func (d *Deps) mergeRatedCardOnCreateConflict(
	ctx context.Context,
	cardID int,
	userID uuid.UUID,
	rating float64,
	company, moodBefore, moodAfter, watchNote string,
	catID int,
	displayTitle *string,
	displayCover, displaySummary, sourceURL *string,
) error {
	_, err := d.DB.Exec(ctx, `
UPDATE user_card SET
  rating = $3,
  company = COALESCE(NULLIF($4, ''), company),
  mood_before = COALESCE(NULLIF($5, ''), mood_before),
  mood_after = COALESCE(NULLIF($6, ''), mood_after),
  watch_note = COALESCE(NULLIF($7, ''), watch_note),
  user_card_category_id = $8,
  display_title = COALESCE($9, display_title),
  display_cover_url = COALESCE($10, display_cover_url),
  display_summary = COALESCE($11, display_summary),
  source_url = COALESCE($12, source_url),
  updated_at = now()
WHERE id = $1 AND user_id = $2`, cardID, userID, rating, company, moodBefore, moodAfter, watchNote, catID, displayTitle, nullStringPtr(displayCover), nullStringPtr(displaySummary), nullStringPtr(sourceURL))
	return err
}

func (d *Deps) existingRatedCardID(ctx context.Context, userID uuid.UUID, filmID *int, catalogID int, provider, externalID string) (int, bool) {
	switch {
	case filmID != nil:
		var id int
		err := d.DB.QueryRow(ctx, `
SELECT id FROM user_card
WHERE user_id = $1 AND film_id = $2 AND is_planned IS NOT TRUE AND rating >= 1
ORDER BY id DESC LIMIT 1`, userID, *filmID).Scan(&id)
		return id, err == nil
	case catalogID > 0:
		var id int
		err := d.DB.QueryRow(ctx, `
SELECT id FROM user_card
WHERE user_id = $1 AND catalog_item_id = $2 AND is_planned IS NOT TRUE AND rating >= 1
ORDER BY id DESC LIMIT 1`, userID, catalogID).Scan(&id)
		return id, err == nil
	case externalID != "" && (provider == "kinopoisk" || provider == "youtube"):
		var id int
		err := d.DB.QueryRow(ctx, `
SELECT id FROM user_card
WHERE user_id = $1 AND provider = $2 AND external_id = $3 AND is_planned IS NOT TRUE AND rating >= 1
ORDER BY id DESC LIMIT 1`, userID, provider, externalID).Scan(&id)
		return id, err == nil
	default:
		return 0, false
	}
}
