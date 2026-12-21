# Progress: backend-sqlc-hybrid

**Status:** in_progress

## Done

- 2026-12-21: Policy docs + `backend-sql-queries.mdc`
- 2026-12-21: sqlc batches — tastequiz, user, streaks, gate, watchlist (partial), auth, reactions (partial), mentions, franchises (label), genres/directors/actors/gamification (agent), collections/achievements (agent)

## Remaining inline SQL (~13 `pool.Query` sites)

Documented in `db/queries/README.md` — cursors, stats/heatmap, personal feed merge, syncrustfs.

## Verification

- `make backend-build` — OK
- `make backend-test-unit` — 55 passed (fixed `following_ratings_title_test` after sqlc)

## Next

- `make backend-test-integration` on CI / locally
- Feature closeout when integration green
