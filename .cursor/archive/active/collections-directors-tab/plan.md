# Plan — collections-directors-tab

See attached implementation plan. Execution notes:

1. Phase 0 lists approved after user edits (removed Little Drummer Girl and Cliff Booth follow-up).
2. Seed is **goose data migration** `20261221170000_seed_five_director_collections.sql` (JSON + `scripts/gen_director_collections_migration`).
3. `collection.kind` value: `director`.
4. New columns: `cover_url`, `director_kinopoisk_id`.
5. Ship: commit, push, `workflow_dispatch` Deploy, then prod seed + progress backfill.
