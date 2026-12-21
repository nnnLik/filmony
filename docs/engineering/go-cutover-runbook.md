# Go backend cutover runbook

> **Status (2026):** cutover **done** — prod runs Go (`filmony-api` / `filmony-worker`). This doc is **historical** for rollback reference only.

Prod image: `ghcr.io/<repo>/backend:$GITHUB_SHA` (CI Backend **image** job after green tests) and `:latest`. Deploy workflow pulls by `BACKEND_IMAGE_TAG` (default commit SHA) — no rebuild unless **rebuild_backend_image** is checked.

## Before the window

- Go API image from `apps/backend-go` (merged to default branch).
- Alembic is at head on production (including watch-party drop).
- `backend-go/db/schema.sql` matches that head.
- Crontab draft uses `filmony-cli` (see `docs/engineering/prod-cron-filmony.md`).

## Window

1. Stop `filmony-backend` and `filmony-celery-worker`.
2. Pull the Go image (same tag `backend:latest`, built from `backend-go/Dockerfile`).
3. Start API with container name and network alias `filmony-backend`, `PORT=6949`, command `filmony-api`.
4. Start `filmony-worker` with command `filmony-worker`.
5. `docker exec filmony-backend filmony-cli migrate up` for any SQL under `backend-go/db/migrations`.
6. Smoke: `/health/ready`, Telegram login, `GET /api/me/bootstrap`, create a card, global feed, SSE `/api/feed/global/events`.
7. Replace crontab celery lines with `filmony-cli`.
8. Deploy the existing frontend static build (API origin unchanged).

## Rollback

Retag or pull the previous Python image digest and start the old compose. Do not apply destructive goose SQL in the same window.

## Still Python-shaped until write parity is finished

Several POST routes answer `501` (catalog resolve, taste-quiz writes, card share, achievement share, uploads). Do not cut over production until those return the same status codes as FastAPI. Digest and monthly recap GET handlers may call a Python bridge when `DIGEST_RECAP_PYTHON` is set; native builders replace that before cutover.
