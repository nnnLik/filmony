# Result — colon-shortcode-markup

Status: **complete** (2026-12-12)

## Implemented

- Single format: `:shortcode:` reactions and `||spoiler||` only on read/write.
- Legacy `⟦r{id}⟧` / `[[r{id}]]` / `⟦S⟧…⟦/S⟧` rejected on API write paths.
- `manage_migrate_legacy_markup.py` with `--dry-run` / `--apply` for stored text backfill.
- Frontend parsers and edit-mode legacy expand removed.

## Verification

- `make backend-test-one target=src/tests/unit/services/text/test_stored_markup.py`
- `make backend-test-one target=src/tests/unit/services/test_reaction_shortcodes.py`
- `make backend-test-one target=src/tests/unit/services/test_spoiler_tokens.py`
- `make backend-test-one target=src/tests/unit/services/cards/test_comment_reaction_tokens.py`
- `make backend-test-one target=src/tests/unit/services/feed_posts/test_validate_feed_post_body.py`
- `cd frontend && npm run test -- --run src/lib/__tests__/commentReactionTokens.test.ts src/lib/__tests__/spoilerTokens.test.ts`

## Prod prep

- Pre-deploy SQL legacy row counts (homelab, LIKE match): card_comment 120, feed_post_comment 40, feed_post 57, user_card 100, taste_quiz_session_card 33.
- After deploy: `ssh homelab 'cd /opt/filmony && docker compose exec -T -w /opt/app backend python src/manage_migrate_legacy_markup.py --dry-run'` then `--apply`.
