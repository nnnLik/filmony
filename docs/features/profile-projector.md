# Profile projector («Проектор»)

Own profile (`/profile`) matches the cinema-projector prototype: reel header, 4-card favorites deck, one stats/credits button, full-width year plaque, yellow month ticket, sticky rating spectrum, 3-col library, diary pill, and fullscreen closeup.

## Behavior

- **Header:** 52px dashed reel, Unbounded name, «N фильма в прокате», share and settings. No streak badge or triple metrics.
- **Favorites deck:** at most 4 cards on stage (`0 / +1 / +2 / -1`). Swipe over 50px turns the deck; tap center opens closeup; tap side centers that card. Empty deck shows a short empty state.
- **Closeup:** fullscreen portal with title, own rating, and «Открыть карточку» → `/cards/:id`.
- **Stats:** one «Статистика и титры» button opens a sheet with `ProfileStatsTab` and a credits link.
- **Year recap:** full-width 88px plaque.
- **Month recap:** yellow ticket with «Оторви»; tap tears, then `/me/recap/:year/:month`. Hidden when there is no recap.
- **Rating spectrum:** sticky, title «Твои оценки», «все N» or filtered count; tap filters cards via `rating_min` / `rating_max`.
- **Library:** 3-col poster grid with rating on the poster. No chips or sort on own profile.
- **Diary:** centered «Открыть дневник» pill; month calendar filters the library by day.
- **Settings sheet:** edit profile, export CSV, close. Telegram/CSV errors unchanged.
- **Background:** `#07080d`, current-favorite glow, projector beam.
- **Public profile:** unchanged (still uses `FavoritesCoverflow` in rated panel).

## Backend

`GET /api/users/{id}/cards` accepts `rating_min` (inclusive) and `rating_max` (exclusive).

## Shared UI

- `FilmonyBottomSheet`, `PosterImage`, `ProfileCardCloseup`.

## Removed (own profile only)

`TastePrint`, `ProfileRecapTile`, monthly recap dismiss banner, inline heatmap, `ProfileMainTabs`, `ProfilePassport`, `ProfileProjectorMetrics`, `ProfileLibraryToolbar`, watchlist segments, `ProfileRatedPanel`.
