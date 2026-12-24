package catalog

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/filmony/filmony/backend-go/internal/platform/db"
	"github.com/filmony/filmony/backend-go/internal/platform/kinopoisk"
	"github.com/filmony/filmony/backend-go/internal/platform/pgconv"
	"github.com/filmony/filmony/backend-go/internal/platform/rawg"
	"github.com/filmony/filmony/backend-go/internal/platform/safeint"
	"github.com/filmony/filmony/backend-go/internal/search"
)

const (
	kinopoiskFilmPageSize  = 20
	catalogProviderTimeout = 5 * time.Second
	kinopoiskMinQueryLen   = 3
	rawgMinQueryLen        = 4
	providerKinopoisk      = "kinopoisk"
	providerRAWG           = "rawg"
)

func filmSubtitle(year *int, filmKind *string) *string {
	var parts []string
	if year != nil {
		parts = append(parts, strconv.Itoa(*year))
	}
	if filmKind != nil && strings.TrimSpace(*filmKind) != "" {
		parts = append(parts, strings.TrimSpace(*filmKind))
	}
	if len(parts) == 0 {
		return nil
	}
	s := strings.Join(parts, " · ")
	return &s
}

func ilikePattern(keyword string) string {
	escaped := search.EscapeILIKEPattern(NormalizeSearchQuery(keyword))
	return "%" + escaped + "%"
}

type kinopoiskFilmRow struct {
	ID            int
	KinopoiskID   int
	Title         string
	Year          *int
	PosterURL     *string
	ShortDesc     *string
	CatalogItemID *int
}

// SearchKinopoiskLocalFirst mirrors SearchKinopoiskFilmsLocalFirstService.
func SearchKinopoiskLocalFirst(
	ctx context.Context,
	pool *pgxpool.Pool,
	client *kinopoisk.Client,
	keyword string,
	page, limit int,
) (SearchResponse, error) {
	norm := NormalizeSearchQuery(keyword)
	if norm == "" {
		return SearchResponse{}, nil
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 15
	}
	if limit > 40 {
		limit = 40
	}

	var hits []SearchHit
	seenKP := map[int]struct{}{}

	if page == 1 {
		locals, err := loadLocalFilms(ctx, pool, norm)
		if err != nil {
			return SearchResponse{}, err
		}
		for i, f := range locals {
			if i >= kinopoiskFilmPageSize {
				break
			}
			hit, err := hitFromLocalFilm(ctx, pool, f)
			if err != nil {
				return SearchResponse{}, err
			}
			hits = append(hits, hit)
			seenKP[f.KinopoiskID] = struct{}{}
		}
		if len(hits) >= kinopoiskFilmPageSize {
			sliced, hasMore := sliceSearchHits(hits, limit)
			return SearchResponse{Items: sliced, HasMore: hasMore}, nil
		}
	}

	remote, err := client.SearchFilmsByKeyword(norm, page)
	if err != nil {
		var te *kinopoisk.TransportError
		if errors.As(err, &te) {
			if len(hits) > 0 {
				sliced, hasMore := sliceSearchHits(hits, limit)
				return SearchResponse{Items: sliced, HasMore: hasMore}, nil
			}
			return SearchResponse{}, err
		}
		return SearchResponse{}, err
	}

	if page > 1 {
		hits = nil
		seenKP = map[int]struct{}{}
	}

	var remoteItems []kinopoisk.FilmSearchItem
	for _, item := range remote.Films {
		if _, ok := seenKP[item.KinopoiskID]; ok {
			continue
		}
		remoteItems = append(remoteItems, item)
		seenKP[item.KinopoiskID] = struct{}{}
		if page == 1 && len(hits)+len(remoteItems) >= kinopoiskFilmPageSize {
			break
		}
	}

	for _, item := range remoteItems {
		film, catalogID, err := upsertFilmFromSearchItem(ctx, pool, item)
		if err != nil {
			return SearchResponse{}, err
		}
		hits = append(hits, hitFromProviderFilm(film, item, catalogID))
	}

	hasMore := page < remote.PagesCount
	sliced, more := sliceSearchHits(hits, limit)
	if more {
		hasMore = true
	}
	return SearchResponse{Items: sliced, HasMore: hasMore}, nil
}

