# Plan: monthly-digest-only-phase2

## 1. Database

- Migration: `DROP TABLE` (or equivalent) `weekly_controversy_state`; remove any FK/indexes only used by weekly controversy.
- Run sqlc generate; fix compile errors from removed queries/models.

## 2. Backend cuts

- Delete weekly personal digest HTTP routes, handlers, services (`RunWeeklyBatch`, weekly builder, related DAOs).
- Remove Asynq task type `tasks.personal_digest.send_weekly_personal_digests` and worker handler.
- Remove `filmony-cli personal-digest weekly` cobra command and tests.
- Remove weekly-controversy API handlers, services, and `controversy` package code scoped to weekly only.
- Friends/notifications: remove weekly-digest-specific triggers or templates.
- Deep links: implement `wd*` → `/me/recap/latest` redirect (router or link resolver).

## 3. Frontend cuts

- Remove weekly personal digest pages, routes, and nav entry points.
- Remove weekly-controversy UI and routes.
- Update any links that pointed at weekly flows to monthly recap (`/me/recap/latest` or existing monthly routes).

## 4. Docs

- Update `docs/features/*`, engineering cron/digest docs, and CLI docs: monthly-only; note weekly/controversy removal.
- Ship `docs/features/monthly-digest-only-phase2.md` at closeout (not in this planning step).

## 5. Grep checklist (zero unexpected hits)

- `send_weekly_personal_digests`, `RunWeeklyBatch`, `personal-digest weekly`, `weekly_controversy`, `weekly_controversy_state`
- Route patterns: `week`, `weekly` under personal digest/recap/controversy (triage false positives)
- `wd` deep-link prefixes tied to weekly digest

## 6. Verification

- `make backend-test`
- Frontend: `make`/`npm` test or build target per `.cursor/tech.md`
- Manual smoke: monthly recap/digest API + `/me/recap/latest`; legacy `wd*` URL lands on monthly recap
- Confirm migration applies cleanly in Docker dev DB
