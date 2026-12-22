package feedposts

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/mentions"
	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
	"github.com/filmony/filmony/backend-go/internal/profile"
	"github.com/filmony/filmony/backend-go/internal/reactions"
)

var cardTokenRE = regexp.MustCompile(`⟦c(\d+)⟧`)

type postRef struct {
	refCardID    *int
	srcCommentID *int
}

// EnrichProfileItems batch-hydrates feed post list/single items.
func EnrichProfileItems(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, items []profile.FeedPostItem) error {
	if len(items) == 0 {
		return nil
	}
	postIDs := make([]int, len(items))
	bodies := make([]string, len(items))
	refs := make([]postRef, len(items))
	for i := range items {
		postIDs[i] = items[i].ID
		bodies[i] = items[i].Body
		refs[i] = postRef{
			refCardID:    items[i].ReferencedMovieCardID,
			srcCommentID: items[i].SourceCommentID,
		}
	}
	data, err := loadEnrichment(ctx, pool, viewerID, postIDs, bodies, refs)
	if err != nil {
		return err
	}
	for i := range items {
		applyProfile(&items[i], data.byPost[items[i].ID])
	}
	return nil
}

// EnrichFeedPageItems hydrates feed_post entries inside a mixed feed page.
func EnrichFeedPageItems(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, page []map[string]any) error {
	if len(page) == 0 {
		return nil
	}
	var postIDs []int
	var bodies []string
	var refs []postRef
	idxByPost := map[int]int{}
	for i, it := range page {
		kind, _ := it["kind"].(string)
		if kind != "feed_post" {
			continue
		}
		id := intFromAny(it["id"])
		if id == 0 {
			continue
		}
		body, _ := it["body"].(string)
		var ref postRef
		if v := intPtrFromAny(it["referenced_movie_card_id"]); v != nil {
			ref.refCardID = v
		}
		if v := intPtrFromAny(it["source_comment_id"]); v != nil {
			ref.srcCommentID = v
		}
		postIDs = append(postIDs, id)
		bodies = append(bodies, body)
		refs = append(refs, ref)
		idxByPost[id] = i
	}
	if len(postIDs) == 0 {
		return nil
	}
	data, err := loadEnrichment(ctx, pool, viewerID, postIDs, bodies, refs)
	if err != nil {
		return err
	}
	for _, pid := range postIDs {
		idx := idxByPost[pid]
		applyFeedPage(page[idx], data.byPost[pid])
	}
	return nil
}

type loadedEnrichment struct {
	byPost map[int]postEnrichment
}

type postEnrichment struct {
	commentsCount   int
	reactions       profile.ReactionSummary
	reactionsRaw    reactions.Summary
	commentsPreview []any
	bodyCards       []any
	bodyMentions    []any
	referencedCard  any
	sourceComment   any
}

