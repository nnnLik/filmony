# Backend: sqlc hybrid policy and migration

## Summary

Postgres access is standardized on **sqlc** (`apps/backend-go/db/queries/`) with documented exceptions for dynamic SQL. Most product domains were migrated from inline `pgxpool` strings to generated `*db.Queries` methods (December 2026).

## Docs

- Policy: [`docs/engineering/backend-sql-queries.md`](../engineering/backend-sql-queries.md)
- Cursor rule: [`.cursor/rules/backend-sql-queries.mdc`](../../.cursor/rules/backend-sql-queries.mdc)
- Query inventory: [`apps/backend-go/db/queries/README.md`](../../apps/backend-go/db/queries/README.md)

## Exceptions (inline SQL allowed)

- Profile stats / heatmap analytics
- Dynamic list filters (`profile/list_cards`)
- Keyset pagination branches in catalog and people film lists
- Personal feed merge cursor in `cards/feed.go`
- `reactions/syncrustfs` bulk sync

## Regenerate

`make backend-sqlc` (Linux/CI). On macOS if host sqlc fails: `docker run --rm -v "$PWD/apps/backend-go:/src" -w /src sqlc/sqlc:1.28.0 generate`.
