# Plan — backend-go-init

1. Read rewrite design spec; align folder tree with `cmd/` + `internal/` + `db/`.
2. Add `go.mod` (`github.com/filmony/filmony/backend-go`), platform + transport packages.
3. Implement chi HTTP server: `/health`, `/api/v1/ready` (postgres ping when `DATABASE_URL` set).
4. Add Asynq worker stub (`filmony:ping`) and cobra CLI stubs.
5. Add `db/schema.sql`, `db/queries/health.sql`, `sqlc.yaml`, committed sqlc output under `internal/platform/db`.
6. Dockerfile (three binaries), `docker-compose.go.yml`, Makefile targets, README.
7. Verify `go build ./...`; document in `progress.md` / `result.md`.