func loadEnrichment(
	ctx context.Context,
	pool *pgxpool.Pool,
	viewerID uuid.UUID,
	postIDs []int,
	bodies []string,
	refs []postRef,
) (loadedEnrichment, error) {
	out := loadedEnrichment{byPost: make(map[int]postEnrichment, len(postIDs))}
	if len(postIDs) == 0 {
		return out, nil
	}

	counts, err := feedPostCommentCounts(ctx, pool, postIDs)
	if err != nil {
		return out, err
	}
	postRx, err := reactions.Load(ctx, pool, viewerID, "feed_post", postIDs)
	if err != nil {
		return out, err
	}
	previews, err := loadCommentsPreview(ctx, pool, viewerID, postIDs)
	if err != nil {
		return out, err
	}

	var inlineCardIDs []int
	var mentionSlugs []string
	var refCardIDs []int
	var srcCommentIDs []int
	for i, body := range bodies {
		inlineCardIDs = append(inlineCardIDs, cardIDsFromBody(body)...)
		mentionSlugs = append(mentionSlugs, mentions.SlugsFromBody(body)...)
		if i < len(refs) && refs[i].refCardID != nil {
			refCardIDs = append(refCardIDs, *refs[i].refCardID)
		}
		if i < len(refs) && refs[i].srcCommentID != nil {
			srcCommentIDs = append(srcCommentIDs, *refs[i].srcCommentID)
		}
	}
	for _, text := range previews.commentTexts {
		inlineCardIDs = append(inlineCardIDs, cardIDsFromBody(text)...)
		mentionSlugs = append(mentionSlugs, mentions.SlugsFromBody(text)...)
	}

	inlineCards, err := batchLoadInlineMovieCards(ctx, pool, uniqueInts(inlineCardIDs))
	if err != nil {
		return out, err
	}
	refCards, err := batchLoadReferencedCards(ctx, pool, uniqueInts(refCardIDs))
	if err != nil {
		return out, err
	}
	mentionsBySlug, err := batchLoadMentions(ctx, pool, uniqueStrings(mentionSlugs))
	if err != nil {
		return out, err
	}
	sourceByID, err := batchLoadSourceComments(ctx, pool, uniqueInts(srcCommentIDs), inlineCards, mentionsBySlug)
	if err != nil {
		return out, err
	}

	for i, pid := range postIDs {
		body := bodies[i]
		pe := postEnrichment{
			commentsCount:   counts[pid],
			commentsPreview: emptyIfNil(previews.byPost[pid]),
			bodyCards:       emptyIfNil(inlineSnippetsForBody(body, inlineCards)),
			bodyMentions:    emptyIfNil(mentionSnippetsForBody(body, mentionsBySlug)),
		}
		if s, ok := postRx[pid]; ok {
			pe.reactionsRaw = s
			pe.reactions = reactionSummaryFromLoad(s)
		} else {
			pe.reactions = profile.ReactionSummary{Counts: []any{}, MyReactionTypeIDs: []int{}}
			pe.reactionsRaw = reactions.Summary{Counts: []reactions.Count{}, MyReactionTypeIDs: []int{}}
		}
		if i < len(refs) && refs[i].refCardID != nil {
			if sn, ok := refCards[*refs[i].refCardID]; ok {
				pe.referencedCard = sn
			}
		}
		if i < len(refs) && refs[i].srcCommentID != nil {
			if src, ok := sourceByID[*refs[i].srcCommentID]; ok {
				pe.sourceComment = src
			}
		}
		out.byPost[pid] = pe
	}
	return out, nil
}

func applyProfile(item *profile.FeedPostItem, pe postEnrichment) {
	item.CommentsCount = pe.commentsCount
	item.Reactions = pe.reactions
	item.CommentsPreview = pe.commentsPreview
	item.BodyReferencedMovieCards = pe.bodyCards
	item.BodyReferencedMentions = pe.bodyMentions
	item.ReferencedCard = pe.referencedCard
	item.SourceComment = pe.sourceComment
}

func applyFeedPage(item map[string]any, pe postEnrichment) {
	item["comments_count"] = pe.commentsCount
	item["reactions"] = pe.reactionsRaw
	item["comments_preview"] = pe.commentsPreview
	item["body_referenced_movie_cards"] = pe.bodyCards
	item["body_referenced_mentions"] = pe.bodyMentions
	item["referenced_card"] = pe.referencedCard
	item["source_comment"] = pe.sourceComment
}

type commentsPreviewBundle struct {
	byPost       map[int][]any
	commentTexts []string
}

