# Collections directors tab

## Metadata

| Field | Value |
|-------|-------|
| Feature slug | `collections-directors-tab` |
| Status | `in_progress` |
| Stack | fullstack |
| Created | 2026-12-21 |

## Goal

Add a **Режиссёры** tab on `/collections` with five curated director collections (avatar + full name). Opening a director uses the same collection UX as Oscars/Letterboxd (progress, rated/unrated, pin), not `/directors/:id`. Show viewer and Filmony ratings on collection film rows. Fix back navigation from film/create-card so the user returns to the collection. Hide **Добавить с деталями** in collection context.

## Curated directors

- Акира Куросава — `director-akira-kurosawa` — person 85365 — 28 films
- Квентин Тарантино — `director-quentin-tarantino` — person 7640 — 10 films
- Кристофер Нолан — `director-christopher-nolan` — person 41477 — 14 films
- Пак Чхан-ук — `director-park-chan-wook` — person 465133 — 11 films
- Дэвид Финчер — `director-david-fincher` — person 2944 — 13 films

Source of truth: `.cursor/active/collections-directors-tab/manifests/directors_curated_filtered.json`

## Acceptance

- Third collections tab **Режиссёры**; list rows show avatar + full name + progress.
- Detail is `/collections/:slug` with the same header/progress/pin/film list as other collections.
- Film rows show viewer rating when rated, Filmony average when anyone rated, otherwise muted empty copy.
- Back from film (and from create-card) opened from a collection returns to that collection.
- Collection-origin film page has two add actions, not **Добавить с деталями**.
- Seed is idempotent Go CLI; progress backfill after seed.
