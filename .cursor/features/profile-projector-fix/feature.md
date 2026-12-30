# Profile projector fix («Проектор»)

Rebuild own `/profile` to match the cinema-projector prototype. Public `/u/:id` stays unchanged.

## Scope

- Own profile only: header, favorites deck, year recap grid card, month recap, sticky spectrum, 3-col library, diary pill, settings sheet, closeup overlay, projector background.
- Live data from existing APIs (profile, favorites, `rating_distribution`, recap, heatmap, cards).
- Drop own-profile metrics, library chips, sort, watchlist segments, stats/credits entry, and full-width year plaque from this screen.

## Acceptance

- Favorites deck shows at most 4 cards on stage; empty hint «Крути плёнку!»; no horizontal overflow of `app-shell__main`.
- Header: 52px dashed reel, Unbounded name, «N фильма в прокате», share + settings in 44px centered-icon buttons. No streak badge or triple metrics.
- No «Статистика и титры» button or stats sheet on own profile. No full-width year plaque or recap banner.
- Year recap: pinned library card (teal/amber, large `20` / `26`, no rating 0, no empty poster). Yellow month ticket with «Оторви».
- Sticky spectrum with «Твои оценки» and «все N» / filtered count. Library is a 3-col poster grid, not chips.
- Diary is a centered «Открыть дневник» pill. Settings sheet: edit, CSV, close.
- Background `#07080d`, current-frame glow, projector beam. Closeup is fullscreen via portal.
- Public profile unchanged except `YearRecapProfileGridCard` omits bottom «Итоги» caption.
- Frontend `npm run test`, `npm run lint`, `npm run build` pass.