func loadCommentsPreview(ctx context.Context, pool *pgxpool.Pool, viewerID uuid.UUID, postIDs []int) (commentsPreviewBundle, error) {
	out := commentsPreviewBundle{
		byPost: make(map[int][]any, len(postIDs)),
	}
	if len(postIDs) == 0 {
		return out, nil
	}
	postIDs32, err := pgconv.Int32s(postIDs)
	if err != nil {
		return out, err
	}
	rows, err := db.New(pool).ListFeedPostCommentsPreview(ctx, postIDs32)
	if err != nil {
		return out, err
	}
	var commentIDs []int
	type row struct {
		item CommentItem
	}
	var loaded []row
	for _, r := range rows {
		var it CommentItem
		it.ID = int(r.ID)
		it.FeedPostID = int(r.FeedPostID)
		it.ParentCommentID = pgconv.Int4Ptr(r.ParentCommentID)
		it.Text = r.Text
		if r.CreatedAt.Valid {
			it.CreatedAt = r.CreatedAt.Time
		}
		it.Author.ID = pgconv.FromUUID(r.UserID)
		it.Author.ProfileSlug = r.ProfileSlug
		it.Author.Username = pgconv.TextPtr(r.Username)
		it.Author.FirstName = pgconv.TextPtr(r.FirstName)
		it.Author.LastName = pgconv.TextPtr(r.LastName)
		it.Author.PhotoURL = pgconv.TextPtr(r.PhotoUrl)
		it.Author.DisplayName = pgconv.TextPtr(r.DisplayName)
		it.Reactions = profile.ReactionSummary{Counts: []any{}, MyReactionTypeIDs: []int{}}
		it.ReferencedMovieCards = []any{}
		it.ReferencedMentions = []any{}
		loaded = append(loaded, row{item: it})
		commentIDs = append(commentIDs, it.ID)
		out.commentTexts = append(out.commentTexts, it.Text)
	}
	repliesCount := map[int]int{}
	if len(commentIDs) > 0 {
		commentIDs32, err := pgconv.Int32s(commentIDs)
		if err != nil {
			return out, err
		}
		rrows, err := db.New(pool).CountFeedPostCommentRepliesByParentIDs(ctx, commentIDs32)
		if err != nil {
			return out, err
		}
		for _, rr := range rrows {
			if !rr.ParentCommentID.Valid {
				continue
			}
			repliesCount[int(rr.ParentCommentID.Int32)] = int(rr.Count)
		}
	}

	commentRx, err := reactions.Load(ctx, pool, viewerID, "feed_post_comment", commentIDs)
	if err != nil {
		return out, err
	}

	inlineCards, err := batchLoadInlineMovieCards(ctx, pool, cardIDsFromTexts(out.commentTexts))
	if err != nil {
		return out, err
	}
	mentionsBySlug, err := batchLoadMentions(ctx, pool, mentionsFromTexts(out.commentTexts))
	if err != nil {
		return out, err
	}

	for _, r := range loaded {
		it := r.item
		it.RepliesCount = repliesCount[it.ID]
		it.TotalDescendantsCount = repliesCount[it.ID]
		if s, ok := commentRx[it.ID]; ok {
			it.Reactions = reactionSummaryFromLoad(s)
		}
		it.ReferencedMovieCards = emptyIfNil(inlineSnippetsForBody(it.Text, inlineCards))
		it.ReferencedMentions = emptyIfNil(mentionSnippetsForBody(it.Text, mentionsBySlug))
		out.byPost[it.FeedPostID] = append(out.byPost[it.FeedPostID], it)
	}
	return out, nil
}

func feedPostCommentCounts(ctx context.Context, pool *pgxpool.Pool, ids []int) (map[int]int, error) {
	out := map[int]int{}
	if len(ids) == 0 {
		return out, nil
	}
	ids32, err := pgconv.Int32s(ids)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(pool).CountFeedPostCommentsByPostIDs(ctx, ids32)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[int(r.FeedPostID)] = int(r.Column2)
	}
	return out, nil
}

func cardIDsFromBody(body string) []int {
	matches := cardTokenRE.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		return nil
	}
	var out []int
	seen := map[int]struct{}{}
	for _, m := range matches {
		id, err := strconv.Atoi(m[1])
		if err != nil || id < 1 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func cardIDsFromTexts(texts []string) []int {
	var out []int
	for _, t := range texts {
		out = append(out, cardIDsFromBody(t)...)
	}
	return uniqueInts(out)
}

func mentionsFromTexts(texts []string) []string {
	var out []string
	for _, t := range texts {
		out = append(out, mentions.SlugsFromBody(t)...)
	}
	return uniqueStrings(out)
}

func batchLoadInlineMovieCards(ctx context.Context, pool *pgxpool.Pool, ids []int) (map[int]map[string]any, error) {
	out := map[int]map[string]any{}
	ids = uniqueInts(ids)
	if len(ids) == 0 {
		return out, nil
	}
	ids32, err := pgconv.Int32s(ids)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(pool).ListInlineMovieCardSnippetsByIDs(ctx, ids32)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		id := int(r.ID)
		out[id] = map[string]any{
			"movie_card_id": id,
			"film_title":    fmt.Sprint(r.FilmTitle),
			"film_year":     pgconv.Int4Ptr(r.Year),
		}
	}
	return out, nil
}

