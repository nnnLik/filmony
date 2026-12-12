# Colon-shortcode markup

Readable `:shortcode:` reaction tokens and Discord-style `||spoiler||` blocks in comments, feed post bodies, and watch notes. Complete catalog shortcodes render as reaction images immediately; incomplete or unknown names stay as plain text. **Only** `:shortcode:` and `||…||` are accepted on read and write; legacy `⟦r{id}⟧` / `[[r{id}]]` / `⟦S⟧…⟦/S⟧` are rejected on write and rewritten in stored text via a one-time migration.

## `:shortcode:` syntax

- Form: `:shortcode:` using the catalog shortcode (no spaces). Pattern: `:([a-z][a-z0-9_+-]{0,31}):`.
- A complete **known** shortcode is a reaction: published view and composer overlay show the catalog image.
- Incomplete or broken tokens stay readable text so the user can finish or fix them (for example `:gas` after deleting a letter).
- Unknown `:foo:` stays literal text. It is **not** a validation error (HTTP 200 on write).
- `10:30` and similar clock-like colons are not treated as a shortcode query (the character before `:` is alphanumeric).

Example stored text:

```
вау :gasp: класс
```

## Spoilers (`||text||`)

Text is stored as a plain string with inline markers (same family as reactions and `@mention`):

```
||скрытый текст||
```

- Backend checks balance, forbids nesting, and rejects empty inner text after strip.
- Only `||…||` spoiler blocks are supported.
- Published view uses `SpoilerRevealBlock` (hidden until tap).
- Composer / draft overlay shows markers and inner text as visible characters — spoilers are not hidden while editing.

## Edit vs published

| Surface | Composer / draft overlay (`annotateCharRanges`) | Published render |
| --- | --- | --- |
| Known `:shortcode:` | Reaction image immediately | Reaction image |
| Incomplete / unknown `:name:` | Readable text | Readable text |
| `||inner||` | `||` markers + inner text visible | `SpoilerRevealBlock` |
Tokens are not atomic: backspace deletes by letter so a shortcode can be repaired.

## DB migration (legacy rows)

Run inside the backend container:

```bash
docker compose exec -w /opt/app backend python src/manage_migrate_legacy_markup.py --dry-run
docker compose exec -w /opt/app backend python src/manage_migrate_legacy_markup.py --apply
```

Prod (homelab): same commands via `ssh homelab 'cd /opt/filmony && docker compose exec -T -w /opt/app backend python src/manage_migrate_legacy_markup.py --dry-run'`.

Touches: `card_comment.text`, `feed_post_comment.text`, `feed_post.body`, `user_card.watch_note`, `taste_quiz_session_card.snapshot_watch_note`. Rows with unknown legacy reaction ids are skipped and logged.

## Catalog `shortcode` field

- `ReactionType.shortcode` is unique, not null, derived from `asset_key` (basename without extension, strip leading `digits-`, keep `[a-z0-9_+-]`, must start with a letter). Collisions: `{stem}-{category_slug}`, then `{stem}-{id}`.
- `GET /api/reactions/catalog` exposes `shortcode` on each item (`ReactionCatalogItem` / `ReactionCatalogItemResponse`).
- Frontend picker insert uses `reactionTokenForInsert(id, shortcode)` → `:shortcode:` when the name is present.

## Canonicalize on write

Write path rejects legacy reaction/spoiler markers (`LegacyMarkupNotAllowedError`). When the body contains `:`, validators load known shortcodes and normalize known `:name:` tokens; unknown `:foo:` stays literal. `validate_spoiler_tokens` accepts balanced `||inner||` only.
- Mentions `⟦@slug⟧` and card-refs `⟦c{id}⟧` are unchanged.

Applies to comments, feed post bodies, and watch notes (card create/update, planned cards, watchlist create/update).

## Surfaces

- Card and feed-post **comments** (`CommentComposeBar`, `CommentThreadSection`, `CommentListItem`, `EngagementCommentsRow`, feed inline drafts).
- **Feed post body** (`FeedComposeSheet` compose, `FeedPostCard` body edit).
- **Watch notes** (`CardFormFields`; backend card and watchlist services).

Shared UI path: `CommentDraftMirrorField` + `CommentBodyWithReactionTokens`.

## Autocomplete

After a standalone `:` with no space (Discord-like), `parseActiveShortcodeQuery` opens a catalog filter:

- Prefix matches first, then substring; cap 24.
- Arrow / Enter insert `:shortcode:` (`useReactionShortcodePicker` + `ReactionShortcodeSuggestPortal`).
- Closing an already complete `:gasp:` does not reopen the picker; `10:30` / `hello:` are rejected.
- Mention picker wins keydown when both are open.
- Toolbar EyeOff inserts `||спойлер||` (placeholder).

## Out of scope

- Mentions (`⟦@slug⟧`) and card-ref (`⟦c{id}⟧`) syntax.
- Bio, watch-party chat, and share-to-Telegram HTML.
- Atomic backspace on reaction chips.

## Technical files

- `backend/src/services/text/reaction_shortcodes.py`
- `backend/src/services/text/spoiler_tokens.py`
- `backend/src/services/cards/comment_reaction_tokens.py`
- `backend/src/services/feed_posts/validate_feed_post_body.py`
- `backend/src/models/reaction_type.py`
- `frontend/src/lib/commentReactionTokens.ts`
- `frontend/src/lib/commentShortcodeCompose.ts`
- `frontend/src/lib/spoilerTokens.ts`
- `frontend/src/hooks/useReactionShortcodePicker.ts`
- `frontend/src/components/comments/ReactionShortcodeSuggestPortal.tsx`
- `frontend/src/components/comments/CommentBodyWithReactionTokens.tsx`

## Verification

```bash
cd frontend && npm run lint && npm run test && npm run build
make backend-lint && make backend-format && make backend-test
```

Host-venv evidence in this cloud agent (Docker unavailable): frontend `npm test` 156 passed, `npm run lint` and `npx tsc -b` passed; backend ruff plus unit pytest for shortcode/spoiler/validators passed. Integration HTTP tests and `vite build` were not completed here (`vite` failed on Cloudflare `registerHooks` in this image). After merge to `master`, production deploy is Actions → **Deploy** (`workflow_dispatch`); it does not start itself.
