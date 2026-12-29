# Plan: ux-native-system

## Phases

1. A — tokens, copy, states, motion, optimistic cache
2. B — Telegram native back/main buttons
3. C — streak package, endpoint, feed badge
4. D — mood genres, recommendations API, search picker
5. E — PosterImage and poster swap
6. F — inline webhook, start param, tests
7. Docs + verification

## Notes vs original brief

- Submit button lives in `RatedCardScrollForm` / `EditMovieCardPage`, not `CardFormFields`.
- Existing streak API remains `GET /api/me/streak`; new payload is `GET /api/profile/streak`.
- Profile routes stay under `/api/me`; mood route is `/api/recommendations/mood`.
- Community average field is `community_avg_rating`; mood DTO exposes `filmony_avg`.
- No inbound Telegram webhook existed; added `POST /api/telegram/webhook`.
- Existing film start param `f{id}` kept; added `film_<id>`.
- No poster thumbnails in API; palette placeholder only.
