# Plan: profile-projector-fix

## Source

Plan: projector prototype layout on own `/profile`. Do not copy prototype HTML. Public `/u/:id` untouched.

## Implementation

1. Page shell: `#07080d`, glow + beam, clip overflow; drop metrics/chips/sort/watchlist UI.
2. Header: 52px dashed reel, Unbounded 26/800, films-in-release line, 44px share/settings.
3. Deck: max 4 cards (offsets 0/+1/+2/-1), swipe > 50px, side tap centers, center tap closeup, tilt clamp ±14°.
4. Recap: one stats button; full-width year plaque; yellow month ticket with tear then `/me/recap/:year/:month`.
5. Spectrum sticky with title; 3-col library grid; rating filter via existing API range.
6. Diary pill + 7-col calendar sheet; settings sheet with close.
7. Copy, `docs/features/profile-projector.md`, tests, lint, build.

## Out of scope

Public profile, duel, credits page internals, prototype vendor JS.
