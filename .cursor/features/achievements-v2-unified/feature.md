# Achievements v2: unified, rare, noticeable

## Metadata
- Feature slug: `achievements-v2-unified`
- Status: `draft`
- Target area: fullstack
- Created at: 2026-12-10
- Supersedes / extends: `achievements-rarity-profile-pins` (v1 collection achievements)
- Absorbs: `profile-gamification-stamps` (passport stamps + marathons) — see §Migration
- Depends on: `collections-core` (collection progress + completion hook), `engagement-telegram-notifications` (Telegram DM delivery), `feed-posts` (sharing)

## Problem

The current reward system is three parallel, unconnected systems, and all three fail the same way.

| System | Where | Volume | How it unlocks | What a user can do |
|---|---|---|---|---|
| Collection achievements | `models/achievement.py`, `services/achievements/` | ~12 (one per collection) | 100% collection, sticky | Pin 1–3, own profile only |
| Passport stamps | `const/passport_stamps.py`, `compute_passport_stamps.py` | 41 fixed **+ one per director** (`director_first_{id}`) **+ one per country** (`country_first_{slug}`) | Computed on read | Nothing (read-only) |
| Marathons | `compute_marathon_achievements.py` | One per director/franchise with 5+ ratings | Computed on read | Nothing (read-only) |

Concrete failure modes:

1. **The user never learns they unlocked something.** No toast, no Telegram message, no DB event. `achievements-rarity-profile-pins` explicitly deferred notifications ("Notifications on unlock (optional follow-up)"). The only way to see an unlock is to open Profile → Stats → «Награды».
2. **Awards are given for nothing.** `director_first_*` fires on the first rated film by any new director; `country_first_*` on the first film from any new country; `first_rating_10` / `first_rating_1` on the first extreme rating; `binge_day` on 3 ratings in a day. An active user accumulates **hundreds** of stamps, so the collection reads as noise, not achievement.
3. **Nothing can be done with them.** Stamps and marathons are read-only. Only collection achievements can be pinned, and only 3 of them, and only on the owner's own profile.

## Goal

Replace three systems with **one** achievement system that is **small, meaningful, rare, and noticeable**:

- **One catalog** (~12–15 achievements) with **tiers** instead of one-off rows.
- **Every achievement has rarity** (percent + holder count), not just collections.
- **Every unlock is announced** — in-app toast + Telegram DM.
- **Every achievement is actionable** — pin any unlocked achievement; pins are public.
- **Engagement loops** — rarest achievement on profile, share to feed, compare with a friend.

## Scope

### In scope

- **Unified `Achievement` catalog** with `kind` (`collection` / `milestone` / `marathon`), `tier`, `family_slug`, `target_value`, `progress_metric`.
- **Persisted unlocks** — all achievements (including former stamps/marathons) are written to `UserAchievement` at unlock time, not computed on read.
- **Unlock detection** on card create/update/delete and on collection completion.
- **Unlock notifications** — in-app toast + Telegram DM, idempotent, one message per achievement.
- **Progress on locked achievements** — `progress_current` / `progress_target` exposed by API and rendered in UI («3/5», not «Заблокировано»).
- **Rarity for all achievements** — existing `RecalculateAchievementRarityService` extended to the whole catalog.
- **Pins for any achievement** — remove the collection-only constraint; public profile shows pins.
- **«Редчайшая ачивка»** block on own and public profile.
- **Share to feed** — user-initiated post from an unlocked achievement.
- **Compare with a friend** — achievement diff between viewer and another user.
- **Cleanup** — delete `director_first_*`, `country_first_*`, `first_rating_10`, `first_rating_1` from the passport; retire the separate stamps/marathons read paths.

### Out of scope

- Leaderboards / «top achievers» rankings.
- Real-time rarity on every unlock (daily batch stays).
- Achievement editing by users (catalog is system-owned).
- Retroactive Telegram DMs for achievements unlocked before this feature ships (backfill unlocks silently; see §Migration).
- New collection definitions (owned by `collections-core`).

