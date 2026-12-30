# Profile projector («Проектор»)

Own profile (`/profile`) matches the cinema-projector prototype: reel header, 4-card favorites deck, year recap as a pinned library card, yellow month ticket, sticky rating spectrum, 3-col library, diary pill, and fullscreen closeup.

## Behavior

- **Header:** 52px dashed reel, Unbounded name, «N фильма в прокате», share and settings in 44px tap targets (icons centered). No streak badge or triple metrics.
- **Favorites deck:** at most 4 cards on stage (`0 / +1 / +2 / -1`). Empty deck hint: «Крути плёнку!». Swipe over 50px turns the deck; tap center opens closeup; tap side centers that card.
- **Closeup:** fullscreen portal with title, own rating, and «Открыть карточку» → `/cards/:id`.
- **Year recap:** pinned first cell in the 3-col library grid — teal/amber card with large `20` / `26` in two colors; no rating badge, no empty poster, no full-width plaque or banner on own profile.
- **Month recap:** yellow ticket with «Оторви»; tap tears, then `/me/recap/:year/:month`. Hidden when there is no recap.
- **Rating spectrum:** sticky, title «Твои оценки», «все N» or filtered count; tap filters cards via `rating_min` / `rating_max`.
- **Library:** 3-col poster grid with rating on the poster (year recap card pinned when present). No chips or sort on own profile.
- **Diary:** centered «Открыть дневник» pill; month calendar filters the library by day.
- **Settings sheet:** edit profile, export CSV, close. Telegram/CSV errors unchanged.
- **Background:** `#07080d`, current-favorite glow, projector beam.
- **Public profile:** same layout as before (`FavoritesCoverflow` in rated panel). Shared `YearRecapProfileGridCard` has no bottom «Итоги» caption.

## Backend

`GET /api/users/{id}/cards` accepts `rating_min` (inclusive) and `rating_max` (exclusive).

## Shared UI

- `FilmonyBottomSheet`, `PosterImage`, `ProfileCardCloseup`, `YearRecapProfileGridCard`.

## Removed (own profile only)

`TastePrint`, `ProfileRecapTile`, monthly recap dismiss banner, inline heatmap, `ProfileMainTabs`, `ProfilePassport`, `ProfileProjectorMetrics`, `ProfileLibraryToolbar`, watchlist segments, `ProfileRatedPanel`, «Статистика и титры» button and stats sheet, full-width year recap plaque / notification banner.
