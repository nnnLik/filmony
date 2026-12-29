# BACKLOG — queued features (not HOT)

Agents: read [HOT.md](HOT.md) first. Open backlog items only when the user picks a slug or promotes it to `in_progress`.

**Promote to HOT:** copy or move `.cursor/archive/active/{slug}/` → `.cursor/active/{slug}/`, ensure `plan.md` + `progress.md`, add to HOT `in_progress` (drop oldest in_progress to backlog if at cap 2).

## Paused / epic (had `active/`, now under `archive/active/`)
| Slug | Notes |
|------|--------|
| `film-award-badges` | Oscar badges on films |

## Removal / deprecation
| Slug | Notes |
|------|--------|
| `remove-achievements-gamification` | **Удалить всё achievement/gamification** (API, БД, UI, worker, docs). Spec: `.cursor/features/remove-achievements-gamification/feature.md` |

## Performance & optimization (tech backlog)

Подробные задачи с DoD: **[BACKLOG-optimization.md](BACKLOG-optimization.md)**.

## Shipped / cancelled (not queued)

| Slug | Note |
|------|------|
| `friends-only-gatekeeping` | Gate + mutual friends |
| `feed-created-sort` | Sort by `completed_at` |
| `collections-core` | Collections in prod (slices); epic retired — not tracked |
| `feed-freshness-audio-news` | Feed SSE scroll-top refetch, card vibe audio prefix + UI, `exclude_news` toggle. Docs: `docs/features/feed-freshness-audio-news.md` |
| `profile-feed-ui-trim` | Profile/feed UI trim: no bio (UI/API/DB), no own-profile invite CTA, no feed tab subtitles, no evening/overlap blocks on «Позже». Docs: `docs/features/profile-feed-ui-trim.md` |
| `remove-taste-quiz` | Full removal of taste quiz (UI, API, worker, 4 DB tables, `startapp=tq…`). Taste match / taste peers kept. Docs: `docs/features/remove-taste-quiz.md` |
| `remove-collection-pins` | Profile collection pinning removed (tab, pin API, `user_collection_pin`, `is_pinned` in collection summaries). Catalog/progress/achievement pins kept. Docs: `docs/features/remove-collection-pins.md` |

**Python → Go:** cutover **завершён**, отдельные slug’и (`backend-go-rewrite`, `backend-go-get-endpoints`, parity и т.д.) **не ведём** — API = `apps/backend-go` only.

## In flight (backend-first)
| Slug | Notes |
|------|--------|
| `profile-heatmap-stats-regroup` | Paused / in-flight. Dropped from HOT `in_progress` on 2026-12-29T021800Z to free a slot for `profile-foundation` (was oldest in_progress since 2026-08-15). Heatmap on profile; stats sub-tabs Обзор / Вкус / Сообщество. `.cursor/active/profile-heatmap-stats-regroup/` kept on disk (not archived). Spec: `.cursor/features/profile-heatmap-stats-regroup/feature.md` |
| `discovery-ui-refresh` | UX «сейчас→после» — **implemented** (backend + frontend in tree); **quality gate green** (2026-12-27); merge pending user commit. Docs: `docs/features/discovery-ui-refresh.md`, plan: `.cursor/active/discovery-ui-refresh/plan.md`. HOT not updated (in_progress cap). |
| `remove-watch-parties-playback` | Dropped from HOT `in_progress` on 2026-12-29T084000Z to free a slot for `monthly-recap-upgrade`. `.cursor/active/remove-watch-parties-playback/` kept on disk. Spec: `.cursor/features/remove-watch-parties-playback/feature.md` |

## Spec-only / future (feature.md in `.cursor/features/`)

Grep `features/` only when the user names a slug.

| Slug | Notes |
|------|--------|
| `monthly-recap-upgrade` | Shipped 2026-12-29. Docs: `docs/features/monthly-recap-upgrade.md`. |

## Archived completed work
`.cursor/archive/active/<slug>/`. Product truth: `docs/features/<slug>.md` when it exists.
