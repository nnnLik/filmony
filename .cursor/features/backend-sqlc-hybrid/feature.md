# backend-sqlc-hybrid

## Scope

Document and enforce hybrid Postgres access (sqlc default, inline exceptions). Incrementally migrate legacy inline SQL from the Go port into `db/queries/`.

## Acceptance

- [x] Engineering doc + Cursor rule (`backend-sql-queries.mdc`)
- [x] `db/queries/README.md` tracks per-domain migration
- [ ] Remaining domains migrated on touch; no SQL in transport
- [ ] `make backend-test` green after migration batches

## Out of scope (keep inline)

- Dynamic SQL (`profile/stats.go`, search filters, etc.)
- `tests/integration/support` seeds (may reuse sqlc over time)
- `internal/reactions/syncrustfs` bulk sync
