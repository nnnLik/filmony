# Backend SQL: sqlc and inline hybrid

Filmony API (`apps/backend-go`) uses **PostgreSQL** via **pgx** and **sqlc**. This document is the engineering source of truth for where SQL lives and how we migrate legacy inline queries.

## Layout

| Path | Role |
|------|------|
| `db/schema.sql` | Schema snapshot for sqlc type-checking |
| `db/queries/*.sql` | Hand-written SQL; one file per domain (or subdomain) |
| `internal/platform/db/` | Generated `Queries` (do not edit) |
| `internal/platform/postgres/` | `Pool` = `pgxpool.Pool` + `*db.Queries` |
| `internal/<domain>/` | Use cases; call sqlc, map to DTOs |

Generate code: **`make backend-sqlc`** (see root `Makefile`).

## Decision matrix

| Situation | Use |
|-----------|-----|
| Fixed `SELECT`/`INSERT`/`UPDATE`/`DELETE`, reused or stable contract | **sqlc** in `db/queries/` |
| Same query used in multiple packages | **sqlc** (single definition) |
| Transaction with several steps | `queries.WithTx(tx)` or `db.New(tx)` |
| Optional filters, dynamic `ORDER BY`, built SQL in Go | **Inline** in domain (document why in PR if non-obvious) |
| Large export + aggregation in Go over one query | **Inline** OK; consider materialized/read model later |
| Health / ping | sqlc (`health.sql`) |

## sqlc conventions

```sql
-- name: GetTasteQuizSession :one
SELECT id, guesser_user_id, owner_user_id, status, round_points, started_at, finished_at
FROM taste_quiz_session
WHERE id = $1;
```

- **`:one`** — `QueryRow`, sqlc returns struct + `err`
- **`:many`** — slice of rows
- **`:exec`** — `Exec`, no row struct (or `:execrows` if needed)
- Name files: `snake_case` matching domain (`taste_quiz.sql`, `watchlist.sql`)
- Align column lists with `db/schema.sql`; CI/local compile fails on drift

## Calling from domain code

```go
func GetSession(ctx context.Context, q *db.Queries, guesserID, sessionID uuid.UUID) (SessionResponse, error) {
    row, err := q.GetTasteQuizSession(ctx, sessionID)
    // map row → SessionResponse, enforce guesserID == row.GuesserUserID
}
```

Handlers receive `*postgres.Pool` from wiring and pass `pool.Queries` (or the pool when a transaction starts on `pool.Pool`).

## What we do not do

- **ORM** — not used
- **`go:embed` SQL files** without sqlc — not standard here
- **SQL in HTTP handlers** — forbidden
- **Migrating every inline query in one PR** — incremental by domain/touch

## Incremental migration status

Most domains were migrated (2026-12-21); see **`apps/backend-go/db/queries/README.md`** for per-file status.

**Still inline (allowed):** cursor pagination in catalog/genre/director/actor/franchise/collection list endpoints; `profile/stats.go`, `profile/heatmap.go`, `profile/list_cards.go` dynamic filters; `cards/feed.go` merged personal feed cursor; `reactions/syncrustfs`.

When editing a package, move any remaining static statements to sqlc in the same PR.

## Related

- [Project structure and style](./project-structure-and-style.md) §3.3
- [`.cursor/rules/backend-sql-queries.mdc`](../../.cursor/rules/backend-sql-queries.mdc)
- [Backend Go standards](../../.cursor/rules/backend-go-standards.mdc)
