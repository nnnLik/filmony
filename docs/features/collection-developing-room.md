# Collection detail — «Проявочная»

Russian-only collection detail UX: a darkroom-style poster wall, a «Сеанс сегодня» focus card, and a shareable progress ticket.

## User-facing behavior
- **Header:** collection title, film-strip progress bar, optional **Билет** opens the ticket sheet.
- **Сеанс сегодня:** projector glow (mint fallback); highlights the first film without `viewer_has_rated`. **Оценить** navigates to the film; **Билет** opens the sheet. When everything is rated → **Плёнка проявлена** with the last film’s poster fallback.
- **Wall:** 3-column grid (4 on wider viewports); unwatched tiles grayscale; watched tiles mint ring/shadow; one-shot develop animation when a tile becomes rated.
- **Milestones:** at 25/50/75/100% progress (session-only), a 3s banner and wall flash; `prefers-reduced-motion` disables motion.
- **Ticket:** bottom sheet; PNG via canvas (no poster assets); share via `navigator.share` when available, else **Сохранить** and **Отправить в Telegram**.

## Technical notes
- Libs: `collectionMilestones.ts`, `collectionTicketImage.ts`
- Components: `CollectionWall`, `CollectionTonightCard`, `CollectionTicketSheet`
- Removed: `CollectionRouteMap`, list/route segmented control, `localStorage` milestone keys

## Tests
Vitest: wall, tonight card, milestones, ticket canvas drawing.