## Achievement catalog (v2)

All tiers are **cumulative**: unlocking a higher tier does not revoke lower tiers. Each tier is a separate catalog row with its own rarity.

### Milestones (`kind = milestone`)

| Family | Slug pattern | Tiers | Metric | Notes |
|---|---|---|---|---|
| Киноман | `rated-count-{n}` | 10 / 50 / 100 / 500 | distinct meaningful rated cards | Replaces nothing; new anchor achievement |
| Путешественник | `countries-{n}` | 5 / 10 / 20 | distinct `Film.countries` | Replaces `countries_total_*` stamps |
| Жанровед | `genres-{n}` | 5 / 10 / 15 | distinct `Film.genres` | Replaces `genres_total_*` stamps |
| Хроно-путешественник | `decades-{n}` | 3 / 5 / 7 | distinct film decades | Replaces `decade_first_*` stamps (aggregated) |
| Кино-марафонец | `binge-days-{n}` | 1 / 10 / 50 | calendar days with 3+ ratings | Replaces `binge_day` stamp |
| Хоррор-выживший | `horror-{n}` | 5 / 25 / 100 | rated horror films | Replaces `horror_survivor` stamp |
| Противоречие | `contrarian-{n}` | 1 / 10 / 50 | cards flagged `is_contrarian` | New; reuses existing contrarian badge logic |

### Marathons (`kind = marathon`)

| Family | Slug pattern | Tiers | Metric | Notes |
|---|---|---|---|---|
| Режиссёрский марафон | `director-marathon-{n}` | 5 / 10 / 25 | max films by one primary director | **One family, not one row per director.** Label carries the director name at unlock time |
| Франшиза | `franchise-marathon-{n}` | 5 / 10 | max films in one franchise | Same — one family |

> Design note: v1 created one achievement per director/franchise. v2 keeps **one family with tiers**; the specific director/franchise is stored as unlock context (`unlock_context` JSON: `{director_kinopoisk_id, director_name}` / `{franchise_key, franchise_label}`) and shown in the notification and pin tooltip.

### Collections (`kind = collection`)

Unchanged from v1 — one achievement per collection slug:

| Collection | Slug |
|---|---|
| Letterboxd Top 500 | `letterboxd-top-500` |
| Oscar seasons | `oscars-{year}` |
| Horror 250 | `horror_250` |
| Samurai 100 | `samurai_100` |
| MCU | `mcu` |
| One Million Watched | `one_million_watched` |

### Removed (do not migrate)

- `director_first_{kp_id}` — first film by a director is not an achievement.
- `country_first_{slug}` — first film from a country is not an achievement.
- `first_rating_10`, `first_rating_1` — first extreme rating is not an achievement.
- `countries_5_in_{year}`, `chrono_year_{year}`, `high_streak_3`, `mood_swings`, `director_fan_{kp_id}` — folded into the tiered families above or dropped.

## Functional Requirements

### FR-1 — Catalog model

Extend `Achievement` (`backend/src/models/achievement.py`):

| Column | Type | Notes |
|---|---|---|
| `kind` | enum `collection` / `milestone` / `marathon` | new |
| `family_slug` | `String(64)` | groups tiers, e.g. `rated-count` |
| `tier` | `SmallInteger` | 1..N within family |
| `target_value` | `Integer` | e.g. 100 for `rated-count-100` |
| `progress_metric` | `String(64)` | key the progress service computes, e.g. `rated_count` |
| `collection_slug` | `String(64)` **nullable** | only for `kind = collection` (was non-null) |
| `sort_order` | `SmallInteger` | display order within family |

- `slug` stays unique and stable.
- `collection_slug` becomes nullable; add a partial unique index `WHERE collection_slug IS NOT NULL`.
- Existing rarity columns (`holders_count`, `eligible_users_count`, `rarity_percent`, `rarity_calculated_at`) stay and apply to **all** kinds.