func sliceSearchHits(hits []SearchHit, limit int) ([]SearchHit, bool) {
	if len(hits) > limit {
		return hits[:limit], true
	}
	return hits, false
}

func loadLocalFilms(ctx context.Context, pool *pgxpool.Pool, norm string) ([]kinopoiskFilmRow, error) {
	pattern := ilikePattern(norm)
	limit32, err := safeint.Int32FromInt(kinopoiskFilmPageSize * 3)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(pool).ListLocalFilmsByTitlePattern(ctx, db.ListLocalFilmsByTitlePatternParams{
		LikeEscape: []byte(pattern),
		Limit:      limit32,
	})
	if err != nil {
		return nil, err
	}
	out := make([]kinopoiskFilmRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, kinopoiskFilmRow{
			ID:            int(r.ID),
			KinopoiskID:   int(r.KinopoiskID),
			Title:         r.Title,
			Year:          pgconv.Int4Ptr(r.Year),
			PosterURL:     pgconv.TextPtr(r.PosterUrl),
			ShortDesc:     pgconv.TextPtr(r.ShortDescription),
			CatalogItemID: pgconv.Int4Ptr(r.CatalogItemID),
		})
	}
	return out, nil
}

func hitFromLocalFilm(ctx context.Context, pool *pgxpool.Pool, f kinopoiskFilmRow) (SearchHit, error) {
	catalogID := f.CatalogItemID
	if catalogID == nil {
		id, err := ensureKinopoiskCatalogItem(ctx, pool, f.KinopoiskID, f.ID)
		if err != nil {
			return SearchHit{}, err
		}
		catalogID = &id
	}
	filmID := f.ID
	return SearchHit{
		Provider:      providerKinopoisk,
		ExternalID:    strconv.Itoa(f.KinopoiskID),
		Kind:          "film",
		Title:         f.Title,
		Subtitle:      filmSubtitle(f.Year, nil),
		CoverURL:      f.PosterURL,
		CatalogItemID: catalogID,
		FilmID:        &filmID,
		Source:        "local",
	}, nil
}

type upsertedFilm struct {
	ID          int
	KinopoiskID int
	Title       string
	PosterURL   *string
}

func hitFromProviderFilm(film upsertedFilm, item kinopoisk.FilmSearchItem, catalogID int) SearchHit {
	title := item.DisplayTitle()
	if title == "" {
		title = film.Title
	}
	var poster *string
	if item.PosterURL != nil && strings.TrimSpace(*item.PosterURL) != "" {
		p := strings.TrimSpace(*item.PosterURL)
		poster = &p
	} else {
		poster = film.PosterURL
	}
	sub := filmSubtitle(item.YearInt(), item.FilmKind)
	filmID := film.ID
	return SearchHit{
		Provider:      providerKinopoisk,
		ExternalID:    strconv.Itoa(film.KinopoiskID),
		Kind:          "film",
		Title:         title,
		Subtitle:      sub,
		CoverURL:      poster,
		CatalogItemID: &catalogID,
		FilmID:        &filmID,
		Source:        "remote",
	}
}

func upsertFilmFromSearchItem(ctx context.Context, pool *pgxpool.Pool, item kinopoisk.FilmSearchItem) (upsertedFilm, int, error) {
	title := item.DisplayTitle()
	if title == "" {
		title = fmt.Sprintf("kinopoisk:%d", item.KinopoiskID)
	}
	var poster *string
	if item.PosterURL != nil && strings.TrimSpace(*item.PosterURL) != "" {
		p := strings.TrimSpace(*item.PosterURL)
		poster = &p
	}
	var summary *string
	if item.Description != nil && strings.TrimSpace(*item.Description) != "" {
		s := strings.TrimSpace(*item.Description)
		summary = &s
	}

	queries := db.New(pool)
	var year pgtype.Int4
	if y := item.YearInt(); y != nil {
		y32, convErr := safeint.Int32FromInt(*y)
		if convErr != nil {
			return upsertedFilm{}, 0, convErr
		}
		year = pgtype.Int4{Int32: y32, Valid: true}
	}
	kpID32, err := safeint.Int32FromInt(item.KinopoiskID)
	if err != nil {
		return upsertedFilm{}, 0, err
	}
	row, err := queries.UpsertFilmFromKinopoiskSearch(ctx, db.UpsertFilmFromKinopoiskSearchParams{
		KinopoiskID:      kpID32,
		Title:            title,
		Year:             year,
		PosterUrl:        optionalText(poster),
		ShortDescription: optionalText(summary),
	})
	if err != nil {
		return upsertedFilm{}, 0, err
	}
	filmID := int(row.ID)
	kinopoiskID := int(row.KinopoiskID)
	titleOut := row.Title
	posterOut := pgconv.TextPtr(row.PosterUrl)
	catalogID, err := ensureKinopoiskCatalogItem(ctx, pool, item.KinopoiskID, filmID)
	if err != nil {
		return upsertedFilm{}, 0, err
	}
	return upsertedFilm{ID: filmID, KinopoiskID: kinopoiskID, Title: titleOut, PosterURL: posterOut}, catalogID, nil
}

