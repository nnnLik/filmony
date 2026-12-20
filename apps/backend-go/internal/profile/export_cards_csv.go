package profile

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/telegram"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var exportFilenameSlugRe = regexp.MustCompile(`^[a-z0-9_-]+$`)

type exportCardRow struct {
	cardRow
	updatedAt time.Time
}

// ExportMyUserCardsCSVToTelegram builds a UTF-8 CSV of all rated cards and sends it via Telegram DM.
func ExportMyUserCardsCSVToTelegram(
	ctx context.Context,
	pool *pgxpool.Pool,
	userID uuid.UUID,
	telegramUserID int64,
	profileSlug, botToken string,
) error {
	rows, tagsByCard, err := loadExportCardRows(ctx, pool, userID)
	if err != nil {
		return err
	}
	csvBytes, err := movieCardsToCSVBytes(rows, tagsByCard)
	if err != nil {
		return err
	}
	today := time.Now().UTC().Format("20060102")
	filename := fmt.Sprintf("filmony-cards-%s-%s.csv", safeExportFilenameSlug(profileSlug), today)
	return telegram.SendDocument(ctx, botToken, telegramUserID, filename, "text/csv", csvBytes, "Экспорт карточек Filmony")
}

func loadExportCardRows(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]exportCardRow, map[int][]string, error) {
	const q = `
SELECT uc.id, uc.provider, uc.external_id, uc.film_id, f.kinopoisk_id, f.genres,
       f.primary_director_kinopoisk_id, f.primary_director_name, f.title, f.year, f.poster_url,
       uc.catalog_item_id, uc.display_title, uc.display_cover_url, uc.rating, uc.company,
       uc.mood_before, uc.mood_after, uc.watch_note, uc.is_favorite, uc.user_card_category_id,
       uc.audio_url, uc.completed_at, uc.favorite_marked_at, g.released, g.background_image, uc.updated_at
FROM user_card uc
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
LEFT JOIN game g ON g.id = ci.game_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
ORDER BY uc.id DESC`

	dbRows, err := pool.Query(ctx, q, userID)
	if err != nil {
		return nil, nil, err
	}
	defer dbRows.Close()

	var raw []exportCardRow
	for dbRows.Next() {
		var r exportCardRow
		if err := dbRows.Scan(
			&r.id, &r.provider, &r.externalID, &r.filmID, &r.kpID, &r.genres,
			&r.dirKp, &r.dirName, &r.filmTitle, &r.filmYear, &r.poster,
			&r.catItem, &r.displayTitle, &r.cover, &r.rating, &r.company,
			&r.moodB, &r.moodA, &r.watch, &r.isFavorite, &r.catID, &r.audio, &r.completed, &r.favoriteMarked, &r.gameReleased, &r.gameBackground,
			&r.updatedAt,
		); err != nil {
			return nil, nil, err
		}
		r.watch = normalizeWatchNoteForCSV(r.watch)
		raw = append(raw, r)
	}
	if err := dbRows.Err(); err != nil {
		return nil, nil, err
	}

	cardIDs := make([]int, 0, len(raw))
	for _, r := range raw {
		cardIDs = append(cardIDs, r.id)
	}
	tagsByCard, err := loadTagsForCards(ctx, pool, cardIDs)
	if err != nil {
		return nil, nil, err
	}
	return raw, tagsByCard, nil
}

func movieCardsToCSVBytes(rows []exportCardRow, tagsByCard map[int][]string) ([]byte, error) {
	buf := &bytes.Buffer{}
	buf.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(buf)
	if err := w.Write([]string{
		"card_id", "film_id", "kinopoisk_id", "provider", "external_id", "title", "year", "genres",
		"rating", "company", "mood_before", "mood_after", "custom_tags", "watch_note", "poster_url", "updated_at",
	}); err != nil {
		return nil, err
	}
	for _, r := range rows {
		tags := tagsByCard[r.id]
		item := mapCardRow(r.cardRow, map[int]string{}, tags)
		poster := ""
		if u := catalog.EffectiveCardCoverURL(r.cover, r.poster, r.gameBackground); u != nil {
			poster = *u
		}
		title := item.FilmTitle
		year := ""
		if item.FilmYear != nil {
			year = fmt.Sprintf("%d", *item.FilmYear)
		}
		ext := ""
		if item.ExternalID != nil {
			ext = *item.ExternalID
		}
		kp := ""
		if item.FilmKinopoiskID != nil {
			kp = fmt.Sprintf("%d", *item.FilmKinopoiskID)
		}
		filmID := ""
		if item.FilmID != nil {
			filmID = fmt.Sprintf("%d", *item.FilmID)
		}
		if err := w.Write([]string{
			fmt.Sprintf("%d", item.ID),
			filmID,
			kp,
			item.Provider,
			ext,
			csvSafeString(title),
			year,
			csvSafeString(strings.Join(item.FilmGenres, "|")),
			fmt.Sprintf("%g", item.Rating),
			item.Company,
			item.MoodBefore,
			item.MoodAfter,
			csvSafeString(strings.Join(item.CustomTags, ";")),
			csvSafeString(item.WatchNote),
			poster,
			r.updatedAt.UTC().Format(time.RFC3339),
		}); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func normalizeWatchNoteForCSV(note string) string {
	note = strings.ReplaceAll(note, "\r\n", "\n")
	return strings.ReplaceAll(note, "\n", " ")
}

func safeExportFilenameSlug(profileSlug string) string {
	s := strings.ToLower(strings.TrimSpace(profileSlug))
	if utf8.RuneCountInString(s) > 80 {
		s = string([]rune(s)[:80])
	}
	if s == "" || !exportFilenameSlugRe.MatchString(s) {
		return "profile"
	}
	return s
}

func csvSafeString(value string) string {
	if value == "" {
		return value
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	default:
		return value
	}
}
