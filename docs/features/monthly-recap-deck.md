# Monthly recap deck

Stories-style monthly recap replaces the long scrolling owner page. Strangers can open another user’s month when it is not hidden. Current module deck: [monthly recap upgrade](monthly-recap-upgrade.md).

Full API and Telegram context: [monthly-recap.md](monthly-recap.md).

## Layout (desktop)

On viewports wider than the phone breakpoint, the deck sits in a centered **`max-w-md`** column with a month-accent backdrop (same phone-column pattern as [year recap](year-recap.md)). Mobile stays full width within that cap.

## Routes

| Audience | Path |
|----------|------|
| Owner | `/me/recap/:year/:month`, `/me/recap/latest` |
| Public | `/u/:userId/recap/:year/:month`, `/u/:userId/recap/latest` |

Deep links `md{year}-{month}` / `mr{year}-{month}` still resolve to the owner deck.

## Hide from public

On the owner deck, toggle hide for the month (`PATCH /api/me/recap/{year}/{month}/visibility`). Hidden months return 404 on public API and routes.

## Share

Finale **Поделиться** copies `/u/{userId}/recap/{year}/{month}`. PNG / Web Share helpers remain in `monthlyRecapShare.ts` but are not the primary button.

## Out of scope (v1)

- Soundtrack / audio on monthly deck
- Server-rendered share / OG image
- Restoring the legacy long-scroll recap on shipped owner routes
