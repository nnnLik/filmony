# Progress — backend-go-init

## 2026-12-11

- Created `backend-go/` scaffold (api, worker, cli, platform, transport, feature `doc.go` packages).
- Added `docker-compose.go.yml` with `go` profile; root Makefile `backend-go-*` targets.
- Committed hand-generated sqlc output (`internal/platform/db`) — host `sqlc` compile failed on macOS SDK; regenerate in Linux/CI via `make backend-go-sqlc`.

### Verification

```text
$ cd backend-go && go build ./...
(exit 0, no output)
```

## 2026-12-11 — TDD harness + search

- `tests/integration/` with `//go:build integration`, pytest schema bootstrap (`PYTEST_DB_SCHEMA=pytest_go`).
- `make backend-go-test-integration` (needs `DATABASE_TEST_URL`, Docker).
- Ported GET search + integration tests (auth, short query).
- `backend/src/bootstrap_pytest_schema.py` for schema reset.

## 2026-12-11 — GET endpoints

- Dumped `backend-go/db/schema.sql` from homelab Postgres (pg_dump v18).
- HTTP surface aligned with Python: `/health`, `/health/ready`, `/api/*` (not `/api/v1/ready`).
- Убран legacy reverse proxy (не целевой подход).
- Нативные GET: hello, me, streak, developer-mode, feature-flags, reactions catalog/actors (+ health).
- Неперенесённые GET → 501 до портирования `services/*`.
- Retired GET: watch-parties, film playback → 404.
- Inventory: `get-endpoints-inventory.md`.

### Verification

```text
$ cd backend-go && go test ./...
ok   internal/transport/http/api
```

## 2026-12-11 — directors + weekly-controversy (partial)

- GET `/api/directors/{kinopoisk_id}` и `/films` (summary, pagination, 404/422) — `internal/directors/summary.go`, `films.go`.
- GET `/api/me/weekly-controversy` — read `weekly_controversy_state` + пустой круг без подписок; полный `ComputeWeeklyControversy` — TODO.
- Интеграционные тесты: `get_directors_test.go`, `get_controversy_test.go`.
- Схема тестов переименована в `pytest_go_int`; bootstrap пропускает `DROP` при пустой схеме.

### Verification

```text
$ cd backend-go && go build ./...
(ok)

$ make backend-go-test-integration
(заблокировано зомби-сессиями pid 785/811 на filmony_test — см. get-endpoints-inventory.md)
```
