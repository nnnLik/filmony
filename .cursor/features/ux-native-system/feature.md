# UX native system

## Metadata

- Feature slug: `ux-native-system`
- Status: implemented on `master`
- Target: frontend Mini App + Go API + Telegram bot webhook

## Scope

Native-feeling Filmony Mini App foundation: design tokens, Russian copy catalog, unified states, motion language, optimistic rating/watchlist updates, Telegram BackButton/MainButton, rating streak badge, mood picker, progressive posters, inline bot film cards, and `film_<id>` start params.

## Out of scope

- BotFather `/setinline`, webhook URL registration, Mini App short name
- Saving timezone on the user profile
- Poster thumbnail generation
- Streak freeze, reminders, punishment copy
- Personalized mood recommendations from the viewer's ratings

## Acceptance

- Tokens live in `apps/frontend/src/styles/tokens.css`; legacy `--filmony-*` colors alias the new names.
- UI copy for loading/empty/rating/mood/streak lives in `apps/frontend/src/lib/copy/ru.ts`.
- Feed, search, and collections use `components/ui/states`.
- Rating and watchlist mutations update cache immediately and roll back on error.
- Detail screens use Telegram BackButton; create/edit rating uses MainButton when available.
- `GET /api/profile/streak` uses `X-Timezone`.
- `GET /api/recommendations/mood` returns watchlist-first picks.
- Posters use `PosterImage` with palette placeholder.
- Inline webhook `POST /api/telegram/webhook` answers personal film cards.
- `film_<id>` opens `/films/:id`; unknown start params open the feed.