### FR-2 — Persisted unlocks

- All unlocks are written to `UserAchievement` at unlock time.
- Extend `UserAchievement` with `unlock_context` (`JSON`, nullable) for marathon director/franchise context.
- Unlock is **sticky** — deleting ratings never removes a row (existing invariant, keep it).
- Unlock is **idempotent** — `ON CONFLICT DO NOTHING` on `(user_id, achievement_id)` (existing pattern in `GrantCollectionAchievementService`).

### FR-3 — Unlock detection

New service `EvaluateAchievementsService` (`backend/src/services/achievements/evaluate_achievements.py`):

- `execute(user_id, *, trigger: Literal['card_created','card_updated','card_deleted','collection_completed'])`
- Computes current metric values for the user (one aggregate query per metric family, not per achievement).
- For every catalog achievement whose `target_value` is met and which is not yet unlocked → insert `UserAchievement`, collect `UnlockedAchievementDTO`.
- Returns the list of newly unlocked achievements (empty list = no-op).
- **Call sites:**
  - `CreateUserCardService.execute` — after card persisted and collection progress refreshed.
  - `UpdateUserCardService.execute` — when rating/planned state changes.
  - `DeleteUserCardService.execute` — after progress refresh (unlocks stay sticky; evaluation only adds).
  - `CompleteCollectionService.execute` — replaces the direct `GrantCollectionAchievementService` call for `kind = collection`.
- `GrantCollectionAchievementService` is folded into `EvaluateAchievementsService` (or kept as a thin adapter) — one entry point for all unlocks.

### FR-4 — Unlock notifications

New service `NotifyAchievementUnlockedService` (`backend/src/services/telegram/notify_achievement_unlocked.py`), following the existing pattern (`notify_reaction_added.py`, `notify_follower_new_user_card.py`):

- `execute(user_id, achievement_slug, unlock_context)` — sends one HTML DM via `deliver_engagement_html_message`.
- Message: achievement title, tier, rarity («Получили 2.4% пользователей»), unlock context (director/franchise name for marathons), deep link into the app.
- Deep link: new start_param `a{achievement_slug}` → `resolveStartParamToPath` maps to `/profile?tab=rewards&achievement={slug}` (see FR-8).
- **Idempotency:** add `notified_at` to `UserAchievement`; the notifier sets it and skips rows already notified. This also prevents duplicate DMs on retries.
- **Delivery:** Celery task `tasks.achievements.notify_unlocked` (new module `backend/src/tasks/achievement_notifications.py`), registered in `celery_app._register_all_tasks`, mirroring `tasks/telegram_engagement.py`. Enqueued from the API layer after the card/collection request commits (same pattern as `notify_followers_new_user_card` in `api/cards/routes.py`).
- **In-app toast:** the card create/update response gains `newly_unlocked_achievements: [...]`; the frontend shows a toast/overlay. No polling.

### FR-5 — Progress on locked achievements

- `ListUserAchievementsService` returns `progress_current`, `progress_target`, `progress_percent` for every achievement.
- Progress is computed by the same metric functions used in FR-3 (shared module `services/achievements/metrics.py`), so unlock and display never disagree.
- For `kind = collection`, progress comes from `UserCollectionProgress` (`rated_count` / `total_count`).
- For marathon families, progress = current max films by one director / one franchise.

### FR-6 — Rarity for all achievements

- `RecalculateAchievementRarityService` already iterates the whole catalog — no logic change, but:
  - verify it runs for `kind = milestone` / `marathon` rows too (it does — it selects all `Achievement`);
  - keep denominator = users with ≥1 meaningful rated card (`meaningful_rated_card_criteria`).
- Add a **rarity tier** helper (`services/achievements/rarity_math.py`): `common` (≥20%), `uncommon` (5–20%), `rare` (1–5%), `epic` (0.1–1%), `legendary` (<0.1%). Exposed in API and used for UI styling.

