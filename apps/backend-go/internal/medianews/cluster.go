package medianews

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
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
	if err := db.New(pool).InsertMediaNewsClusterMember(ctx, db.InsertMediaNewsClusterMemberParams{
		ClusterID: int32(clusterID),
		ItemID:    int32(item.ID),
	}); err != nil {
		return err
	}
	return refreshClusterCanonical(ctx, pool, clusterID)
}

func findMatchingCluster(ctx context.Context, pool *pgxpool.Pool, item newsItem) (int, error) {
	from := item.PublishedAt.Add(-clusterWindow)
	to := item.PublishedAt.Add(clusterWindow)
	idRows, err := db.New(pool).ListMediaNewsClusterIDsInSortAtWindow(ctx, db.ListMediaNewsClusterIDsInSortAtWindowParams{
		SortAt:   pgtype.Timestamptz{Time: from, Valid: true},
		SortAt_2: pgtype.Timestamptz{Time: to, Valid: true},
	})
	if err != nil {
		return 0, err
	}
	ids := make([]int, len(idRows))
	for i, id := range idRows {
		ids[i] = int(id)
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
	return db.New(pool).ListMediaNewsClusterMemberTitles(ctx, int32(clusterID))
}

func insertCluster(ctx context.Context, pool *pgxpool.Pool, item newsItem) (int, error) {
	id32, err := db.New(pool).InsertMediaNewsCluster(ctx, db.InsertMediaNewsClusterParams{
		SortAt:          pgtype.Timestamptz{Time: item.PublishedAt, Valid: true},
		CanonicalTitle:  item.Title,
		CanonicalLink:   item.Link,
		PrimaryImageUrl: optionalText(item.ImageURL),
		PrimarySourceID: int32(item.SourceID),
	})
	return int(id32), err
}

func refreshClusterCanonical(ctx context.Context, pool *pgxpool.Pool, clusterID int) error {
	row, err := db.New(pool).GetMediaNewsCanonicalClusterMember(ctx, int32(clusterID))
	if err != nil {
		return err
	}
	var image pgtype.Text
	if row.ImageUrl.Valid {
		image = row.ImageUrl
	}
	return db.New(pool).UpdateMediaNewsClusterCanonical(ctx, db.UpdateMediaNewsClusterCanonicalParams{
		ID:              int32(clusterID),
		SortAt:          pgtype.Timestamptz{Time: row.PublishedAt.Time, Valid: row.PublishedAt.Valid},
		CanonicalTitle:  row.Title,
		CanonicalLink:   row.Link,
		PrimaryImageUrl: image,
		PrimarySourceID: row.SourceID,
	})
}
