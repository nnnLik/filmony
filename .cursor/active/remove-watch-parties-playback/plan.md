# Plan

1. Alembic: drop link tables, watch_party members/messages, watch_session, feed_post.watch_session_id FK+column.
2. Backend: delete modules; wire router/celery/settings; strip create_card/watchlist/feed/year_recap refs.
3. Frontend: delete watchparty APIs/pages/hooks; remove badges/vitrine/co_view from feed; fix deep links.
4. Docs: prod-cron, `docs/features/remove-watch-parties-playback.md`.
5. Verify: backend-test + frontend lint/build/test.