### FR-7 — Pins for any achievement

- `SetUserAchievementPinsService` — remove the collection-only assumption; any unlocked achievement can be pinned (it already validates "unlocked", keep that).
- Max 3 pins stays (`MAX_ACHIEVEMENT_PINS`).
- `PinnedAchievementDTO` / `PinnedAchievementResponse` gain `kind`, `tier`, `rarity_tier`, `unlock_context`.
- Public profile `pinned_achievements` shows all kinds.

### FR-8 — «Редчайшая ачивка» + profile block

- New API field on own and public profile payloads: `rarest_achievement` (the unlocked achievement with the lowest `rarity_percent`, tie-break by `unlocked_at` desc).
- Frontend: a compact card at the top of the «Награды» tab and on the public profile: icon, title, rarity badge, «Получили N пользователей».
- Deep link target `/profile?tab=rewards&achievement={slug}` opens the rewards tab scrolled to that achievement.

### FR-9 — Share to feed

- New endpoint `POST /api/me/achievements/{slug}/share` → creates a `FeedPost` via `CreateFeedPostService` with a generated body («Получил ачивку «Киноман III» — 100 фильмов. Её получили 2.4% пользователей») and `referenced_card_id = NULL`.
- Feed rendering: add `achievement_slug` to `FeedPost` (nullable FK to `achievement.slug` or `achievement.id`) and a dedicated feed card variant (`AchievementFeedCard`) — do **not** overload `body` text.
- Share is user-initiated only; no auto-posting.
- Guard: cannot share a locked achievement; cannot share the same achievement twice within 24h (dedupe).

### FR-10 — Compare with a friend

- New endpoint `GET /api/users/{user_id}/achievements/compare` → `{ shared: [...], only_viewer: [...], only_target: [...] }` with rarity on each item.
- Frontend: «Сравнить» button on a friend's profile → modal with three sections.
- Auth required; respects existing public-profile visibility rules.

### FR-11 — UI (own profile «Награды»)

`AchievementsPanel` changes:

- **Sort:** unlocked first (by `unlocked_at` desc), then **«скоро откроется»** (locked with `progress_percent ≥ 80`, by progress desc), then the rest by family/tier.
- **Locked rows** show progress («3/5», progress bar), not «Заблокировано».
- **Rarity badge** on every row, styled by `rarity_tier`.
- **Pin picker** accepts any unlocked achievement.
- **Unlock toast** — a shared `AchievementUnlockToast` component, triggered by `newly_unlocked_achievements` in mutation responses.
- Group by `kind` → family, with tier ladder visible (e.g. Киноман: 10 ✓ / 50 ✓ / 100 ● / 500 ○).

### FR-12 — Cleanup of the old systems

- `const/passport_stamps.py`: remove `director_first`, `country_first`, `first_rating_10`, `first_rating_1`, `countries_5_in_year`, `chrono_year`, `high_streak`, `mood_swings`, `director_fan` definitions.
- `compute_passport_stamps.py`: stop emitting the removed stamps; keep only what is not yet migrated (or delete the service entirely if all stamps are folded into v2 — decide in `plan.md`).
- `compute_marathon_achievements.py`: remove from the profile read path; marathons now come from `UserAchievement`.
- `frontend/src/lib/gamification/passportStamps.ts`: remove `parseDirectorFirstKinopoiskId`, `country_first_*` / `director_first_*` parsing, `first_rating_10` / `first_rating_1` meta.
- `ProfilePassportPanel`: drop the removed categories; keep the panel only if something remains, otherwise remove it and let `AchievementsPanel` own the «Награды» tab.
- `build_monthly_recap.py`: `_achievements_unlocked_in_window` keeps working (it reads `UserAchievement` + `Achievement`); the marathon branch must switch to `UserAchievement` rows.

## API contract (v2)

