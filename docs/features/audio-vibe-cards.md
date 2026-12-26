# Audio vibe cards

## Summary
Users can attach one optional audio file to a card on **create** and **edit**, manage it from a shared UI block, and play it in the feed (shared session) or on card detail (local player). Playback uses the authenticated media proxy so `<audio src>` does not need a Bearer header.

## Create and edit UI
- `CardVibeAudioSection` is wired into the rated-card create flow (`RatedCardScrollForm` / `CreateCardPage`) and `EditMovieCardPage`.
- **Create:** pick a file before submit (client-side 8 MB check); after the card is created, audio uploads to the card.
- **Edit:** inline preview player, replace, and remove; same 8 MB limit.

## Feed playback
- `FeedPage` wraps the feed in `FeedCardGlobalAudioProvider`, which owns one hidden `<audio>` element and persists the enabled/disabled preference in `localStorage` under `filmony-feed-card-audio-enabled`.
- Feed cards with audio render a compact player wired to that shared session, so the active track survives re-renders and scrolling.
- `FeedTopFab` stacks a volume mute/unmute control above the scroll-to-top / refresh button.
- Leaving the feed tab/page unmounts the provider and pauses the shared player; the provider also pauses when the browser tab is hidden.

## Detail playback
- The card detail page keeps its own local player and visualizer for the focused card view.

## Backend and media
- New uploads are stored in RustFS under `user_media/movie_card_audio/{userId}/…` with `audio_url` on the card record.
- Legacy object keys under `card-audio/` remain valid; the Go media proxy resolves both prefixes.
- `movieCardAudioMedia` rewrites stored CDN or raw keys to `GET /api/cards/media/{fullKey}` for same-origin playback (avoids CDN CORS with `crossOrigin=anonymous`).
- Maximum upload size: **8 MB** (enforced on API and checked on the client).

## Verification
- Backend: unit `media_key_test`; integration card media audio test.
- Frontend: `npm run lint`, `npm run build`.
