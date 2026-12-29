# 2026-12-29T015900Z · collection-developing-room · closeout

Replaced collection detail list/route views with «Проявочная» wall, tonight card, and ticket sharing; deleted route map + localStorage milestones.

**Files:** `apps/frontend/src/pages/CollectionDetailPage.tsx`, `apps/frontend/src/components/collections/CollectionWall.tsx`, `CollectionTonightCard.tsx`, `CollectionTicketSheet.tsx`, `CollectionDetailHeader.tsx`, `CollectionProgressBar.tsx`, `apps/frontend/src/lib/collectionMilestones.ts`, `collectionTicketImage.ts`, `apps/frontend/src/index.css`, tests under `collections/__tests__` and `lib/__tests__`; removed `CollectionRouteMap.tsx`; `docs/features/collection-developing-room.md`

**Verification:** `cd apps/frontend && npm run lint -- --fix && npm run build && npm run test` — pass
