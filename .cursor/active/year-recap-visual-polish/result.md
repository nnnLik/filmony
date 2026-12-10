# Result — year recap visual polish

## Implemented

- Cover collage from up to 12 archive posters, reshuffled on every snapshot rebuild.
- Slides use the vertical space: posters, charts, and portraits sit in the hero band.
- Genre slide has a poster fan, animated ring, and share bars.
- Director slide shows a portrait and a link to `/directors/{id}`.
- «Твои десятки» counts every film at the max rating; ties break by later `completed_at`.
- Achievements slide stays out of the deck.
- Unbounded for large recap type.
- Soundtrack starts after the first gesture and cannot be muted. A short original stinger plays on cover, monthly bars, and the genre ring.
- Light haptic on slide change, medium haptic when a chart or collage finishes.
- Parallax on ambient and hero layers (Telegram gyroscope, then device orientation, then pointer). Off when reduced motion is requested.
- `PAYLOAD_VERSION=2` rebuilds non-final snapshots on the next read.

## Files

- `backend/src/services/year_recap/build_year_recap.py`
- `backend/src/tests/unit/services/year_recap/test_year_recap_slides.py`
- `frontend/src/components/yearRecap/YearRecapSlideView.tsx`
- `frontend/src/components/yearRecap/YearRecapDeck.tsx`
- `frontend/src/components/yearRecap/YearRecapAudio.tsx`
- `frontend/src/components/yearRecap/YearRecapAmbientBackground.tsx`
- `frontend/src/hooks/useYearRecapParallax.ts`
- `frontend/src/index.css`
- `frontend/index.html`
- `frontend/public/audio/year-recap/ui/slide-reveal.mp3`
- `docs/features/year-recap.md`

## Verification

- `make backend-test-one target=src/tests/unit/services/year_recap/` — 21 passed.
- `cd frontend && npx eslint` on touched files, then `npm run build` — passed.

## Limitations

- Full-library `--force` precompute was not run in this session. Non-final recaps rebuild on the next GET because the payload version changed. Final snapshots stay frozen until a manual rebuild.
- Gyroscope needs a Telegram client that exposes `WebApp.Gyroscope`. Elsewhere the deck falls back to device orientation or the pointer.
