# collections-directors-tab — cross-cutting integration check

Checked: 2026-12-21. Scope: backend schema/API/seed, frontend catalog UX, and race-prone shared files.

## Race-prone files (parallel agents)

| File | Ratings + `returnTo` / directors helpers | Action |
|------|-------------------------------------------|--------|
| `apps/frontend/src/components/collections/CollectionFilmRow.tsx` | **PASS** — `CollectionFilmRatings` uses `viewer_rating`, `community_avg_rating`, `ratings_count` (L22–55); `returnTo` + `filmHref` query (L64–65) | No edit |
| `apps/frontend/src/lib/collectionsCatalogSource.ts` | **PASS** — `directors` in type, arrays, labels, `collectionKindForCatalogSource` → `director` (L3–33), `collectionsIndexBackHref` → `?source=directors` (L84–92) | No edit |
| `apps/backend-go/internal/collections/types.go` | **PASS** — `Summary`: `cover_url`, `director_kinopoisk_id` (L21–22); `FilmItem` rating fields (L46–48) | No edit |

## Checklist

| # | Expectation | Result | Evidence |
|---|-------------|--------|----------|
| 1 | Migration adds `cover_url`, `director_kinopoisk_id` | **PASS** | `apps/backend-go/db/migrations/20261221150000_collection_director_cover.sql` L4–5 |
| 2 | `schema.sql` reflects columns | **PASS** | `apps/backend-go/db/schema.sql` L155–156 (`collection` table) |
| 3 | Collection kind `director` used in seed | **PASS** | `apps/backend-go/internal/collections/seed_directors.go` L103 (`kind = 'director'`) |
| 4 | API summary includes `cover_url`, `director_kinopoisk_id` | **PASS** | `types.go` L21–22; mapped in `list.go` L14–15, L119–120; `get.go` L76–77 |
| 5 | Film items include viewer/community ratings | **PASS** | `list_films.go` L141–212; `types.go` L46–48; integration `get_collections_gate_watchlist_test.go` L86–174 |
| 6 | Seed JSON: 5 directors / 76 films | **PASS** | `apps/backend-go/internal/collections/seeddata/directors_five_kinopoisk.json` (verified via script) |
| 7 | CLI `collections seed-directors` | **PASS** | `apps/backend-go/cmd/filmony-cli/cmd/collections.go` L22–50; `Makefile` `seed-directors` target |
| 8 | FE `collectionsTypes` aligned with API | **PASS** | `apps/frontend/src/api/collectionsTypes.ts` L3–4, L14, L20, L36–38 |
| 9 | FE directors tab + `?source=` | **PASS** | `CollectionsSourceTabs.tsx` L22–25; `CollectionsIndexPage.tsx` L28–29, L94–95 |
| 10 | `DirectorCollectionListItem` uses `cover_url` | **PASS** | `DirectorCollectionListItem.tsx` L32, L44–57 |
| 11 | `CollectionFilmRow` ratings + `returnTo` on film link | **PASS** | `CollectionFilmRow.tsx` L22–55, L64–65 |
| 12 | Collection detail back to correct catalog tab | **PASS** | `CollectionDetailPage.tsx` L41, L46; `collectionsCatalogSource.ts` L84–96 |
| 13 | `FilmDetailPage` `backHref` from collection | **PASS** | `FilmDetailPage.tsx` L43–49, L445 (`backHref={collectionReturnTo ?? undefined}`) |
| 14 | Hide «Добавить с деталями» in collection context | **PASS** | `FilmDetailPage.tsx` L414 (`collectionReturnTo == null` guard) |
| 15 | `filmRateCardPath` passes `returnTo` | **PASS** | `FilmDetailPage.tsx` L400–403; `filmRateCardPath.ts` L1–30; tests `filmRateCardPath.test.ts` L33–40 |
| 16 | Director collection detail header cover | **PASS** | `CollectionDetailHeader.tsx` L27–28, L37–46 |

## Notes (non-blocking)

- **Manifest vs embed seed shape:** `.cursor/active/collections-directors-tab/manifests/directors_curated_filtered.json` uses curation fields (`label`, `film_id`, …); shipped artifact is `seeddata/directors_five_kinopoisk.json` (`slug`, `person_id`, `kinopoisk_id`, …). Both contain **5 directors / 76 films**; sync is a manual/export step, not a runtime breakage.
- **Film detail back without `returnTo`:** `TitleCommunityDetailLayout` omits `backHref` → `StickyBackHeader` falls back to `navigate(-1)` (`StickyBackHeader.tsx` L30–39). Collection flows always pass `returnTo` from `CollectionFilmRow`.
- **No dedicated UI test** for `CollectionFilmRow` rating rows (only `collectionsCatalogSource` / `filmRateCardPath` unit tests).
- **DB:** `collection.kind` is `varchar(16)` without a CHECK constraint for `director` (same pattern as other kinds).

## Verdict

**Clean** for the directors-tab vertical slice. No race damage in the three monitored files; no one-line fixes applied.

Remaining work is product/docs/process (feature closeout artifacts, optional `CollectionFilmRow` test), not integration defects.
