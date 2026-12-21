# Plan — year recap personal audio UX

Status: in_progress

1. Catalog: one loop per `kinopoisk_id` for rating-10 films; Come and See uses the Valkyries clip only.
2. Upload loops to RustFS `year_recap_music/v1/{kinopoisk_id}.mp3` with `Cache-Control: public, max-age=31536000, immutable`. Keep `personal/` gitignored.
3. Proxy `GET /api/year-recap/music/{kinopoisk_id}.mp3`.
4. `PAYLOAD_VERSION` 3: optional `slide.data.soundtrack` `{ url, title, kinopoisk_id }` on `cover`, `top_list`, `people`, `archetype`. Global archetype soundtrack stays the fallback.
5. Deck UX: desktop `max-w-md` phone column; tens slide as an equal poster wall (no #1 hero); director eyebrow «РЕЖИССЁР» plus name, not card count; archetype axis badges.
6. Docs: drop the slide-reveal stinger.
7. Backend pytest for payload v3, soundtrack selection, and the music proxy. Frontend lint and build.
