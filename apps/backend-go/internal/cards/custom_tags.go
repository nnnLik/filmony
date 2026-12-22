package cards

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
)

const (
	maxCustomTags    = 5
	maxCustomTagRune = 40
)

var ErrInvalidCustomTag = errors.New("invalid custom tag")

// NormalizeCustomTags trims, deduplicates (case-insensitive), and caps tag count and length.
func NormalizeCustomTags(tags []string) ([]string, error) {
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		if tag == "" {
			continue
		}
		if len([]rune(tag)) > maxCustomTagRune {
			return nil, fmt.Errorf("%w: longer than %d characters", ErrInvalidCustomTag, maxCustomTagRune)
		}
		key := strings.ToLower(tag)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, tag)
		if len(out) > maxCustomTags {
			return nil, fmt.Errorf("%w: more than %d tags", ErrInvalidCustomTag, maxCustomTags)
		}
	}
	return out, nil
}

// ReplaceCustomTags replaces all tags for a card (normalized list).
func ReplaceCustomTags(ctx context.Context, queries *db.Queries, cardID int, tags []string) error {
	normalized, err := NormalizeCustomTags(tags)
	if err != nil {
		return err
	}
	cardID32, err := safeint.Int32FromInt(cardID)
	if err != nil {
		return err
	}
	if err := queries.DeleteCardTagsByCardID(ctx, cardID32); err != nil {
		return err
	}
	for _, tag := range normalized {
		if err := queries.InsertCardTag(ctx, db.InsertCardTagParams{
			CardID: cardID32,
			Tag:    tag,
		}); err != nil {
			return err
		}
	}
	return nil
}
