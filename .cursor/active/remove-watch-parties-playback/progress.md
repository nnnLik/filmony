# remove-watch-parties-playback — progress

**Status:** `in_progress` (backend Phase B complete; integration tests blocked by DB DNS in this environment)

## Deleted paths

- `backend/src/api/watch_parties/`
- `backend/src/services/watch_parties/`
- `backend/src/services/watch_sessions/`
- `backend/src/providers/playback/`
- `backend/src/tasks/watch_party.py`, `backend/src/tasks/watch_session.py`
- `backend/src/daos/watch_party_dao.py`
- `backend/src/models/watch_party.py`, `watch_party_enums.py`, `watch_session.py`, `watch_session_enums.py`
- `backend/src/services/films/resolve_film_playback.py`
- `backend/src/services/telegram/send_watch_party_invite_notification.py`
- `backend/src/services/telegram/send_coview_nudge_notification.py`
- Tests: `test_film_playback_routes.py`, `test_watch_party_*.py`, `test_watch_session_services.py`, `test_watch_party_v2.py`, `tests/unit/providers/playback/`, `tests/unit/services/watch_parties/`

## Changed paths

- `backend/src/migrations/versions/q0r1s2t3u456_drop_watch_parties_watch_sessions.py` (new)
- `backend/src/api/router.py` — unregistered watch-parties router
- `backend/src/api/films/routes.py`, `api/films/schemas.py` — removed playback endpoint
- `backend/src/api/cards/schemas.py`, `feed_post_feed_mapping.py` — removed `co_view_splits`
- `backend/src/services/cards/list_user_card_feed.py` — removed co-view attach
- `backend/src/services/cards/create_user_card.py` — removed watch-session rating + celery finalize
- `backend/src/services/watchlist/create_watchlist_entry.py` — removed `CreateWatchSessionService`
- `backend/src/models/feed_post.py`, `models/__init__.py`
- `backend/src/celery_app.py`, `conf/settings.py` — dropped playback/watch-party settings and tasks
- `backend/src/services/health/check_backend_readiness.py` (+ unit test)
- `backend/src/services/telegram/mini_app_link.py` — removed watch-party deep links
- `backend/src/tests/support/plugins.py`
- `scripts/prod_benchmark_get_endpoints.py` — removed watch_party context SQL

## Verification

- `grep` on `backend/src` runtime: only historical migrations reference watch_party/watch_session.
- `docker exec … uv run python` import smoke: OK.
- `make backend-test-integration`: failed — Postgres host not resolvable from worker (`socket.gaierror`); stack not fully up.

## Kept (per spec)

- Watchlist API/services including `planned_watch_partners` and partner invites
- `watch_note` on user cards
- `year_recap` `coview_year=0`

## Frontend (Phase B.2)

### Deleted paths

- `frontend/src/api/watchPartyApi.ts`, `watchPartyTypes.ts`, `watchPartyWatchingApi.ts`, `filmPlaybackApi.ts`
- `frontend/src/pages/WatchPartyRedirectPage.tsx`
- `frontend/src/components/watchparty/*`
- `frontend/src/hooks/useWatchingNowOfUsers.ts`
- `frontend/src/lib/mergeWatchPartyMessages.ts` + test
- `frontend/src/lib/watchLeaveRatePrompt.ts` + test (logic moved to `filmRateCardPath.ts`)
- `frontend/src/components/feed/CoViewSplitRatings.tsx`

### Changed paths

- `frontend/src/routes.tsx` — removed `/watch-party/:inviteSlug`
- `frontend/src/lib/miniAppCardDeepLink.ts` — dropped watch-party start_param routing
- Feed/profile/card pages — removed Watching Now badges, vitrine, `co_view_splits` UI and batch hooks
- `frontend/src/api/feedInFeedTypes.ts`, `feedPostApi.ts` — removed `co_view_splits`
- `frontend/src/lib/filmRateCardPath.ts` (new) — `FilmDetailPage` rate-card deep link helper
- `frontend/src/auth/authBootstrap.test.ts` — partial `profileApi` mock keeps `parseTelegramAuthResponse`

### Verification

- `grep` on `frontend/src`: no `WatchParty`, `watchParty`, `watch_party`, `filmPlayback`
- `cd frontend && npm run lint && npm run build && npm run test` — pass (lint: 0 errors, 1 pre-existing warning)