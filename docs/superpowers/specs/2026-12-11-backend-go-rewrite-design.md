# Backend rewrite on Go — design

**Status:** approved direction (2026-12-11)
**Audience:** solo maintainer; low traffic — scheduled downtime on cutover is acceptable.

This document supersedes informal chat plans. It covers: Go stack shape, frozen Postgres schema, **removal of in-app watch**, **legacy `⟦r⟧` reaction cleanup**, **cron without Celery**, and **frontend coupling**.

---

## Goals

1. Replace Python FastAPI + Celery with Go (`cmd/api`, `cmd/worker`, `cmd/cli`).
2. **No ORM** — SQL via **sqlc** + **pgx** (parameterized queries only).
3. **Go-idiomatic layout** — feature packages, not a mirror of Python `services/*` + `execute()`.
4. **Freeze DB schema** at cutover baseline; do **not** port Alembic history into Go.
5. Shrink product surface: **no watch parties / in-app playback**; **no legacy `⟦r{id}⟧` / `[[r{id}]]`** after a data migration.
6. Move scheduled jobs from **Celery `call`** to **host crontab** invoking **`filmony` CLI** in Docker.

Non-goals:

- 1:1 port of every Python module or management script on day one.
- Supporting Telegram Mini App in-app video / sync rooms.

---

## Go codebase shape

```
backend-go/
  cmd/
    filmony-api/       # HTTP
    filmony-worker/    # Asynq (or inline goroutines for tiny jobs — prefer one worker binary)
    filmony-cli/       # cron + rare ops (replaces manage_*.py over time)
  internal/
    platform/          # config, slog, postgres pool, redis, s3
    transport/http/    # chi/echo router, middleware — not named httpx
    feed/
    card/
    catalog/
    auth/
    ...
  db/
    schema.sql         # frozen snapshot (pg_dump --schema-only)
    queries/           # sqlc
    migrations/        # forward-only SQL from baseline (goose), after freeze
```

**Handler → use case function → sqlc `Queries`.** Repository interfaces only where tests need fakes.

---

## Postgres schema freeze

1. On a chosen revision, run `alembic upgrade head` on staging.
2. Dump schema only:

   ```bash
   pg_dump --schema-only --no-owner --no-privileges "$DATABASE_URL" \
     > backend-go/db/schema.sql
   ```

3. Commit `schema.sql` with a tag/note (git SHA of last Alembic revision).
4. **No further Alembic** after freeze; DDL changes go in `backend-go/db/migrations/*.sql`.
5. Regenerate sqlc in CI after any DDL change.

Python `backend/` is deleted after cutover; until then it may still run Alembic **only if** we have not frozen yet — pick a single cutover date.

---

## Phase A — Legacy reaction tokens `⟦r⟧` (before or in parallel with Go)

**Product:** canonical form is `:shortcode:` (see [`docs/features/colon-shortcode-markup.md`](../../features/colon-shortcode-markup.md)).
**Decision:** remove read/write support for `⟦r{id}⟧` and `[[r{id}]]` **after** DB backfill.

### A.1 Data migration (Python `manage_*` or one-off SQL)

Columns that may contain legacy reaction tokens (scan for `⟦r`, `[[r`):

| Table / column |
|----------------|
| `user_card.watch_note` |
| `card_comment.text` |
| `feed_post.body` |
| `feed_post_comment.text` |
| `watchlist_entry.note` (if present) |
| `taste_quiz_session_card.snapshot_watch_note` |

Algorithm (same as `rewrite_reaction_tokens`):

- For each legacy id, map `reaction_type.id` → `reaction_type.shortcode`.
- Replace `⟦r{id}⟧` / `[[r{id}]]` with `:shortcode:`.
- Rows with **unknown** ids: report in dry-run log; fix manually or strip token (product decision: prefer **dry-run report**, then force-fix or delete token).

Deliverables:

- `manage_backfill_legacy_reaction_tokens.py` with `--dry-run`, `--batch-size`, exit non-zero if unknown ids remain.
- Run on prod once; verify zero rows match legacy regex.

