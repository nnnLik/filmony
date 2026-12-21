# sqlc query files

Hand-written SQL for [sqlc](https://sqlc.dev). Regenerate Go: **`make backend-sqlc`** from repo root (or `docker run sqlc/sqlc:1.28.0 generate` in `apps/backend-go` when host sqlc fails on macOS).

## Files

| File | Domain | Migration status |
|------|--------|------------------|
| `health.sql` | Platform ping | complete |
| `taste_quiz.sql` | Taste quiz sessions, invites, knowledge | complete |
| `auth.sql` | Telegram auth, gate access, user upsert | complete |
| `reactions.sql` | Reaction catalog, actors, target summaries | complete |
| `mentions.sql` | Profile slug → user id resolution | complete |
| `franchises.sql` | Franchise labels, summary stats, rated films (first page) | partial (cursor pages still inline) |
| `genres.sql` | Genre resolve/summary/catalog, rated films (first page) | partial (cursor pages still inline) |
| `directors.sql` | Director summary/catalog, rated films (first page) | partial (cursor pages still inline) |
| `actors.sql` | Actor summary, rated films (first page) | partial (cursor pages still inline) |
| `gamification.sql` | Shelf physics, passport, rated directors/franchises lists | complete |
| `user.sql` | GET /api/me profile lookup, telegram id, digest/engagement user rows | complete |
| `streaks.sql` | Rating streak day sets | complete |
| `gate.sql` | Gate access requests | complete |
| `watchlist.sql` | Watchlist create/planned/overlaps, evening pick, remove on rate | complete |
| `catalog.sql` | Catalog item detail, community stats, game copy, KP/RAWG local search upserts | partial (`list_films` / `community_cards` cursors still inline) |
| `search.sql` | User suggestions, members, catalog user/card search, followees | complete |
| `films.sql` | Film detail, award badges, recommendation id lookup, title/year lookup | complete |
| `feedposts.sql` | Feed post get, comment lists, enrichment, card-feed hydration | complete |
| `collections.sql` | Collection catalog, progress, pins, film lists (paginated cursor still inline in Go) | complete |
| `achievements.sql` | Achievement catalog, unlocks, rarity, metrics inputs, notify, profile pins | complete |
| `cards.sql` | User cards, comments, following ratings, comment counts by card | partial (`feed.go` personal merge cursor still inline) |
| `profile.sql` | Profile counts, tags/categories, activity, feed posts tab, export, watchlist | partial (`list_cards` filters still dynamic in Go) |
| `feed.sql` | Global feed entry listing by kind and cursor | complete |
| `developer.sql` | Developer mode flag | complete |
| `benchmark.sql` | Benchmark URL param context probes | complete |
| `yearrecap.sql` | Year recap snapshots, eligibility, precompute | complete |
| `monthlyrecap.sql` | Monthly/weekly period aggregates | complete |
| `controversy.sql` | Weekly controversy state and circle card loads | complete |
| `personaldigest.sql` | Digest batch recipients, activity SQL, delivery state | complete |
| `medianews.sql` | RSS poll, clustering, comments, hydrate | complete |

**Skipped (by design):** `internal/profile/stats.go`, `internal/profile/heatmap.go` (stats/heatmap remain inline); `internal/cards/feed.go` personal feed merge/hydrate (heavy dynamic SQL); `internal/reactions/syncrustfs`; large worker-only SQL.

## Adding queries

1. Edit or add `\<domain\>.sql` with `-- name: ... :one|:many|:exec`.
2. `make backend-sqlc` (or Docker command above)
3. Use `db.New(pool)` / `*db.Queries` from domain code — not inline strings for static SQL.

See [`docs/engineering/backend-sql-queries.md`](../../../docs/engineering/backend-sql-queries.md).
