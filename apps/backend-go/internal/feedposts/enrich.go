package feedposts

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/catalog"
	"github.com/filmony/filmony/backend-go/internal/mentions"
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
	rows, err := pool.Query(ctx, `
SELECT id, feed_post_id, parent_comment_id, text, created_at,
       user_id, profile_slug, username, first_name, last_name, photo_url, display_name
FROM (
  SELECT c.id, c.feed_post_id, c.parent_comment_id, c.text, c.created_at,
         u.id AS user_id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
         ROW_NUMBER() OVER (PARTITION BY c.feed_post_id ORDER BY c.id DESC) AS rn
  FROM feed_post_comment c
  JOIN "user" u ON u.id = c.user_id
  WHERE c.feed_post_id = ANY($1) AND c.parent_comment_id IS NULL
) t
WHERE rn <= 3
ORDER BY feed_post_id, id DESC`, postIDs)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	var commentIDs []int
	type row struct {
		item CommentItem
	}
	var loaded []row
	for rows.Next() {
		var it CommentItem
		var authorID uuid.UUID
		if err := rows.Scan(
			&it.ID, &it.FeedPostID, &it.ParentCommentID, &it.Text, &it.CreatedAt,
			&authorID, &it.Author.ProfileSlug, &it.Author.Username, &it.Author.FirstName,
			&it.Author.LastName, &it.Author.PhotoURL, &it.Author.DisplayName,
		); err != nil {
			return out, err
		}
		it.Author.ID = authorID
		it.Reactions = profile.ReactionSummary{Counts: []any{}, MyReactionTypeIDs: []int{}}
		it.ReferencedMovieCards = []any{}
		it.ReferencedMentions = []any{}
		loaded = append(loaded, row{item: it})
		commentIDs = append(commentIDs, it.ID)
		out.commentTexts = append(out.commentTexts, it.Text)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}

	repliesCount := map[int]int{}
	if len(commentIDs) > 0 {
		rrows, err := pool.Query(ctx, `
SELECT parent_comment_id, COUNT(*)::int FROM feed_post_comment
WHERE parent_comment_id = ANY($1) GROUP BY parent_comment_id`, commentIDs)
		if err != nil {
			return out, err
		}
		for rrows.Next() {
			var pid, cnt int
			if err := rrows.Scan(&pid, &cnt); err != nil {
				rrows.Close()
				return out, err
			}
			repliesCount[pid] = cnt
		}
		rrows.Close()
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
	rows, err := pool.Query(ctx, `
SELECT feed_post_id, COUNT(*)::int FROM feed_post_comment WHERE feed_post_id = ANY($1) GROUP BY feed_post_id`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var pid, n int
		if err := rows.Scan(&pid, &n); err != nil {
			return nil, err
		}
		out[pid] = n
	}
	return out, rows.Err()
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
	rows, err := pool.Query(ctx, `
SELECT uc.id,
       COALESCE(NULLIF(f.title, ''), NULLIF(uc.display_title, ''), 'Untitled'),
       f.year
FROM user_card uc
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
WHERE uc.id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		var title string
		var year *int
		if err := rows.Scan(&id, &title, &year); err != nil {
			return nil, err
		}
		out[id] = map[string]any{
			"movie_card_id": id,
			"film_title":    title,
			"film_year":     year,
		}
	}
	return out, rows.Err()
}

func batchLoadReferencedCards(ctx context.Context, pool *pgxpool.Pool, ids []int) (map[int]map[string]any, error) {
	out := map[int]map[string]any{}
	ids = uniqueInts(ids)
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := pool.Query(ctx, `
SELECT uc.id,
       COALESCE(NULLIF(f.title, ''), NULLIF(uc.display_title, ''), 'Untitled'),
       f.year, f.poster_url,
       uc.display_title, uc.display_cover_url, uc.rating, uc.is_planned,
       g.released, g.background_image
FROM user_card uc
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
LEFT JOIN game g ON g.id = ci.game_id
WHERE uc.id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		var filmTitle string
		var filmYear *int
		var poster *string
		var displayTitle, displayCover *string
		var rating float64
		var isPlanned bool
		var gameReleased, gameBackground *string
		if err := rows.Scan(&id, &filmTitle, &filmYear, &poster, &displayTitle, &displayCover, &rating, &isPlanned, &gameReleased, &gameBackground); err != nil {
			return nil, err
		}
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
			"rating":            rating,
			"is_planned":        isPlanned,
		}
	}
	return out, rows.Err()
}

func batchLoadMentions(ctx context.Context, pool *pgxpool.Pool, slugs []string) (map[string]map[string]any, error) {
	out := map[string]map[string]any{}
	if len(slugs) == 0 {
		return out, nil
	}
	rows, err := pool.Query(ctx, `
SELECT id, profile_slug, username, first_name, last_name, display_name
FROM "user"
WHERE lower(profile_slug) = ANY($1)`, slugs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var slug string
		var username, first, last, display *string
		if err := rows.Scan(&id, &slug, &username, &first, &last, &display); err != nil {
			return nil, err
		}
		lower := strings.ToLower(slug)
		out[lower] = map[string]any{
			"user_id":       id.String(),
			"profile_slug":  slug,
			"display_label": mentionDisplayLabel(username, display, first, last, lower),
			"username":      username,
			"display_name":  display,
			"first_name":    first,
			"last_name":     last,
		}
	}
	return out, rows.Err()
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
	rows, err := pool.Query(ctx, `
SELECT cc.id, COALESCE(cc.text, ''), cc.image_url, cc.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM card_comment cc
JOIN "user" u ON u.id = cc.user_id
WHERE cc.id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type raw struct {
		id      int
		text    string
		image   *string
		created time.Time
		author  profile.CommentAuthor
	}
	var raws []raw
	var texts []string
	for rows.Next() {
		var r raw
		if err := rows.Scan(
			&r.id, &r.text, &r.image, &r.created,
			&r.author.ID, &r.author.ProfileSlug, &r.author.Username, &r.author.FirstName,
			&r.author.LastName, &r.author.PhotoURL, &r.author.DisplayName,
		); err != nil {
			return nil, err
		}
		raws = append(raws, r)
		texts = append(texts, r.text)
	}
	if err := rows.Err(); err != nil {
		return nil, err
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