**Spoilers `⟦S⟧…⟦/S⟧`:** out of scope for this removal pass unless explicitly added; only `⟦r⟧` / `[[r]]` are dropped from parsers.

### A.2 Code removal (Python first, then not ported to Go)

**Backend:**

- `services/text/reaction_shortcodes.py` — drop legacy regex paths; keep `:shortcode:` only.
- Call sites: card comments, feed posts, watch notes, watchlist notes, planned card flows.
- Integration tests that assert legacy canonicalization → update or delete.

**Frontend:**

- `expandLegacyReactionTokens`, edit-mode expansion for `⟦r` in `CardFormFields.tsx`, legacy segments in `commentReactionTokens.ts` tests.
- Published render: only `:shortcode:` (+ spoilers `||…||`).

**Docs:** update [`colon-shortcode-markup.md`](../../features/colon-shortcode-markup.md) — legacy `⟦r⟧` section removed after Phase A.

---

## Phase B — Remove in-app watch & watch parties (before Go cutover recommended)

**Product:** no «Смотреть» playback inside the app, no sync rooms, no watch URLs in TMA.
**Keep:** **watchlist** («хочу посмотреть»), social slices that only use watchlist (e.g. «Оба хотите посмотреть», evening-for-two **without** opening a player).

### B.1 Backend removal

| Area | Action |
|------|--------|
| `api/watch_parties/` | Delete routes |
| `services/watch_parties/*` | Delete |
| `services/watch_sessions/*` | Delete |
| `services/films/resolve_film_playback.py`, playback providers (pleer/radarr/HLS) | Delete |
| `api/films` playback endpoints | Delete |
| `tasks/watch_party.py`, `tasks/watch_session.py` | Delete |
| Telegram: watch party invites, coview nudges | Delete |
| `daos/watch_party_dao.py`, models `watch_party*`, `watch_session*` | Delete after DB migration |
| `create_user_card` → `finalize_watch_session_if_ready` task enqueue | Remove |
| Feed: `attach_co_view_splits`, `watch_session_id` on `feed_post` | Remove feature; nullable FK dropped in migration |
| Year recap `coview_year` | Keep historical count or freeze at 0 — document in year-recap if slide copy changes |

**DB migration (forward SQL after schema freeze):**

- Drop link tables (`watch_party_watch_session_link`, members, parties, messages if any remain).
- Drop `watch_session` and `watch_party` tables.
- `feed_post.watch_session_id` — drop FK + column (or leave nullable orphan column dropped in same migration).
- Remove prod cron: `tasks.watch_party.end_expired_watch_parties` (see cron section).

Cancel / archive product specs: `film-radarr-playback`, `film-hls-playback`, watch-party docs, `tma-watch-open-browser`, `watch-ux-social-provider-slices` **playback / party** sections only.

### B.2 Frontend removal

| Area | Action |
|------|--------|
| Routes | Remove `/films/:id/watch`, `WatchPartyRedirectPage` |
| Pages | Delete `FilmWatchPage.tsx` |
| `components/watchparty/*` | Delete entire tree |
| Hooks / lib | `useEnsureWatchParty`, `openFilmWatchInBrowser`, `watchLeaveRatePrompt`, `WatchLeaveRateSheet` |
| API | `watchPartyApi.ts`, `watchPartyTypes.ts`, tests |
| Film / catalog UI | Remove «Смотреть» buttons, playback unavailable states, vitrine **«Смотрят сейчас»** (`WatchingNowVitrineSection`) |
| Deep links | `miniAppCardDeepLink` — remove `party=` watch party params |
| Profile / film detail | Remove wiring that opens in-app or synced watch |

**Keep and regression-test:**

- `ProfileWatchlistPanel`, watchlist CRUD API usage.
- `WatchlistOverlapSection`, `EveningForTwoSection` (pick from shared watchlist only).
- Card `watch_note` text field (name is historical; it is **not** playback).

