# Goose migrations (forward-only)

## Day-to-day (default)

1. **New DDL** → add one file `db/migrations/YYYYMMDDHHMMSS_short_slug.sql` (`-- +goose Up` / Down).
2. **Prod / dev:** `filmony-cli migrate up`.
3. **Tests / CI:** bootstrap applies `db/schema.sql`, then `migrate up` (seed files `*_seed_*` are skipped in test bootstrap — see `INTEGRATION_SKIP_SEED_MIGRATIONS`).

You do **not** re-dump `schema.sql` after every migration.

## `schema.sql`

- Frozen **baseline dump** for empty Postgres, **sqlc** (`sqlc.yaml`), and fast integration bootstrap.
- Update when you **squash** (rare) or need sqlc to see new tables/columns: `make backend-schema-refresh` (host + homelab Postgres). That rewrites `schema.sql`, `integration-bootstrap.stamp`, and `schema-baseline.manifest`.
- If you only add a migration, keep `schema.sql` as-is unless you extend sqlc queries against new shapes (then refresh or hand-edit the dump).

## Seeds

Data migrations (`*_seed_*`) run in **prod** via `migrate up`. They are **not** executed in integration bootstrap (marked applied only) — tests insert their own fixtures.
