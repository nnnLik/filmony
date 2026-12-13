# Year recap — Go profile merge + precompute CLI

See [year-recap.md](./year-recap.md) for product behavior.

## Fix (2026-12)

Go API again merges persisted year recaps into `GET /api/users/{id}/cards` (recent sort, no extra filters), matching the removed Python `map_library_to_list_items` behavior.

## CLI

```bash
filmony-cli year-recap precompute --year 2026 [--force] [--dry-run] [--limit N] [--telegram-user-id ID] [--sleep SEC]
```

Replaces `manage_precompute_year_recaps.py` from the legacy Python backend.