func batchLoadReferencedCards(ctx context.Context, pool *pgxpool.Pool, ids []int) (map[int]map[string]any, error) {
	out := map[int]map[string]any{}
	ids = uniqueInts(ids)
	if len(ids) == 0 {
		return out, nil
	}
	ids32, err := intsToInt32(ids)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(pool).ListReferencedMovieCardSnippetsByIDs(ctx, ids32)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		id := int(r.ID)
		filmTitle := fmt.Sprint(r.FilmTitle)
		filmYear := pgconv.Int4Ptr(r.Year)
		poster := pgconv.TextPtr(r.PosterUrl)
		displayTitle := pgconv.TextPtr(r.DisplayTitle)
		displayCover := pgconv.TextPtr(r.DisplayCoverUrl)
		gameReleased := pgconv.TextPtr(r.Released)
		gameBackground := pgconv.TextPtr(r.BackgroundImage)
		display := filmTitle
		if displayTitle != nil && strings.TrimSpace(*displayTitle) != "" {
			display = strings.TrimSpace(*displayTitle)
		}
		var releaseYear *int
		var releaseDate *string
		if filmYear != nil {
			releaseYear = filmYear
		} else if gameReleased != nil && len(*gameReleased) >= 4 {
			if y, err := strconv.Atoi((*gameReleased)[:4]); err == nil && y > 0 {
				releaseYear = &y
			}
			d := *gameReleased
			releaseDate = &d
		}
		out[id] = map[string]any{
			"movie_card_id":     id,
			"film_title":        filmTitle,
			"film_year":         filmYear,
			"release_year":      releaseYear,
			"release_date":      releaseDate,
			"film_poster_url":   poster,
			"display_title":     display,
			"display_cover_url": catalog.EffectiveCardCoverURL(displayCover, poster, gameBackground),
			"rating":            r.Rating,
			"is_planned":        r.IsPlanned,
		}
	}
	return out, nil
}

func batchLoadMentions(ctx context.Context, pool *pgxpool.Pool, slugs []string) (map[string]map[string]any, error) {
	out := map[string]map[string]any{}
	if len(slugs) == 0 {
		return out, nil
	}
	rows, err := db.New(pool).ListUsersForFeedMentionsByProfileSlugsLower(ctx, slugs)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		slug := r.ProfileSlug
		lower := strings.ToLower(slug)
		username := pgconv.TextPtr(r.Username)
		first := pgconv.TextPtr(r.FirstName)
		last := pgconv.TextPtr(r.LastName)
		display := pgconv.TextPtr(r.DisplayName)
		out[lower] = map[string]any{
			"user_id":       pgconv.FromUUID(r.ID).String(),
			"profile_slug":  slug,
			"display_label": mentionDisplayLabel(username, display, first, last, lower),
			"username":      username,
			"display_name":  display,
			"first_name":    first,
			"last_name":     last,
		}
	}
	return out, nil
}

