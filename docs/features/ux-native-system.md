# UX native system

Filmony Mini App foundation for native Telegram chrome, shared UI language, streaks, mood picks, progressive posters, and inline film cards.

## User-facing

- Feed header shows the rating streak flame.
- Search starts with three mood cards when the query is empty.
- Posters show a palette gradient, then fade in.
- Telegram BackButton appears on detail screens; MainButton saves a rating when the Mini App is inside Telegram.
- Inline query `@bot title` can send a personal film card that opens `startapp=film_<id>`.

## API

- `GET /api/profile/streak` with optional `X-Timezone`
- `GET /api/recommendations/mood?mood=laugh|think|scare&limit=10`
- `POST /api/telegram/webhook` for inline queries

## Owner follow-up

Enable inline mode in BotFather, set the webhook URL to `/api/telegram/webhook`, and confirm the Mini App short name used in `t.me/<bot>/app?startapp=`.
