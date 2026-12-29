# Feature Result

## Feature
- Slug: `monthly-recap-upgrade`
- Final status: done

## Implemented
- Module registry with seed, 8-slide cap, family cap, one surprise
- Cover without year headline; one Share button copies the public link
- Rhythm, compare, against-crowd, surprise, finale question and 3-line postcard
- Backend fields for previous month, monthly contrast, return and record
- Shared rating contrast helper used by profile stats

## Changed Files
- `apps/frontend/src/lib/monthlyRecapModules.ts` — registry and selection
- `apps/frontend/src/components/monthlyRecap/*` — new slides and share
- `apps/backend-go/internal/monthlyrecap/*` — new payload fields
- `apps/backend-go/internal/ratingcontrast/` — reusable contrast compute
- `docs/features/monthly-recap-upgrade.md` — shipped behavior

## Verification
- `cd apps/frontend && npm run lint` — pass (unrelated FeedVirtualizedList warning)
- `npm run build` after isolating unrelated untracked view-transition test — pass
- `npx vitest run` excluding that unrelated test — 245 passed
- `make backend-lint` — 0 issues
- `make backend-test` — unit 88 + integration 124
- Browser: `/me/recap/2026/11` cover, volume, rhythm, compare, top, taste, people, finale; Share copies link

## Automated tests (backend)
- `tests/unit/ratingcontrast/contrast_test.go`
- `tests/integration/get_monthly_recap_upgrade_test.go`
- Existing monthly recap integration tests still pass
- Ran with `make backend-test`

## Known Limitations
- Against-crowd can drop when the 8-slide cap is full
- Public recap remains visible by default
- PNG share is no longer the primary button

## Next Steps
- Optional: restore image share as a secondary action
- Optional: visibility default change if product wants opt-in public links
