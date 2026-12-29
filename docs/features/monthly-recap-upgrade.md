# Monthly recap upgrade

Monthly recap is a short deterministic deck: core slides always, other slides only when the month has data, at most one rare surprise.

See also: [monthly recap](monthly-recap.md), [monthly recap deck](monthly-recap-deck.md).

## Deck

Core slides for any month with at least one rating:

1. Cover — month name, no year headline
2. Volume — count, average, calendar
3. Finale — three-line postcard, “Что посмотрим в {next month}?”, one **Поделиться** button that copies the public link

Optional modules appear only when eligible:

- Rhythm — seven weekday bars, at least 4 active days
- Compare — previous calendar month, including January → December
- Top / taste / people — existing data gates
- Against the crowd — at least 3 films with external ratings
- One surprise — new country, director loyalty, franchise, collection progress, return after 60+ days, or record month

Slide selection is seeded by user + year + month. Reload does not change the deck. Cap is 8 slides, at most two modules from one family, at most one surprise.

Year archetype stays in year recap. Monthly recap does not use stamps, marathons, or achievements.

## API

Existing recap routes now also return optional:

- `prev_total_rated`, `prev_average_rating`
- `rating_contrast`
- `days_since_previous_rating`, `is_return_month`, `is_record_month`

`vs_previous_*` stays for compatibility.

## Visibility

Default remains public until the owner hides the month. This upgrade does not change that default.
