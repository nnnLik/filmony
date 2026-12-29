# Profile projector («Проектор»)

Redesign own `ProfilePage` as a cinema projector screen: header, favorites 3D deck, stats/credits entry, year/month recap tiles, sticky rating spectrum, library, diary sheet.

## Acceptance

- All prior `ProfilePage` capabilities preserved except removed blocks (see task prompt).
- Rating spectrum filters library via API (`rating_min`/`rating_max`), not client-only.
- Public profile unchanged.
- Frontend + backend tests; full CI checks before single commit to master.