| Method | Path | Auth | Purpose |
|---|---|---|---|
| `GET` | `/api/me/achievements` | user | Full catalog + unlock state + progress + rarity + pin state |
| `PUT` | `/api/me/achievement-pins` | user | Body `{ achievement_slugs: [...] }`, max 3, any unlocked kind |
| `POST` | `/api/me/achievements/{slug}/share` | user | Share unlocked achievement to feed |
| `GET` | `/api/users/{user_id}/achievements/compare` | user | Achievement diff vs another user |
| `GET` | `/api/users/{user_id}/profile` | user | Adds `pinned_achievements` (all kinds) + `rarest_achievement` |

`AchievementItemResponse` (extended):

```json
{
  "slug": "rated-count-100",
  "kind": "milestone",
  "family_slug": "rated-count",
  "tier": 3,
  "title": "Киноман III",
  "description": "100 оценённых фильмов",
  "icon_key": "film",
  "collection_slug": null,
  "target_value": 100,
  "progress_current": 64,
  "progress_target": 100,
  "progress_percent": 64.0,
  "unlocked": false,
  "unlocked_at": null,
  "unlock_context": null,
  "holders_count": 412,
  "eligible_users_count": 17300,
  "rarity_percent": 2.38,
  "rarity_tier": "rare",
  "rarity_calculated_at": "2026-12-10T03:00:00Z",
  "is_pinned": false,
  "pin_slot_index": null
}
```

## Migration

1. **Schema** — one Alembic migration: `Achievement.kind/family_slug/tier/target_value/progress_metric/sort_order`, `collection_slug` nullable, `UserAchievement.unlock_context`, `UserAchievement.notified_at`, `FeedPost.achievement_id`.
2. **Catalog seed** — rewrite `manage_seed_achievements.py` to upsert the v2 catalog (milestones, marathons, collections) keyed by `slug`; keep existing collection rows (same slugs) so current unlocks survive.
3. **Backfill unlocks** — new management command `manage_backfill_achievements.py`:
   - evaluates every user against the v2 catalog and inserts missing `UserAchievement` rows;
   - sets `notified_at = now()` on backfilled rows so **no retroactive Telegram spam**;
   - `--dry-run` supported.
4. **Cleanup** — delete `Achievement` rows whose slug matches removed stamp patterns (`director_first_*`, `country_first_*`, `first_rating_*`) if any were ever seeded; they were not, but guard anyway.
5. **Pins** — existing pins on collection achievements remain valid (slugs unchanged).

## Acceptance Criteria

- [ ] Catalog contains ~12–15 families with tiers; no `director_first_*` / `country_first_*` / `first_rating_*` anywhere.
- [ ] Rating a film that crosses a tier threshold creates exactly one `UserAchievement` and returns it in `newly_unlocked_achievements`.
- [ ] The user receives exactly one Telegram DM per unlock; retries and repeated evaluations do not duplicate it (`notified_at` guard).
- [ ] The in-app toast appears on the card create/update response that triggered the unlock.
- [ ] Locked achievements return `progress_current` / `progress_target`; UI shows «3/5» and a progress bar.
- [ ] Locked achievements with ≥80% progress sort above other locked achievements.
- [ ] Every achievement (all kinds) has `rarity_percent` and `rarity_tier` after the daily rarity task runs.
- [ ] Any unlocked achievement can be pinned; a 4th pin is rejected; pins of any kind appear on the public profile.
- [ ] `rarest_achievement` is present on own and public profile payloads and rendered.
- [ ] Sharing an unlocked achievement creates a feed post rendered by a dedicated feed card; sharing twice within 24h is rejected.
- [ ] `GET /api/users/{id}/achievements/compare` returns `shared` / `only_viewer` / `only_target`.
- [ ] Deleting ratings after unlock does not remove achievements or pins (sticky invariant).
- [ ] Backfill runs idempotently and sends no Telegram messages.
- [ ] `make backend-test` covers unlock evaluation, notification idempotency, progress, rarity tiers, pins, share, compare; `cd frontend && npm run lint && npm run build` clean.

