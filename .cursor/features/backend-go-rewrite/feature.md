# Feature: backend-go-rewrite

## Status

`in_progress` (planning / documentation)

## Scope

- Go backend replacement per [`docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md`](../../../docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md).
- Phase A: DB backfill + remove `⟦r⟧` / `[[r]]`.
- Phase B: remove watch party + in-app playback (backend + frontend).
- Phase C: Go api/worker/cli, schema freeze, crontab migration.

## Out of scope (cancelled by this feature)

- `film-radarr-playback`, in-app HLS/pleer, watch-leave-rate flow tied to `/films/:id/watch`.

## Acceptance criteria

- [ ] Zero DB rows with `⟦r` / `[[r` in text columns (or documented exceptions).
- [ ] No watch party / playback routes in API; no watch UI in frontend.
- [ ] `prod-cron-filmony.md` uses `filmony-cli`, no Celery `call`.
- [ ] `backend-go/db/schema.sql` committed; Python backend removed from prod compose.
- [ ] TMA smoke: login, feed, card create/edit, reactions, profile, watchlist.

## Docs

- [`docs/features/backend-go-rewrite.md`](../../../docs/features/backend-go-rewrite.md)