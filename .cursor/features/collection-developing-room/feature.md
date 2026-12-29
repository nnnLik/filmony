# collection-developing-room — «Проявочная» collection detail

## Scope
Rewrite collection detail UX in `apps/frontend` only. Russian UI. Replace list/route segmented views with a developing-room wall, tonight session card, and shareable collection ticket.

## Acceptance criteria
- Collection detail shows: header (with «Билет»), «Сеанс сегодня» card, poster wall grid, load-more when paginated.
- Unwatched tiles grayscale; watched tiles mint border; one-shot develop animation on rate transition.
- Session milestones at 25/50/75/100% with banner + wall flash (reduced motion: static banner).
- Ticket bottom sheet; canvas ticket 1080×1920 (text/colors); share via Web Share API or Save + Telegram.
- `CollectionRouteMap` removed; no `filmony.collectionMilestone.*` localStorage.
- Vitest coverage for wall, tonight card, ticket image, milestones; lint, build, test green.