## Constraints

- **One entry point for unlocks** — `EvaluateAchievementsService`; no ad-hoc `UserAchievement` inserts elsewhere.
- **Sticky unlocks** — no code path deletes `UserAchievement` on progress regression.
- **No Celery Beat in-repo** — document schedules in task module docstrings; ops configures external crontab (`docs/features/celery-redis-workers.md`).
- **Telegram errors never break the API** — follow `deliver_engagement_html_message` (swallow + log).
- **Service shape** — `@dataclass`, `build()`, single `execute()`, typed errors mapped in routes.
- **Docker-first** for migrations, pytest, Celery task tests (`make backend-test`).
- **Frontend** — `@telegram-apps/telegram-ui`, ESLint clean on touched files.
- **Do not overload `FeedPost.body`** for achievement posts — use a dedicated column + feed card variant.

## Key files (expected touchpoints)

| Layer | Path |
|---|---|
| Catalog model | `backend/src/models/achievement.py` |
| Unlock model | `backend/src/models/user_achievement.py` |
| Feed post | `backend/src/models/feed_post.py` |
| Unlock evaluation | `backend/src/services/achievements/evaluate_achievements.py` (new) |
| Metrics | `backend/src/services/achievements/metrics.py` (new) |
| Rarity | `backend/src/services/achievements/recalculate_achievement_rarity.py`, `rarity_math.py` |
| List / pins | `backend/src/services/achievements/list_user_achievements.py`, `set_user_achievement_pins.py`, `list_pinned_achievements.py` |
| Telegram | `backend/src/services/telegram/notify_achievement_unlocked.py` (new) |
| Tasks | `backend/src/tasks/achievement_notifications.py` (new), `backend/src/celery_app.py` |
| API | `backend/src/api/achievements/routes.py`, `schemas.py`; `backend/src/api/profile/schemas.py` |
| Card hooks | `backend/src/services/cards/create_user_card.py`, `update_user_card.py`, `delete_user_card.py` |
| Collection hook | `backend/src/services/collections/complete_collection.py` |
| Seed / backfill | `backend/src/manage_seed_achievements.py`, `backend/src/manage_backfill_achievements.py` (new) |
| Old stamps | `backend/src/const/passport_stamps.py`, `backend/src/services/gamification/compute_passport_stamps.py`, `compute_marathon_achievements.py` |
| Frontend API | `frontend/src/api/achievementsApi.ts`, `achievementsTypes.ts` |
| Frontend UI | `frontend/src/components/profile/AchievementsPanel.tsx`, `AchievementPinPicker.tsx`, `PublicProfilePinnedAchievements.tsx`, `AchievementUnlockToast.tsx` (new), `frontend/src/lib/achievementDisplay.ts` |
| Deep links | `backend/src/services/telegram/mini_app_link.py`, `frontend/src/lib/miniAppCardDeepLink.ts` |
| Docs | `docs/features/achievements-v2-unified.md` (closeout), update `docs/features/profile-gamification-stamps.md` |

## References

- **`achievements-rarity-profile-pins`** — v1 collection achievements, rarity, pins (`.cursor/features/achievements-rarity-profile-pins/feature.md`).
- **`profile-gamification-stamps`** — passport stamps + marathons being absorbed (`docs/features/profile-gamification-stamps.md`).
- **`collections-core`** — collection progress + completion hook (`.cursor/features/collections-core/feature.md`).
- **`engagement-telegram-notifications`** — Telegram DM delivery pattern (`.cursor/features/engagement-telegram-notifications/feature.md`).
- **`docs/features/celery-redis-workers.md`** — worker registration, external scheduling, no Beat.
- **`backend/src/services/telegram/notify_reaction_added.py`** — DM service pattern.
- **`backend/src/api/cards/routes.py`** — Celery enqueue-after-commit pattern.
