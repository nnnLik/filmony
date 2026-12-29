# Progress: monthly-digest-only-phase2

**Status:** complete

## Artifacts

- [x] `feature.md`
- [x] `plan.md`
- [x] `progress.md`
- [x] `result.md`
- [x] `docs/features/monthly-digest-only-phase2.md`
- [x] action-log entry

## Work

- [x] DB: migration drop `weekly_controversy_state`; `make backend-schema-refresh`; sqlc regen
- [x] Backend: weekly digest API/worker/CLI/friends removed; weekly controversy removed; `wd*` → `/me/recap/latest`
- [x] Frontend: weekly digest + weekly controversy UI/routes removed
- [x] Docs: monthly-only feature/engineering/security/spec banners updated
- [x] Tests: `make backend-test`; frontend lint/build/test

## Verify / closeout

- [x] Grep checklist clean (exceptions documented in `result.md`)
- [x] Verification commands run; evidence in `result.md`
- [x] HOT skipped (in_progress cap); archive not touched
