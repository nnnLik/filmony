# Profile projector («Проектор»)

Own profile (`/profile`) uses a cinema-projector layout: rotating avatar ring, 3D favorites deck, stats/credits entry, year/month recap surfaces, sticky rating spectrum, library, and diary FAB.

## Behavior

- **Settings sheet:** edit profile, export CSV (Telegram errors unchanged).
- **Favorites deck:** real favorites; swipe vs tap; gyro tilt; fullscreen center card → card detail.
- **Stats:** `ProfileStatsTab` in `FilmonyBottomSheet` (not a separate tab).
- **Rating spectrum:** counts from `GET /stats` `rating_distribution`; tap filters cards via `rating_min` / `rating_max` API params (`ratingBucket` in URL).
- **Diary:** activity heatmap sheet; day filters library by `completedOn`.
- **Public profile:** unchanged (still uses `FavoritesCoverflow` in rated panel).

## Backend

`GET /api/users/{id}/cards` accepts `rating_min` (inclusive) and `rating_max` (exclusive).

## Shared UI

- `FilmonyBottomSheet`, `useFilmonyDeviceTilt`, `filmonyDealIn` stagger helper.

## Removed (own profile only)

`TastePrint`, `ProfileRecapTile`, monthly recap dismiss banner, inline heatmap, `ProfileMainTabs`, `ProfilePassport`.