func ensureKinopoiskCatalogItem(ctx context.Context, pool *pgxpool.Pool, kinopoiskID, filmID int) (int, error) {
	filmID32, err := safeint.Int32FromInt(filmID)
	if err != nil {
		return 0, err
	}
	catalogID, err := db.New(pool).UpsertKinopoiskCatalogItem(ctx, db.UpsertKinopoiskCatalogItemParams{
		ExternalID: strconv.Itoa(kinopoiskID),
		FilmID:     pgtype.Int4{Int32: filmID32, Valid: true},
	})
	return int(catalogID), err
}

// SearchRAWGGames mirrors SearchRawgCatalogGamesService (local-first).
func SearchRAWGGames(
	ctx context.Context,
	pool *pgxpool.Pool,
	client *rawg.Client,
	queryText string,
	limit, page int,
) (SearchResponse, error) {
	q := NormalizeSearchQuery(queryText)
	if q == "" {
		return SearchResponse{}, nil
	}
	if limit < 1 {
		limit = 15
	}
	if limit > 40 {
		limit = 40
	}
	if page < 1 {
		page = 1
	}

	var hits []SearchHit
	merged := map[int]struct{}{}

	if page > 1 {
		pageSize := limit
		if pageSize < 5 {
			pageSize = 5
		}
		doc, err := client.SearchGames(rawg.GamesSearchParams{Search: q, Page: page, PageSize: pageSize})
		if err != nil {
			return SearchResponse{}, err
		}
		for _, dto := range doc.Results {
			if _, ok := merged[dto.ID]; ok {
				continue
			}
			merged[dto.ID] = struct{}{}
			gameID, catalogID, err := upsertGameFromListDTO(ctx, pool, dto)
			if err != nil {
				return SearchResponse{}, err
			}
			hits = append(hits, rawgHit(catalogID, gameID, dto, "remote"))
			if len(hits) >= limit {
				break
			}
		}
		hasMore := doc.NextURL != nil && *doc.NextURL != ""
		return SearchResponse{Items: hits, HasMore: hasMore}, nil
	}

	locals, err := loadLocalGames(ctx, pool, q, limit)
	if err != nil {
		return SearchResponse{}, err
	}
	for _, g := range locals {
		merged[g.RawgID] = struct{}{}
		catalogID, err := ensureRAWGCatalogItem(ctx, pool, g.RawgID, g.ID)
		if err != nil {
			return SearchResponse{}, err
		}
		hits = append(hits, gameRowHit(catalogID, g, "local"))
	}

	need := limit - len(hits)
	if need <= 0 {
		return SearchResponse{Items: hits, HasMore: len(locals) >= limit}, nil
	}

	pageSize := need
	if pageSize < 5 {
		pageSize = 5
	}
	doc, err := client.SearchGames(rawg.GamesSearchParams{Search: q, Page: 1, PageSize: pageSize})
	if err != nil {
		return SearchResponse{}, err
	}
	for _, dto := range doc.Results {
		if _, ok := merged[dto.ID]; ok {
			continue
		}
		merged[dto.ID] = struct{}{}
		gameID, catalogID, err := upsertGameFromListDTO(ctx, pool, dto)
		if err != nil {
			return SearchResponse{}, err
		}
		hits = append(hits, rawgHit(catalogID, gameID, dto, "remote"))
		if len(hits) >= limit {
			break
		}
	}
	hasMore := doc.NextURL != nil && *doc.NextURL != ""
	return SearchResponse{Items: hits, HasMore: hasMore}, nil
}

