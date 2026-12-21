# collections-directors-tab — progress

## 2026-12-21

- Phase 0: fetched Kinopoisk filmography (`professionKey=DIRECTOR`) via prod `KINOPOISK_API_KEY`.
- Script: `.cursor/active/collections-directors-tab/fetch_director_filmography.py`
- Outputs:
  - `manifests/directors_curated_draft.json`
  - `manifests/directors_curated_report.md`
- Applied marathon rules (`filter_director_filmography.py` → `manifests/directors_curated_filtered.*`).
- **Waiting:** user approval of filtered lists before seed.
