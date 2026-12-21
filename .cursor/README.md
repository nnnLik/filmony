# .cursor Workflow

Backend checks run in **Docker** — `Makefile`, `docker-compose.yml`, [tech.md](tech.md). API/worker: Go (`apps/backend-go`).

## Session start (agents)
1. [HOT.md](HOT.md) — **only** hot slugs (≤2 in progress, 3 recent completed).
2. [BACKLOG.md](BACKLOG.md) — when user picks a queued epic.
3. [tech.md](tech.md) — when touching backend/tests/migrations.

**Do not:** glob `.cursor/active/`, all of `features/`, or `memory/logs/`. **Do not** read `archive/**` unless the user asks.

**Anti-pattern:** `@.cursor/active` or listing 49+ folders — destroys token savings.

## Product voice
User-facing product context: [../docs/product/vision.md](../docs/product/vision.md).

## Feature lifecycle
| Step | Artifact |
|------|----------|
| Request | `.cursor/features/<slug>/feature.md` |
| Plan | `.cursor/active/<slug>/plan.md` (templates under `active/templates/`) |
| Execute | `progress.md`; milestone/closeout → `memory/logs/` |
| Ship | `result.md`, `docs/features/<slug>.md`, update HOT, archive evicted `active/` |

Details: [rules/feature-delivery-workflow.mdc](rules/feature-delivery-workflow.mdc).

Archive a slug: `.cursor/scripts/archive-active-slug.sh <slug>`.

## Optional
- Multi-agent: [skills/feature-agent-pipeline/SKILL.md](skills/feature-agent-pipeline/SKILL.md), [agents/](agents/).
- Commits: [skills/git-commit-messages/SKILL.md](skills/git-commit-messages/SKILL.md) when user asks to commit.
- Feed post after prod ship: [skills/product-release-feed-post/SKILL.md](skills/product-release-feed-post/SKILL.md).

## Always-on rules (thin)
`feature-delivery-workflow`, `composer-token-economy` — plus **globs** for `apps/frontend/**` and `apps/backend-go/**` when editing those trees.
