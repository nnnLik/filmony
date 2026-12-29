package personaldigest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/monthlyrecap"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	tg "github.com/filmony/filmony/backend-go/internal/telegram"
)

// MonthlyBatchOptions optional limits for cron canary runs.
type MonthlyBatchOptions struct {
	// OnlyUsernames: when non-empty, only due recipients whose Telegram username matches (case-insensitive).
	OnlyUsernames []string
}

// MonthlyBatchOptionsFromEnv reads PERSONAL_DIGEST_MONTHLY_ONLY_USERNAMES (comma-separated).
func MonthlyBatchOptionsFromEnv() MonthlyBatchOptions {
	return MonthlyBatchOptions{OnlyUsernames: ParseOnlyUsernames(os.Getenv("PERSONAL_DIGEST_MONTHLY_ONLY_USERNAMES"))}
}

// ParseOnlyUsernames splits comma-separated usernames for digest filters.
func ParseOnlyUsernames(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return strings.Split(raw, ",")
}

// MergeOnlyUsernames combines CLI flag values with env usernames.
func MergeOnlyUsernames(flagValues []string, env string) []string {
	out := append([]string(nil), flagValues...)
	out = append(out, ParseOnlyUsernames(env)...)
	return out
}

// RunMonthlyBatch sends monthly personal digests for the previous complete month.
func RunMonthlyBatch(ctx context.Context, pool *pgxpool.Pool, botToken, botUsername string, opts MonthlyBatchOptions) error {
	year, month := monthlyrecap.PreviousCompleteMonth(time.Now().UTC())
	periodKey := fmt.Sprintf("%d-%02d", year, month)
	ids, err := listDueMonthlyRecipientIDs(ctx, pool, year, month, periodKey)
	if err != nil {
		return err
	}
	if len(opts.OnlyUsernames) > 0 {
		ids, err = filterMonthlyRecipientIDsByUsernames(ctx, pool, ids, opts.OnlyUsernames)
		if err != nil {
			return err
		}
	}
	for _, id := range ids {
		_ = sendMonthlyForRecipient(ctx, pool, botToken, botUsername, id, year, month, periodKey)
	}
	return nil
}

func filterMonthlyRecipientIDsByUsernames(ctx context.Context, pool *pgxpool.Pool, due []uuid.UUID, usernames []string) ([]uuid.UUID, error) {
	allow, err := listUserIDsByLowerUsernames(ctx, pool, usernames)
	if err != nil {
		return nil, err
	}
	if len(allow) == 0 {
		return nil, nil
	}
	allowed := make(map[uuid.UUID]struct{}, len(allow))
	for _, id := range allow {
		allowed[id] = struct{}{}
	}
	out := make([]uuid.UUID, 0, len(due))
	for _, id := range due {
		if _, ok := allowed[id]; ok {
			out = append(out, id)
		}
	}
	return out, nil
}

func listUserIDsByLowerUsernames(ctx context.Context, pool *pgxpool.Pool, usernames []string) ([]uuid.UUID, error) {
	lower := make([]string, 0, len(usernames))
	seen := make(map[string]struct{}, len(usernames))
	for _, name := range usernames {
		n := strings.TrimSpace(strings.ToLower(name))
		if n == "" {
			continue
		}
		if _, dup := seen[n]; dup {
			continue
		}
		seen[n] = struct{}{}
		lower = append(lower, n)
	}
	if len(lower) == 0 {
		return nil, nil
	}
	pgIDs, err := db.New(pool).ListUserIDsByLowerUsernames(ctx, lower)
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
