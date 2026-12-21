package personaldigest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/monthlyrecap"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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
	pgIDs, err := db.New(pool).ListPersonalDigestWeeklyDueRecipientIDs(ctx, db.ListPersonalDigestWeeklyDueRecipientIDsParams{
		CompletedAt:   pgtype.Timestamptz{Time: start, Valid: true},
		CompletedAt_2: pgtype.Timestamptz{Time: end, Valid: true},
		PeriodKey:     periodKey,
	})
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, len(pgIDs))
	for i, id := range pgIDs {
		out[i] = pgconv.FromUUID(id)
	}
	return out, nil
}

func listDueMonthlyRecipientIDs(ctx context.Context, pool *pgxpool.Pool, year, month int, periodKey string) ([]uuid.UUID, error) {
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	pgIDs, err := db.New(pool).ListPersonalDigestMonthlyDueRecipientIDs(ctx, db.ListPersonalDigestMonthlyDueRecipientIDsParams{
		CompletedAt:   pgtype.Timestamptz{Time: start, Valid: true},
		CompletedAt_2: pgtype.Timestamptz{Time: end, Valid: true},
		PeriodKey:     periodKey,
	})
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, len(pgIDs))
	for i, id := range pgIDs {
		out[i] = pgconv.FromUUID(id)
	}
	return out, nil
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
	return db.New(pool).InsertPersonalDigestDeliveryState(ctx, db.InsertPersonalDigestDeliveryStateParams{
		UserID:      pgconv.UUID(userID),
		Period:      "week",
		PeriodKey:   periodKey,
		SentAt:      pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		PayloadHash: pgtype.Text{String: hex.EncodeToString(hash[:]), Valid: true},
	})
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
	return db.New(pool).InsertPersonalDigestDeliveryState(ctx, db.InsertPersonalDigestDeliveryStateParams{
		UserID:      pgconv.UUID(userID),
		Period:      "month",
		PeriodKey:   periodKey,
		SentAt:      pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		PayloadHash: pgtype.Text{String: hex.EncodeToString(hash[:]), Valid: true},
	})
}
