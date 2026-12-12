package personaldigest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/monthlyrecap"
	tg "github.com/filmony/filmony/backend-go/internal/telegram"
)

// RunWeeklyBatch sends weekly personal digests for the previous complete ISO week.
func RunWeeklyBatch(ctx context.Context, pool *pgxpool.Pool, botToken, botUsername string) error {
	periodKey, _, _, err := PreviousCompleteISOWeek(time.Now().UTC())
	if err != nil {
		return err
	}
	ids, err := listDueWeeklyRecipientIDs(ctx, pool, periodKey)
	if err != nil {
		return err
	}
	for _, id := range ids {
		_ = sendWeeklyForRecipient(ctx, pool, botToken, botUsername, id, periodKey)
	}
	return nil
}

// RunMonthlyBatch sends monthly personal digests for the previous complete month.
func RunMonthlyBatch(ctx context.Context, pool *pgxpool.Pool, botToken, botUsername string) error {
	year, month := monthlyrecap.PreviousCompleteMonth(time.Now().UTC())
	periodKey := fmt.Sprintf("%d-%02d", year, month)
	ids, err := listDueMonthlyRecipientIDs(ctx, pool, year, month, periodKey)
	if err != nil {
		return err
	}
	for _, id := range ids {
		_ = sendMonthlyForRecipient(ctx, pool, botToken, botUsername, id, year, month, periodKey)
	}
	return nil
}

func listDueWeeklyRecipientIDs(ctx context.Context, pool *pgxpool.Pool, periodKey string) ([]uuid.UUID, error) {
	start, end, err := weekBoundsForPeriodKey(periodKey)
	if err != nil {
		return nil, err
	}
	rows, err := pool.Query(ctx, `
SELECT u.id FROM "user" u
WHERE u.telegram_user_id IS NOT NULL
AND EXISTS (
  SELECT 1 FROM user_card uc
  WHERE uc.user_id = u.id AND uc.is_planned = false
    AND COALESCE(uc.completed_at, uc.updated_at) >= $1
    AND COALESCE(uc.completed_at, uc.updated_at) < $2
)
AND NOT EXISTS (
  SELECT 1 FROM personal_digest_delivery_state d
  WHERE d.user_id = u.id AND d.period = 'week' AND d.period_key = $3
)
ORDER BY u.id ASC`, start, end, periodKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func listDueMonthlyRecipientIDs(ctx context.Context, pool *pgxpool.Pool, year, month int, periodKey string) ([]uuid.UUID, error) {
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	rows, err := pool.Query(ctx, `
SELECT u.id FROM "user" u
WHERE u.telegram_user_id IS NOT NULL
AND EXISTS (
  SELECT 1 FROM user_card uc
  WHERE uc.user_id = u.id AND uc.is_planned = false
    AND COALESCE(uc.completed_at, uc.updated_at) >= $1
    AND COALESCE(uc.completed_at, uc.updated_at) < $2
)
AND NOT EXISTS (
  SELECT 1 FROM personal_digest_delivery_state d
  WHERE d.user_id = u.id AND d.period = 'month' AND d.period_key = $3
)
ORDER BY u.id ASC`, start, end, periodKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func sendWeeklyForRecipient(ctx context.Context, pool *pgxpool.Pool, botToken, botUsername string, userID uuid.UUID, periodKey string) error {
	if _, err := BuildWeeklyJSON(ctx, pool, userID, periodKey); err != nil {
		return nil
	}
	chat, ok, err := tg.TelegramChatID(ctx, pool, userID)
	if err != nil || !ok {
		return err
	}
	body := fmt.Sprintf("📅 <b>Сводка недели</b> (%s)\n\n%s", periodKey, tg.HTMLWeeklyDigestDeepLinkBlock(botUsername, periodKey, ""))
	if err := tg.DeliverHTMLEngagement(ctx, botToken, chat, body, nil); err != nil {
		return err
	}
	hash := sha256.Sum256([]byte(body))
	_, err = pool.Exec(ctx, `
INSERT INTO personal_digest_delivery_state (user_id, period, period_key, sent_at, payload_hash)
VALUES ($1, 'week', $2, $3, $4)
ON CONFLICT (user_id, period, period_key) DO NOTHING`, userID, periodKey, time.Now().UTC(), hex.EncodeToString(hash[:]))
	return err
}

func sendMonthlyForRecipient(ctx context.Context, pool *pgxpool.Pool, botToken, botUsername string, userID uuid.UUID, year, month int, periodKey string) error {
	_, err := monthlyrecap.BuildJSON(ctx, pool, userID, year, month)
	if err != nil {
		return nil
	}
	chat, ok, err := tg.TelegramChatID(ctx, pool, userID)
	if err != nil || !ok {
		return err
	}
	body := fmt.Sprintf("📊 <b>Итоги месяца</b>\n\n%s", tg.HTMLRecapDeepLinkBlock(botUsername, year, month, ""))
	if err := tg.DeliverHTMLEngagement(ctx, botToken, chat, body, nil); err != nil {
		return err
	}
	hash := sha256.Sum256([]byte(body))
	_, err = pool.Exec(ctx, `
INSERT INTO personal_digest_delivery_state (user_id, period, period_key, sent_at, payload_hash)
VALUES ($1, 'month', $2, $3, $4)
ON CONFLICT (user_id, period, period_key) DO NOTHING`, userID, periodKey, time.Now().UTC(), hex.EncodeToString(hash[:]))
	return err
}
