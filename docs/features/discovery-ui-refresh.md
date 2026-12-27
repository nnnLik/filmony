# Discovery UI refresh

**Feature slug:** `discovery-ui-refresh`
**Status:** implemented — **quality gate passed** (2026-12-27); merge pending user commit. Slug remains in BACKLOG — HOT `in_progress` cap occupied.

UX refresh across feed, film detail, search/catalog, collections list, and profile per design spec and HTML concept. Does **not** reintroduce bio, taste-quiz, or collection pins.

**Design:** `docs/superpowers/specs/2026-12-27-discovery-ui-refresh-design.md`
**Plan:** `.cursor/active/discovery-ui-refresh/plan.md`

## Summary

| Area | Change |
|------|--------|
| **Feed** | News cards: type + source hierarchy, optional «Почему» (`feed_reason_lines`), in-feed lead reading, hide source / dismiss item via preferences API |
| **Film** | Sticky action bar, collection «следующий в списке», trailer remind (PUT only), comment spoiler filter |
| **Search** | Single chip filter row, «8+ у друзей» / in-collection filters, following preview on rows, long-press → watchlist |
| **Collections** | Three mini-posters + «Следующий в списке» CTA aligned with `next-film`; progress copy with remaining count |
| **Profile** | Clickable stat tiles → rated drill-down; editable 3-poster showcase; no extra main tab row for collections |

## API

| Method | Path | Notes |
|--------|------|--------|
| POST | `/api/me/feed-preferences/sources/{source_slug}/hide` | Hide a media-news source; 204 |
| POST | `/api/me/feed-dismissals` | Body `{ target_type, target_id }`; 204 |
| GET | `/api/collections/{slug}/next-film` | Next unrated film for viewer in collection |
| GET | `/api/collections/{slug}/next-films?limit=` | Up to N next unrated (default 3 for list previews) |
| PUT | `/api/me/trailer-reminders` | Body `{ film_id }`; 204 — **persistence only; no push/notification worker** |
| PATCH | `/api/me/profile` | `showcase_film_ids` — exactly 0 or 3 film IDs |
| GET | `/api/catalog/films` | Query: `include_following_preview`, `min_following_rating`, `in_viewer_collections` |
| GET | `/api/collections` | `include_previews=1` → `next_films_preview` on items |
| Feed payloads | media_news items | Optional `feed_reason_lines: string[]` |

Path param for hide-source is **`source_slug`** (spec §4.2 `sourceKey` alias).

## UI (high level)

- **Feed:** `MediaNewsFeedCard`, `FeedReasonBanner`, `MediaNewsFeedActions`, `feedPreferencesApi`, `feedNewsActions`
- **Film:** `FilmDetailStickyBar`, `filmDetailSticky`, trailer remind wiring, `FilmCollectionsStrip` / collection CTAs, `commentSpoilerFilter` on detail pages
- **Search:** `SearchPage` + `FilterChipRow`, `catalogSearchFilters`, `CatalogFilmsSection` / `CatalogRatedFilmRow` (500ms long-press), `CatalogWatchlistQuickSheet`
- **Collections:** `CollectionListItem`, `DirectorCollectionListItem`, `collectionProgressCopy` (remaining + ETA string)
- **Profile:** `ProfileCompactMetrics`, `ProfileShowcaseSection`, `profileStatLinks`

## Tests

**Backend** (`make backend-test`):

- `tests/integration/post_feed_preferences_hide_source_test.go`
- `tests/integration/post_feed_dismissal_test.go`
- `tests/integration/get_collection_next_film_test.go`
- `tests/integration/get_catalog_films_following_preview_test.go`
- `tests/integration/put_trailer_reminder_test.go`
- `tests/integration/patch_me_profile_showcase_test.go`
- `tests/unit/collections/next_film_test.go`, `tests/unit/feed/dismissal_test.go`
- `internal/transport/http/api/routes_manifest_test.go` (new routes)

**Frontend** (`cd apps/frontend && npm test`):

- Lib: `feedNewsActions`, `filmDetailSticky`, `commentSpoilerFilter`, `catalogSearchFilters`, `collectionProgressCopy`, `profileStatLinks`
- Components: `MediaNewsFeedCard.test.tsx`, `CollectionListItem.test.tsx`

**Quality gate (§10.3) — passed 2026-12-27:**

- `make backend-test` — OK (unit 67, integration 112)
- `npm run lint` — OK (0 errors; 1 existing warning `FeedVirtualizedList.tsx`)
- `npm run build` — OK
- `npm test` — OK (51 files, 196 tests)

Recorded in `.cursor/active/discovery-ui-refresh/result.md`.

## Limitations

- **Collection ETA v1:** months estimate uses `ceil(remaining / 7)` with constant **7 films/month** (`COLLECTION_ETA_FILMS_PER_MONTH` in `collectionProgressCopy.ts`). Stats-based rate is future work.
- **Trailer remind:** `PUT /api/me/trailer-reminders` stores intent only; **no scheduled push job** in this epic.
- **Catalog advanced filters:** if `min_following_rating` / `in_viewer_collections` prove expensive in prod, plan allows shipping with chips disabled and URL parser tests still in place.
- **Registry:** feature is **not** promoted on HOT (two `in_progress` slots already taken); tracking stays under BACKLOG until merge and optional HOT promotion.

## Out of scope (unchanged)

Bio, taste-quiz, profile collection pins; streaming «where to watch»; challenge rails in feed.

## Verification

```bash
make backend-test
cd apps/frontend && npm run lint && npm run build && npm test
```

Manual smoke: feed news tab (why banner, hide source), film sticky bar + next-in-collection + trailer remind + spoiler filter, search chips + long-press watchlist, collections list previews/CTA, profile stats drill + showcase edit.
