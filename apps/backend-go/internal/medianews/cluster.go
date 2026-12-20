package medianews

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	clusterWindow     = 48 * time.Hour
	jaccardThreshold  = 0.55
	minTitleTokenRune = 4
)

var (
	anchorRes = []*regexp.Regexp{
		regexp.MustCompile(`«([^»]+)»`),
		regexp.MustCompile(`"([^"]+)"`),
		regexp.MustCompile(`“([^”]+)”`),
		regexp.MustCompile(`'([^']+)'`),
	}
	titleStopwords = map[string]struct{}{
		"this": {}, "that": {}, "with": {}, "from": {}, "have": {}, "will": {},
		"были": {}, "этот": {}, "этого": {}, "также": {}, "после": {}, "перед": {},
		"фильм": {}, "фильма": {}, "когда": {}, "который": {},
	}
)

type newsItem struct {
	ID          int
	SourceID    int
	Title       string
	Link        string
	ImageURL    string
	PublishedAt time.Time
}

type canonicalMember struct {
	Title       string
	Link        string
	ImageURL    *string
	SourceID    int
	PublishedAt time.Time
}

// ExtractAnchors returns quoted title fragments from «…», "…", “…”, and '…'.
func ExtractAnchors(title string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0)
	for _, re := range anchorRes {
		for _, m := range re.FindAllStringSubmatch(title, -1) {
			if len(m) < 2 {
				continue
			}
			a := strings.ToLower(strings.TrimSpace(m[1]))
			if a == "" {
				continue
			}
			if _, ok := seen[a]; ok {
				continue
			}
			seen[a] = struct{}{}
			out = append(out, a)
		}
	}
	return out
}

// TitleTokens lowercases, strips punctuation, and keeps tokens of length >= 4.
func TitleTokens(title string) []string {
	norm := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, title)
	seen := map[string]struct{}{}
	out := make([]string, 0)
	for _, tok := range strings.Fields(norm) {
		if utf8.RuneCountInString(tok) < minTitleTokenRune {
			continue
		}
		if _, stop := titleStopwords[tok]; stop {
			continue
		}
		if _, ok := seen[tok]; ok {
			continue
		}
		seen[tok] = struct{}{}
		out = append(out, tok)
	}
	return out
}

// Jaccard returns |A ∩ B| / |A ∪ B| for token sets. Empty union yields 0.
func Jaccard(a, b []string) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	setA := make(map[string]struct{}, len(a))
	for _, t := range a {
		setA[t] = struct{}{}
	}
	setB := make(map[string]struct{}, len(b))
	for _, t := range b {
		setB[t] = struct{}{}
	}
	inter := 0
	for t := range setA {
		if _, ok := setB[t]; ok {
			inter++
		}
	}
	union := len(setA) + len(setB) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// ShouldCluster reports whether two titles belong in the same news cluster.
func ShouldCluster(a, b string) bool {
	if anchorsOverlap(ExtractAnchors(a), ExtractAnchors(b)) {
		return true
	}
	return Jaccard(TitleTokens(a), TitleTokens(b)) >= jaccardThreshold
}

func anchorsOverlap(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	set := make(map[string]struct{}, len(a))
	for _, x := range a {
		set[x] = struct{}{}
	}
	for _, y := range b {
		if _, ok := set[y]; ok {
			return true
		}
	}
	return false
}

func clusterNewItem(ctx context.Context, pool *pgxpool.Pool, item newsItem) error {
	clusterID, err := findMatchingCluster(ctx, pool, item)
	if err != nil {
		return err
	}
	if clusterID == 0 {
		clusterID, err = insertCluster(ctx, pool, item)
		if err != nil {
			return err
		}
	}
	if _, err := pool.Exec(ctx, `
INSERT INTO media_news_cluster_member (cluster_id, item_id)
VALUES ($1, $2)
ON CONFLICT (item_id) DO NOTHING`, clusterID, item.ID); err != nil {
		return err
	}
	return refreshClusterCanonical(ctx, pool, clusterID)
}

func findMatchingCluster(ctx context.Context, pool *pgxpool.Pool, item newsItem) (int, error) {
	from := item.PublishedAt.Add(-clusterWindow)
	to := item.PublishedAt.Add(clusterWindow)
	rows, err := pool.Query(ctx, `
SELECT id FROM media_news_cluster
WHERE sort_at >= $1 AND sort_at <= $2
ORDER BY id`, from, to)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	ids := make([]int, 0)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, clusterID := range ids {
		titles, err := clusterMemberTitles(ctx, pool, clusterID)
		if err != nil {
			return 0, err
		}
		for _, title := range titles {
			if ShouldCluster(item.Title, title) {
				return clusterID, nil
			}
		}
	}
	return 0, nil
}

func clusterMemberTitles(ctx context.Context, pool *pgxpool.Pool, clusterID int) ([]string, error) {
	rows, err := pool.Query(ctx, `
SELECT i.title
FROM media_news_cluster_member m
JOIN media_news_item i ON i.id = m.item_id
WHERE m.cluster_id = $1`, clusterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return nil, err
		}
		out = append(out, title)
	}
	return out, rows.Err()
}

func insertCluster(ctx context.Context, pool *pgxpool.Pool, item newsItem) (int, error) {
	var image any
	if strings.TrimSpace(item.ImageURL) != "" {
		image = item.ImageURL
	}
	var id int
	err := pool.QueryRow(ctx, `
INSERT INTO media_news_cluster (sort_at, canonical_title, canonical_link, primary_image_url, primary_source_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id`, item.PublishedAt, item.Title, item.Link, image, item.SourceID).Scan(&id)
	return id, err
}

func refreshClusterCanonical(ctx context.Context, pool *pgxpool.Pool, clusterID int) error {
	var chosen canonicalMember
	err := pool.QueryRow(ctx, `
SELECT i.title, i.link, i.image_url, i.source_id, i.published_at
FROM media_news_cluster_member m
JOIN media_news_item i ON i.id = m.item_id
WHERE m.cluster_id = $1
ORDER BY CASE WHEN i.image_url IS NOT NULL AND btrim(i.image_url) <> '' THEN 0 ELSE 1 END,
         i.published_at ASC,
         i.id ASC
LIMIT 1`, clusterID).Scan(&chosen.Title, &chosen.Link, &chosen.ImageURL, &chosen.SourceID, &chosen.PublishedAt)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `
UPDATE media_news_cluster
SET sort_at = $2,
    canonical_title = $3,
    canonical_link = $4,
    primary_image_url = $5,
    primary_source_id = $6
WHERE id = $1`, clusterID, chosen.PublishedAt, chosen.Title, chosen.Link, chosen.ImageURL, chosen.SourceID)
	return err
}
