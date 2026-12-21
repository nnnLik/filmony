# Closeout — cursor agent context refactor

- **Timestamp:** 2026-12-21T041500Z
- **Feature slug:** `cursor-agent-context-refactor` (meta; no product feature)
- **Action type:** docs
- **Summary:** HOT capped at 2 in_progress + 3 recent_completed; BACKLOG for queue; 43 stale `active/` folders moved to `archive/active/`; rules slimmed (globs for FE/BE; git-commit and feed-post off alwaysApply); legacy Python rules archived; plans/openapi relocated.

## Files
- `.cursor/HOT.md`, `.cursor/BACKLOG.md`, `.cursor/README.md`
- `.cursor/rules/feature-delivery-workflow.mdc`, `git-commit-messages.mdc`, `product-release-feed-post.mdc`, `frontend-react-telegram-ui-standards.mdc`, `backend-go-standards.mdc`, `backend-unit-integration-tests.mdc`
- `.cursor/scripts/archive-active-slug.sh`
- `.cursor/archive/active/*` (moved from `.cursor/active/`)
- `docs/product/vision.md` (from former `user-story.md`)
- `docs/api/fixtures/openapi-*.json`

## Verification
- `ls .cursor/active` — 5 feature dirs + `templates`
- `test -x .cursor/scripts/archive-active-slug.sh`
