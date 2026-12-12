# Remove watch parties and in-app playback (Phase B)

## Scope

Per `docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md` Phase B:

- Remove watch party API, services, models, Celery tasks, playback resolver, watch sessions.
- Alembic migration: drop watch_party*, watch_session*, feed_post.watch_session_id.
- Frontend: routes, APIs, vitrine «Смотрят сейчас», badges, co-view feed UI.
- Keep: watchlist CRUD, overlap, evening-for-two, card `watch_note`.

## Acceptance

- `make backend-test` passes in Docker.
- `cd frontend && npm run lint && npm run build && npm run test` passes.
- No `watch_party` / `WatchParty` / `resolve_film_playback` in `frontend/src` or active Python routes.
- Prod cron doc no longer lists watch-party expire job.