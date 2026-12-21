# BACKLOG — queued features (not HOT)

Agents: read [HOT.md](HOT.md) first. Open backlog items only when the user picks a slug or promotes it to `in_progress`.

**Promote to HOT:** copy or move `.cursor/archive/active/{slug}/` → `.cursor/active/{slug}/`, ensure `plan.md` + `progress.md`, add to HOT `in_progress` (drop oldest in_progress to backlog if at cap 2).

## Paused / epic (had `active/`, now under `archive/active/`)
| Slug | Notes |
|------|--------|
| `collections-core` | curated collections, rated-only progress |
| `film-award-badges` | Oscar badges on films |
| `achievements-rarity-profile-pins` | collection achievements, pins |
| `feed-created-sort` | sort by `completed_at` |
| `achievements-v2-unified` | mega-achievement system; **feature.md only** — create `active/` on promote |
| `friends-only-gatekeeping` | |
| `backend-go-api-parity` | Go rewrite parity |
| `backend-go-get-endpoints` | |
| `year-recap-go-profile-cli` | |

## Spec-only / future (feature.md in `.cursor/features/`)
Use `.cursor/features/<slug>/feature.md`; no `active/` until promoted. Grep `features/` only when user names a slug — never bulk-list 124 folders.

## Archived completed work
All other slugs: `.cursor/archive/active/<slug>/`. Product truth: `docs/features/<slug>.md` when it exists.
