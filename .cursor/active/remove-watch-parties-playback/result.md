# Result — remove-watch-parties-playback

**Status:** `in_progress` (awaiting full `make backend-test` with Postgres up)

## Implemented

- Alembic `q0r1s2t3u456_drop_watch_parties_watch_sessions.py`
- Backend: removed watch parties, watch sessions, playback resolver, co-view feed attachments, related Celery tasks and Telegram deep links
- Frontend: removed watch-party/playback clients, vitrine/badges, co-view feed UI, `/watch-party` route
- Docs: `docs/features/remove-watch-parties-playback.md`, updated `docs/engineering/prod-cron-filmony.md`

## Verification

- `make backend-test-unit` — 320 passed
- `make backend-test-integration` — not run (Postgres host unresolved; start full compose stack and re-run)
- Frontend: `npm run lint`, `build`, `test` — passed per implementation batch

## Follow-up

- Regenerate `backend-go/db/schema.sql` after migrate on a DB at head (Go integration bootstrap still reflects pre-drop snapshot until then).
- Cancel or archive `film-radarr-playback` in HOT (superseded by this spec).
- Homelab: drop watch-party cron line on deploy.