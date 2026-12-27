# discovery-ui-refresh — result

**Status:** `complete` — implementation in tree; quality gate recorded below. Merge pending user commit.

## Implemented

- **Backend:** migration `20261227040000_discovery_ui_refresh.sql`; feed source hide + feed dismissals; collection next-film / next-films; catalog following preview filters; trailer reminder (PUT); profile showcase (`showcase_film_ids`); `feed_reason_lines` on media_news feed items; sqlc + HTTP handlers and route registration.
- **Frontend:** feed news hierarchy, preferences mutations, reason banner; film sticky bar, collection next CTA, trailer remind client, spoiler filter; search filter chips + URL sync + long-press watchlist; collection list previews and progress/ETA copy; profile clickable metrics and 3-film showcase editor.
- **Tests:** integration suite §10.1, unit tests for collections/feed dismissal, frontend lib + two component tests per plan.

## Changed files (high level)

| Layer | Areas |
|-------|--------|
| `apps/backend-go/db/migrations/` | `20261227040000_discovery_ui_refresh.sql` |
| `apps/backend-go/db/queries/` | `feed.sql`, `feed_prefs.sql`, `collections.sql`, `catalog.sql`, `profile.sql` |
| `apps/backend-go/internal/` | `feedprefs/`, `collections/next_film.go`, `profile/showcase.go`, `medianews/engage.go`, transport handlers + `register*.go` |
| `apps/backend-go/tests/` | six integration + two unit files; `routes_manifest_test.go` |
| `apps/frontend/src/` | feed, film, search/catalog, collections, profile pages and components; `api/*`; `lib/*` + `lib/__tests__/*` |

## Verification

**Quality gate (2026-12-27) — all PASS:**

| Command | Outcome |
|---------|---------|
| `make backend-test` | OK — unit **67** passed, integration **112** passed |
| `cd apps/frontend && npm run lint` | OK — **0** errors; **1** existing warning (`FeedVirtualizedList.tsx`) |
| `cd apps/frontend && npm run build` | OK |
| `cd apps/frontend && npm test` | OK — **51** files, **196** tests |

```bash
make backend-test
cd apps/frontend && npm run lint && npm run build && npm test
```

**Targeted integration examples:**

```bash
make backend-test-one target=./apps/backend-go/tests/integration/get_collection_next_film_test.go
make backend-test-one target=./apps/backend-go/tests/integration/put_trailer_reminder_test.go
```

## Known limitations

- Collection **ETA v1** = `ceil(remaining / 7)` films/month constant (`collectionProgressCopy.ts`); no viewer-specific velocity yet.
- **Trailer remind** is API persistence only; no push/notification job shipped with this feature.
- **HOT:** slug not added to `in_progress` (max 2 slots occupied elsewhere); BACKLOG note updated — gate green, merge pending user commit.
- No bio / taste-quiz / collection pins reintroduced.

## Next steps

1. Single merge-ready commit per `plan.md` checklist (user-driven).
2. Optional promote slug on HOT when a slot frees; move BACKLOG row to Shipped after merge.
