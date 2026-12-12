# Remove watch parties and in-app playback

Phase B of the Go backend rewrite ([design](../superpowers/specs/2026-12-11-backend-go-rewrite-design.md)): watch parties, synced rooms, and in-app film playback are removed from the product. Python remains the live API until Go cutover.

## User-visible change

- No «Смотреть» / player inside the app, no watch-party invites or `/watch-party/…` links.
- No «Смотрят сейчас» vitrine or author badges tied to active parties.
- Feed no longer shows co-view split ratings from watch sessions.

**Unchanged:** watchlist («хочу посмотреть»), overlap / evening-for-two from shared watchlist, card `watch_note` text, `:shortcode:` reactions.

## Deploy

1. Deploy backend + frontend together (breaking API removals).
2. Run migrations: `make migrate` (drops `watch_party*`, `watch_session`, `feed_post.watch_session_id`).
3. On homelab, remove the `*/15` crontab line for `tasks.watch_party.end_expired_watch_parties` (see [prod cron](../engineering/prod-cron-filmony.md)).

## Verification

```bash
make backend-test-unit          # full integration when DB stack is up: make backend-test
cd frontend && npm run lint && npm run build && npm run test
```