type gameRow struct {
	ID              int
	RawgID          int
	Name            *string
	Released        *string
	BackgroundImage *string
}

func loadLocalGames(ctx context.Context, pool *pgxpool.Pool, q string, limit int) ([]gameRow, error) {
	pattern := "%" + search.EscapeILIKEPattern(q) + "%"
	limit32, err := safeint.Int32FromInt(limit)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(pool).ListLocalGamesByNamePattern(ctx, db.ListLocalGamesByNamePatternParams{
		LikeEscape: []byte(pattern),
		Limit:      limit32,
	})
	if err != nil {
		return nil, err
	}
	out := make([]gameRow, 0, len(rows))
	for _, g := range rows {
		out = append(out, gameRow{
			ID:              int(g.ID),
			RawgID:          int(g.RawgID),
			Name:            pgconv.TextPtr(g.Name),
			Released:        pgconv.TextPtr(g.Released),
			BackgroundImage: pgconv.TextPtr(g.BackgroundImage),
		})
	}
	return out, nil
}

func gameRowHit(catalogID int, g gameRow, source string) SearchHit {
	title := "Untitled"
	if g.Name != nil && *g.Name != "" {
		title = *g.Name
	}
	return SearchHit{
		Provider:      providerRAWG,
		ExternalID:    strconv.Itoa(g.RawgID),
		Kind:          "game",
		Title:         title,
		Subtitle:      g.Released,
		CoverURL:      g.BackgroundImage,
		CatalogItemID: &catalogID,
		Source:        source,
	}
}

func rawgHit(catalogID, _ int, dto rawg.GameListItem, source string) SearchHit {
	title := dto.Name
	if title == "" {
		title = "Untitled"
	}
	return SearchHit{
		Provider:      providerRAWG,
		ExternalID:    strconv.Itoa(dto.ID),
		Kind:          "game",
		Title:         title,
		Subtitle:      dto.Released,
		CoverURL:      dto.BackgroundImage,
		CatalogItemID: &catalogID,
		Source:        source,
	}
}

func upsertGameFromListDTO(ctx context.Context, pool *pgxpool.Pool, dto rawg.GameListItem) (gameID, catalogID int, err error) {
	rawgID32, err := safeint.Int32FromInt(dto.ID)
	if err != nil {
		return 0, 0, err
	}
	id, err := db.New(pool).UpsertGameFromRAWGListItem(ctx, db.UpsertGameFromRAWGListItemParams{
		RawgID:          rawgID32,
		Slug:            optionalText(dto.Slug),
		Name:            optionalString(dto.Name),
		Released:        optionalText(dto.Released),
		BackgroundImage: optionalText(dto.BackgroundImage),
	})
	if err != nil {
		return 0, 0, err
	}
	gameID = int(id)
	catalogID, err = ensureRAWGCatalogItem(ctx, pool, dto.ID, gameID)
	return gameID, catalogID, err
}

func ensureRAWGCatalogItem(ctx context.Context, pool *pgxpool.Pool, rawgID, gameID int) (int, error) {
	gameID32, err := safeint.Int32FromInt(gameID)
	if err != nil {
		return 0, err
	}
	catalogID, err := db.New(pool).UpsertRAWGCatalogItem(ctx, db.UpsertRAWGCatalogItemParams{
		ExternalID: strconv.Itoa(rawgID),
		GameID:     pgtype.Int4{Int32: gameID32, Valid: true},
	})
	return int(catalogID), err
}

