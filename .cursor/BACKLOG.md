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

**Python → Go:** cutover **завершён**, отдельные slug’и (`backend-go-rewrite`, `backend-go-get-endpoints`, parity и т.д.) **не ведём** — API = `apps/backend-go` only.

## Spec-only / future (feature.md in `.cursor/features/`)
Grep `features/` only when the user names a slug.

## Archived completed work
`.cursor/archive/active/<slug>/`. Product truth: `docs/features/<slug>.md` when it exists.
