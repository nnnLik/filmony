# Implementation Plan

## Feature
- Slug: `monthly-recap-upgrade`
- Source spec: `.cursor/features/monthly-recap-upgrade/feature.md`

## Goal
- Monthly recap stays short and deterministic: core slides always, other slides as data modules, at most one rare surprise.

## Assumptions
- Owner handed off the idea; decisions locked in feature.md.
- Navigation already exists.
- Default visibility stays opt-out.
- History queries run on recap build for one user.

## Step-by-Step Plan
1. Phase 0–1: share button copies link; cover without year emphasis; navigation regression.
2. Phase 2: module registry with seed, cap 8, family cap 2.
3. Phase 3: weekday rhythm from `activity_days`.
4. Phase 4–5–8: backend fields for previous month, monthly contrast, return/record.
5. Phase 6–7–9: copy module, one surprise, finale question and 3-line postcard.
6. Tests, lint, build, docs, closeout.

## Files Expected To Change
- `apps/frontend/src/lib/monthlyRecap*.ts`
- `apps/frontend/src/components/monthlyRecap/*`
- `apps/frontend/src/lib/copy/monthlyRecap.ts`
- `apps/backend-go/internal/monthlyrecap/*`
- `apps/backend-go/internal/ratingcontrast/*`
- `apps/backend-go/internal/profile/rating_contrast.go`
- `apps/backend-go/db/queries/monthlyrecap.sql`

## Verification Plan
- `cd apps/frontend && npm run lint && npm run build && npm run test`
- `make backend-sqlc` after query changes
- `make backend-test` in Docker
- Manual/browser check of owner recap deck

## Risks And Mitigations
- Registry changes current deck composition.
  - Mitigation: keep core + existing optional slides; cap only when new modules overflow.
- History queries on every recap open.
  - Mitigation: two per-user queries; revisit precompute if slow.