### B.3 Verification

```bash
# backend (until Python retired)
make backend-test
# frontend
cd frontend && npm run lint && npm run build && npm run test
```

Grep gate: no `watch_party`, `WatchParty`, `FilmWatchPage`, `resolve_film_playback` in `frontend/src` / `backend-go` (once exists).

---

## Phase C — Go API + worker

Build only domains **not removed** in A/B. OpenAPI or golden HTTP tests from current `/api` for must-have TMA flows:

- Auth (Telegram initData / JWT)
- Feed, cards, feed posts, reactions, comments
- Profile, subscriptions, watchlist
- Catalog, search, films **without playback**
- Achievements, collections, gamification, taste quiz, year recap (prioritize by current product use)

**Do not port:** watch party stack, playback resolver, legacy `⟦r⟧` parsers.

---

## Celery → Linux crontab + CLI

Today: [`docs/engineering/prod-cron-filmony.md`](../../engineering/prod-cron-filmony.md) uses `docker exec … celery -A celery_app call …`.

**Target:**

| Schedule (UTC) | New invocation (example) |
|----------------|---------------------------|
| `0 10 * * 1` | ~~`filmony-cli personal-digest weekly`~~ — **removed 2026-12** (monthly-only digest) |
| `0 10 1 * *` | `filmony-cli personal-digest monthly` |
| `0 4 * * *` | `filmony-cli achievements recalculate-rarity` |
| `*/15 * * * *` watch party expire | **Remove** |

Ad-hoc / rare ops (today `manage_*.py`):

| Script (Python, until ported) | CLI command (Go) |
|-------------------------------|------------------|
| `manage_precompute_year_recaps.py` | `filmony-cli year-recap precompute --year Y` |
| `manage_upload_year_recap_music.py` | `filmony-cli year-recap upload-music …` |
| `manage_backfill_film_cast.py` | `filmony-cli catalog backfill-cast …` |
| `manage_seed_*`, `manage_backfill_*`, … | Port on demand; same flags where possible |

**Worker binary:** Telegram notification tasks (today `tasks.telegram_engagement.*`) move to Asynq handlers enqueued from API; cron only calls **CLI** for batch/schedules, not Celery.

Update `prod-cron-filmony.md` on cutover day.

---

## Cutover

1. Complete Phase A + B on Python **or** ship A/B with last Python release, then Go implements clean parsers only.
2. Freeze `schema.sql`; deploy `filmony-api` + `filmony-worker`.
3. Short maintenance window: stop `filmony-backend` + `filmony-celery-worker`; run pending SQL migrations; start Go containers; smoke TMA.
4. Point homelab crontab at `filmony-cli`.

---

## Frontend coupling checklist

Any backend change below **requires** a frontend release (can be same deploy window):

- [ ] No routes to `/films/:id/watch`
- [ ] No watch party API client
- [ ] No «Смотреть» / player UI on film and catalog pages
- [ ] Comment/feed/watchlist composers: no legacy `⟦r` expansion UX
- [ ] Renderers assume `:shortcode:` only for reactions
- [ ] Deep links and share URLs updated (no party slug)
- [ ] Optional: year recap copy if `coview_year` removed from slide

---

## Risk notes

- **Low traffic:** dual-run proxy optional; single cutover OK.
- **Unknown `⟦r` ids** in DB block Phase A.2 — run dry-run before deleting parsers.
- **Orphan feed posts** referencing watch sessions — migrate or null before drop FK.
- **HOT features** `film-radarr-playback`, `watch-leave-rate-create-flow`, `tma-watch-open-browser` — close as **cancelled / superseded** by this spec.

---

## References

- [Frontend perf / unrelated](../../features/frontend-perf-pass.md)
- [Colon shortcode markup](../../features/colon-shortcode-markup.md)
- [Prod cron (current)](../../engineering/prod-cron-filmony.md)
- [Watch UX slices — retire playback sections](../../features/watch-ux-social-provider-slices.md)
