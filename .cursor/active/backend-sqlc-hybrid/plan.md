# Plan: backend-sqlc-hybrid

1. Publish policy: `docs/engineering/backend-sql-queries.md`, `.cursor/rules/backend-sql-queries.mdc`, cross-links in standards.
2. Batch migrate static SQL by domain package → `db/queries/<domain>.sql` → `make backend-sqlc` (Docker on macOS).
3. Switch domains to `*db.Queries`; handlers pass `d.DB.Queries` or `db.New(pool)` in transactions.
4. Update `db/queries/README.md` after each batch.
5. Verify: `make backend-build`, then `make backend-test-integration` on migrated surfaces.
6. Closeout: `result.md`, `docs/features/backend-sqlc-hybrid.md`, action-log milestone.
