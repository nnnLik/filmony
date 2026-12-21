# Plan — collections-directors-tab

See attached implementation plan. Execution notes:

1. Phase 0 lists approved after user edits (removed Little Drummer Girl and Cliff Booth follow-up).
2. Seed is **Go CLI** (`filmony-cli collections seed-directors`), not archived Python ops.
3. `collection.kind` value: `director`.
4. New columns: `cover_url`, `director_kinopoisk_id`.
5. Ship: commit, push, `workflow_dispatch` Deploy, then prod seed + progress backfill.
