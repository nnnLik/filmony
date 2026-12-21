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
	"github.com/filmony/filmony/backend-go/internal/filmjson"
	"github.com/filmony/filmony/backend-go/internal/telegram"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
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
	dbRows, err := db.New(pool).ListExportUserCardsByUser(ctx, pgconv.UUID(userID))
	if err != nil {
		return nil, nil, err
	}

	var raw []exportCardRow
	for _, row := range dbRows {
		var r exportCardRow
		r.id = int(row.ID)
		r.provider = row.Provider
		r.externalID = pgconv.TextPtr(row.ExternalID)
		r.filmID = pgconv.Int4Ptr(row.FilmID)
		r.kpID = pgconv.Int4Ptr(row.KinopoiskID)
		r.genres = filmjson.SliceFromJSON(row.Genres)
		r.dirKp = pgconv.Int4Ptr(row.PrimaryDirectorKinopoiskID)
		r.dirName = pgconv.TextPtr(row.PrimaryDirectorName)
		r.filmTitle = pgconv.TextPtr(row.Title)
		r.filmYear = pgconv.Int4Ptr(row.Year)
		r.poster = pgconv.TextPtr(row.PosterUrl)
		r.catItem = pgconv.Int4Ptr(row.CatalogItemID)
		r.displayTitle = pgconv.TextPtr(row.DisplayTitle)
		r.cover = pgconv.TextPtr(row.DisplayCoverUrl)
		r.rating = row.Rating
		r.company = row.Company
		r.moodB = row.MoodBefore
		r.moodA = row.MoodAfter
		r.watch = row.WatchNote
		r.isFavorite = row.IsFavorite
		r.catID = int(row.UserCardCategoryID)
		r.audio = pgconv.TextPtr(row.AudioUrl)
		if row.CompletedAt.Valid {
			r.completed = &row.CompletedAt.Time
		}
		if row.FavoriteMarkedAt.Valid {
			r.favoriteMarked = &row.FavoriteMarkedAt.Time
		}
		r.gameReleased = pgconv.TextPtr(row.Released)
		r.gameBackground = pgconv.TextPtr(row.BackgroundImage)
		r.updatedAt = row.UpdatedAt.Time
		r.watch = normalizeWatchNoteForCSV(r.watch)
		raw = append(raw, r)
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
