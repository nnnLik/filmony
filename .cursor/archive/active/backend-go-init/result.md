# Result — backend-go-init

**Status:** `in_progress` (scaffold only; Phase C domains not started)

## Implemented

- Full `backend-go/` tree: `cmd/filmony-{api,worker,cli}`, `internal/platform`, `internal/transport/http`, placeholder `internal/{feed,card,catalog,auth}`.
- sqlc + goose stubs (`db/schema.sql`, `db/queries/health.sql`, `db/migrations/`).
- Multi-binary Dockerfile; `docker-compose.go.yml`; root Makefile targets; `backend-go/README.md`.

## Changed / added paths

See file list from `find backend-go docker-compose.go.yml` and Makefile diff.

## Verification

| Check | Result |
|-------|--------|
| `cd backend-go && go build ./...` | pass |

## Limitations / next

- `schema.sql` is placeholder until Alembic freeze.
- CLI subcommands are stubs; cron wiring on cutover.
- Regenerate sqlc in CI/Linux after DDL changes.
- Phase A/B Python cleanup and Go domain ports per rewrite spec.

## Docs

- `docs/features/backend-go-init.md`