func optionalText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func optionalString(s string) pgtype.Text {
	if strings.TrimSpace(s) == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

// SearchCandidates merges Kinopoisk + RAWG with partial failure tolerance.
func SearchCandidates(
	ctx context.Context,
	pool *pgxpool.Pool,
	kp *kinopoisk.Client,
	rg *rawg.Client,
	keyword string,
	page, limit int,
) (CandidatesResponse, error) {
	norm := NormalizeSearchQuery(keyword)
	if len(norm) < kinopoiskMinQueryLen {
		return CandidatesResponse{
			Items:   []CandidateHit{},
			HasMore: false,
			Meta:    CandidatesMeta{DegradedSources: []string{}},
		}, nil
	}
	if limit < 1 {
		limit = 15
	}
	if limit > 40 {
		limit = 40
	}
	if page < 1 {
		page = 1
	}

	type sourceResult struct {
		name   string
		search SearchResponse
		err    error
	}

	var wg sync.WaitGroup
	results := make([]sourceResult, 0, 2)
	var mu sync.Mutex

	runSource := func(name string, fn func(context.Context) (SearchResponse, error)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctxTimed, cancel := context.WithTimeout(ctx, catalogProviderTimeout)
			defer cancel()
			sr, err := fn(ctxTimed)
			mu.Lock()
			results = append(results, sourceResult{name: name, search: sr, err: err})
			mu.Unlock()
		}()
	}

	runSource(providerKinopoisk, func(c context.Context) (SearchResponse, error) {
		return SearchKinopoiskLocalFirst(c, pool, kp, norm, page, limit)
	})
	if len(norm) >= rawgMinQueryLen {
		runSource(providerRAWG, func(c context.Context) (SearchResponse, error) {
			return SearchRAWGGames(c, pool, rg, norm, limit, page)
		})
	}
	wg.Wait()

	var degraded []string
	var filmHits, gameHits []SearchHit
	for _, res := range results {
		if res.err != nil {
			degraded = append(degraded, res.name)
			continue
		}
		if res.name == providerKinopoisk {
			filmHits = res.search.Items
		} else {
			gameHits = res.search.Items
		}
	}

	filmHasMore := false
	gameHasMore := false
	for _, res := range results {
		if res.err != nil {
			continue
		}
		if res.name == providerKinopoisk {
			filmHasMore = res.search.HasMore
		} else {
			gameHasMore = res.search.HasMore
		}
	}
	merged, hasMore := mergeCandidateHits(filmHits, gameHits, limit, filmHasMore, gameHasMore)
	items := make([]CandidateHit, 0, len(merged))
	for _, h := range merged {
		kindHint := h.Kind
		items = append(items, CandidateHit{
			CandidateID:   h.Provider + ":" + h.ExternalID,
			Provider:      h.Provider,
			ExternalID:    h.ExternalID,
			Kind:          h.Kind,
			KindHint:      &kindHint,
			Title:         h.Title,
			Subtitle:      h.Subtitle,
			CoverURL:      h.CoverURL,
			CatalogItemID: h.CatalogItemID,
			FilmID:        h.FilmID,
			Source:        h.Source,
		})
	}
	if degraded == nil {
		degraded = []string{}
	}
	return CandidatesResponse{
		Items:   items,
		HasMore: hasMore,
		Meta:    CandidatesMeta{DegradedSources: degraded},
	}, nil
}

func mergeCandidateHits(filmHits, gameHits []SearchHit, limit int, filmHasMore, gameHasMore bool) ([]SearchHit, bool) {
	seen := map[string]struct{}{}
	var merged []SearchHit
	hasMore := filmHasMore || gameHasMore

	appendUnique := func(h SearchHit) {
		key := h.Provider + ":" + h.ExternalID
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		merged = append(merged, h)
	}

	for _, h := range filmHits {
		appendUnique(h)
	}
	for _, h := range gameHits {
		appendUnique(h)
	}

	// local first, then title
	for i := 0; i < len(merged); i++ {
		for j := i + 1; j < len(merged); j++ {
			si, sj := sourceRank(merged[i].Source), sourceRank(merged[j].Source)
			if si > sj || (si == sj && strings.ToLower(merged[i].Title) > strings.ToLower(merged[j].Title)) {
				merged[i], merged[j] = merged[j], merged[i]
			}
		}
	}

	if len(merged) > limit {
		hasMore = true
		merged = merged[:limit]
	}
	return merged, hasMore
}

func sourceRank(source string) int {
	if source == "local" {
		return 0
	}
	return 1
}
