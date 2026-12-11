# Goose migrations (forward-only)

After `db/schema.sql` is frozen at cutover, all DDL changes go here as numbered SQL files.

Example workflow (once goose is wired in CI/deploy):

```bash
goose -dir db/migrations postgres "$DATABASE_URL" up
```

Do not port Alembic history into this folder; baseline is the frozen `schema.sql` snapshot.