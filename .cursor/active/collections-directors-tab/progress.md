# collections-directors-tab — progress

## 2026-12-21

- Phase 0: fetched Kinopoisk filmography (`professionKey=DIRECTOR`) via prod `KINOPOISK_API_KEY`.
- Script: `.cursor/active/collections-directors-tab/fetch_director_filmography.py`
- Outputs:
  - `manifests/directors_curated_draft.json`
  - `manifests/directors_curated_report.md`
- Applied marathon rules (`filter_director_filmography.py` → `manifests/directors_curated_filtered.*`).
- Phase 2 (2026-12-21): Ridley Scott, Scorsese, Bong Joon-ho, Villeneuve — KP fetch + `marathon-menu-v1+no_poster` filter.
  - `manifests/directors_phase2_filtered_report.md` (130 films kept).
  - **Waiting:** user approval before merge into `directors_five_kinopoisk.json` / migration.
