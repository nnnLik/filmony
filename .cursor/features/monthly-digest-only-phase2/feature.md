# Monthly-only personal digest (Phase 2)

## Scope

- **Weekly personal digest — remove end-to-end:** HTTP routes and handlers for weekly recap/digest; in-app weekly UI; `filmony-cli personal-digest weekly` (no deprecation stub); Asynq worker type `tasks.personal_digest.send_weekly_personal_digests` and `RunWeeklyBatch`; weekly builder/services; friends/notification paths tied to weekly personal digest.
- **Deep links:** Retire `wd*` weekly-digest links; redirect or map to `/me/recap/latest` (monthly recap).
- **Weekly controversy — remove end-to-end:** Public/API and UI for weekly controversy; `controversy` package surface used only for weekly controversy; drop DB table `weekly_controversy_state` via migration.
- **Tooling:** Regenerate sqlc after schema change; grep-driven cleanup checklist.
- **Docs:** `docs/` and engineering references state monthly-only scheduled digests and monthly recap UX; no active weekly digest or weekly-controversy product surface.

## Out of scope

- Monthly digest/recap **content** redesign, v2 UX, or new Telegram rich templates.
- New notification preference model or channels beyond removing weekly-specific paths.
- Homelab cron changes (Phase 1 already monthly-only schedule).

## Acceptance criteria (from implementation plan)

- No weekly personal-digest API routes or handlers remain; monthly recap/digest APIs unchanged and working.
- No in-app weekly personal digest or weekly-controversy screens or deep links (except redirects from legacy `wd*` to `/me/recap/latest`).
- `filmony-cli personal-digest weekly` subcommand removed; `personal-digest monthly` unchanged.
- No Asynq registration or worker code for weekly personal digest batch.
- `weekly_controversy_state` dropped in migration; controversy code paths for weekly removed.
- Project docs describe monthly-only behavior for digests and controversy.
- Backend unit/integration tests pass (`make backend-test`); frontend tests/build as applicable.