func mentionDisplayLabel(username, displayName, first, last *string, slugLower string) string {
	if displayName != nil {
		if dn := strings.TrimSpace(*displayName); dn != "" {
			return dn
		}
	}
	fl := strings.TrimSpace(strings.TrimSpace(ptrStr(first)) + " " + strings.TrimSpace(ptrStr(last)))
	if fl != "" {
		return strings.TrimSpace(fl)
	}
	if username != nil {
		u := strings.TrimSpace(*username)
		if u != "" {
			if strings.HasPrefix(u, "@") {
				return u[1:]
			}
			return u
		}
	}
	return slugLower
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func inlineSnippetsForBody(body string, byID map[int]map[string]any) []any {
	ids := cardIDsFromBody(body)
	if len(ids) == 0 {
		return nil
	}
	var out []any
	for _, id := range ids {
		if sn, ok := byID[id]; ok {
			out = append(out, sn)
		}
	}
	return out
}

func mentionSnippetsForBody(body string, bySlug map[string]map[string]any) []any {
	slugs := mentions.SlugsFromBody(body)
	if len(slugs) == 0 {
		return nil
	}
	var out []any
	for _, slug := range slugs {
		if sn, ok := bySlug[slug]; ok {
			out = append(out, sn)
		}
	}
	return out
}

func batchLoadSourceComments(
	ctx context.Context,
	pool *pgxpool.Pool,
	ids []int,
	inlineCards map[int]map[string]any,
	mentionsBySlug map[string]map[string]any,
) (map[int]map[string]any, error) {
	out := map[int]map[string]any{}
	ids = uniqueInts(ids)
	if len(ids) == 0 {
		return out, nil
	}
	ids32, err := intsToInt32(ids)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(pool).ListSourceCardCommentsByIDs(ctx, ids32)
	if err != nil {
		return nil, err
	}

	type raw struct {
		id      int
		text    string
		image   *string
		created time.Time
		author  profile.CommentAuthor
	}
	var raws []raw
	var texts []string
	for _, rrow := range rows {
		var r raw
		r.id = int(rrow.ID)
		r.text = rrow.Text
		r.image = pgconv.TextPtr(rrow.ImageUrl)
		if rrow.CreatedAt.Valid {
			r.created = rrow.CreatedAt.Time
		}
		r.author = profile.CommentAuthor{
			ID:          pgconv.FromUUID(rrow.ID_2),
			ProfileSlug: rrow.ProfileSlug,
			Username:    pgconv.TextPtr(rrow.Username),
			FirstName:   pgconv.TextPtr(rrow.FirstName),
			LastName:    pgconv.TextPtr(rrow.LastName),
			PhotoURL:    pgconv.TextPtr(rrow.PhotoUrl),
			DisplayName: pgconv.TextPtr(rrow.DisplayName),
		}
		raws = append(raws, r)
		texts = append(texts, r.text)
	}

	extraCards, err := batchLoadInlineMovieCards(ctx, pool, cardIDsFromTexts(texts))
	if err != nil {
		return nil, err
	}
	for k, v := range extraCards {
		inlineCards[k] = v
	}
	extraMentions, err := batchLoadMentions(ctx, pool, mentionsFromTexts(texts))
	if err != nil {
		return nil, err
	}
	for k, v := range extraMentions {
		mentionsBySlug[k] = v
	}

	for _, r := range raws {
		m := map[string]any{
			"id":                     r.id,
			"text":                   r.text,
			"author":                 r.author,
			"referenced_movie_cards": emptyIfNil(inlineSnippetsForBody(r.text, inlineCards)),
			"referenced_mentions":    emptyIfNil(mentionSnippetsForBody(r.text, mentionsBySlug)),
		}
		if r.image != nil && strings.TrimSpace(*r.image) != "" {
			m["image_url"] = r.image
		}
		out[r.id] = m
	}
	return out, nil
}

func reactionSummaryFromLoad(s reactions.Summary) profile.ReactionSummary {
	counts := make([]any, len(s.Counts))
	for i := range s.Counts {
		counts[i] = s.Counts[i]
	}
	return profile.ReactionSummary{Counts: counts, MyReactionTypeIDs: s.MyReactionTypeIDs}
}

func emptyIfNil(v []any) []any {
	if v == nil {
		return []any{}
	}
	return v
}

func uniqueInts(in []int) []int {
	seen := map[int]struct{}{}
	var out []int
	for _, id := range in {
		if id < 1 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func uniqueStrings(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func intFromAny(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int32:
		return int(n)
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

func intPtrFromAny(v any) *int {
	n := intFromAny(v)
	if n == 0 {
		return nil
	}
	return &n
}

func intsToInt32(ids []int) ([]int32, error) {
	return safeint.Int32s(ids)
}
