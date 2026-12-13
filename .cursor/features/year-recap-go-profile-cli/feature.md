# Year recap Go profile + CLI

## Scope
- Restore year recap virtual cards in profile `GET /users/{id}/cards` after backend-go migration (parity with Python `merge_year_recaps_into_recent_page`).
- Fix `PATCH /me/year-recap/{year}/visibility` to update `is_hidden` from `{hidden}`.
- Add `filmony-cli year-recap precompute` equivalent to `manage_precompute_year_recaps.py`.

## Acceptance
- Profile rated grid shows recap tile when snapshot exists with `library_listed_at`, user eligible, and filters allow merge.
- `year_recaps_only=true` returns recap virtual cards only.
- CLI supports `--year`, `--dry-run`, `--limit`, `--force`, `--telegram-user-id`, `--sleep`.
- Integration test covers profile cards merge.