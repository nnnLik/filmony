# backend-go-init

## Scope

Bootstrap `backend-go/` per [backend-go rewrite design](../../docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md): module layout, minimal API/worker/CLI, sqlc/goose stubs, Docker/compose, Makefile targets.

## Acceptance criteria

- [x] `go build ./...` in `backend-go/`
- [x] `GET /health`, `GET /api/v1/ready` on filmony-api
- [x] Worker Asynq stub with ping task type
- [x] CLI `version`, `personal-digest` stubs
- [x] `docker-compose.go.yml` optional profile `go`
- [x] Root Makefile `backend-go-*` targets
- [ ] Domain ports (Phase C) — out of scope for init

## Status

`in_progress` — scaffold landed; schema freeze and domain code follow later.