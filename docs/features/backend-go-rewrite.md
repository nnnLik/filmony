# Backend rewrite on Go

Canonical design: **[`docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md`](../superpowers/specs/2026-12-11-backend-go-rewrite-design.md)**.

## Summary

- **Go** with **sqlc + pgx** (no ORM), feature-oriented packages, HTTP under `internal/transport/http` (not `httpx`).
- **Postgres:** one-time `schema.sql` freeze; forward migrations in Go repo only.
- **Remove** after data migration: legacy reaction tokens `⟦r{id}⟧` / `[[r{id}]]` (canonical `:shortcode:` only).
- **Remove completely:** watch parties, watch sessions, in-app/film **playback**, «Смотреть» UI, related API and Celery tasks.
- **Keep:** watchlist, evening-for-two / overlap (watchlist-only), card `watch_note` text.
- **Cron:** Linux crontab → `docker exec … filmony-cli …`; retire Celery worker; port `manage_*.py` to CLI as needed.
- **Frontend** must ship together with playback removal and `⟦r⟧` parser removal.

## Order of work

1. **Phase A** — `manage_backfill_legacy_reaction_tokens` (dry-run → prod) → strip legacy parsers (BE + FE).
2. **Phase B** — drop watch stack (BE + FE + DB migration) → update prod cron (drop watch-party job).
3. **Phase C** — implement Go API/worker/CLI against frozen schema without removed domains.
4. **Cutover** — maintenance window; decommission Python backend and Celery.

## Verification

```bash
make backend-test
cd frontend && npm run lint && npm run build && npm run test
# After Go exists:
# make backend-go-test
```