# Profile projector fix («Проектор»)

Rebuild own `/profile` to match the cinema-projector prototype. Public `/u/:id` stays unchanged.

## Scope

- Own profile only: header, favorites deck, stats/credits, year/month recap, sticky spectrum, 3-col library, diary pill, settings sheet, closeup overlay, projector background.
- Live data from existing APIs (profile, favorites, `rating_distribution`, recap, heatmap, cards).
- Drop own-profile metrics, library chips, sort, and watchlist segments from this screen.

## Acceptance

- Favorites deck shows at most 4 cards on stage; no horizontal overflow of `app-shell__main`.
- Header: 52px dashed reel, Unbounded name, «N фильма в прокате», share + settings. No streak badge or triple metrics.
- One «Статистика и титры» button. Year plaque full width. Yellow month ticket with «Оторви».
- Sticky spectrum with «Твои оценки» and «все N» / filtered count. Library is a 3-col poster grid, not chips.
- Diary is a centered «Открыть дневник» pill. Settings sheet: edit, CSV, close.
- Background `#07080d`, current-frame glow, projector beam. Closeup is fullscreen via portal.
- Public profile unchanged.
- Frontend `npm run test`, `npm run lint`, `npm run build` pass.
