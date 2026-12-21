#!/usr/bin/env python3
"""Fetch Kinopoisk metadata; keep only enrichable director-collection films."""

from __future__ import annotations

import json
import os
import re
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

BACKEND_GO = Path(__file__).resolve().parents[2]
REPO = BACKEND_GO.parent
GEN = BACKEND_GO / "scripts/gen_director_collections_migration"

MIN_FEATURE_LENGTH_MIN = 55
AD_IDS = {667416, 1130405}
UNTITLED_RE = re.compile(r"untitled", re.I)
AD_RE = re.compile(r"реклам", re.I)
KEEP_SERIAL_IDS: set[int] = set()


def load_json(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def git_json(rev_path: str) -> dict:
    return json.loads(
        __import__("subprocess").check_output(
            ["git", "show", rev_path],
            cwd=REPO,
            text=True,
        )
    )


def merge_director_films(directors: list[dict]) -> list[dict]:
    by_slug: dict[str, dict] = {}
    for director in directors:
        slug = director["slug"]
        if slug not in by_slug:
            by_slug[slug] = {
                "slug": slug,
                "title": director["title"],
                "description": director["description"],
                "person_id": director["person_id"],
                "cover_url": director["cover_url"],
                "films": [],
            }
        seen: set[int] = {int(f["kinopoisk_id"]) for f in by_slug[slug]["films"]}
        for row in director["films"]:
            kid = int(row["kinopoisk_id"])
            if kid in seen:
                continue
            seen.add(kid)
            by_slug[slug]["films"].append({"kinopoisk_id": kid, "title": row.get("title")})
    return list(by_slug.values())


def merge_phase2() -> dict:
    five_before = git_json(
        "30d73c4f^:apps/backend-go/scripts/gen_director_collections_migration/directors_five_kinopoisk.json"
    )
    phase2_before = git_json(
        "484f8bb^:apps/backend-go/scripts/gen_director_collections_migration/directors_phase2_kinopoisk.json"
    )
    return {"directors": merge_director_films(five_before["directors"] + phase2_before["directors"])}


def fetch_film(base: str, key: str, kid: int, cache: dict) -> dict:
    if kid in cache:
        return cache[kid]
    req = urllib.request.Request(f"{base}/v2.2/films/{kid}", headers={"X-API-KEY": key})
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            data = json.loads(resp.read())
    except urllib.error.HTTPError as e:
        data = {"_error": e.code}
    cache[kid] = data
    return data


def genres_list(meta: dict) -> list[str]:
    out: list[str] = []
    for g in meta.get("genres") or []:
        if isinstance(g, dict) and g.get("genre"):
            out.append(str(g["genre"]))
    return out


def should_skip(kid: int, title: str, meta: dict) -> str | None:
    if meta.get("_error"):
        return f"api_error_{meta['_error']}"
    poster = (meta.get("posterUrl") or "").strip()
    if not poster:
        return "no_poster"
    year = meta.get("year")
    if year is None or year == "":
        return "no_year"
    combined = f"{title} {meta.get('nameRu') or ''} {meta.get('nameEn') or ''}".lower()
    if kid in AD_IDS or AD_RE.search(combined):
        return "ad"
    if UNTITLED_RE.search(combined):
        return "untitled"
    if (meta.get("type") or "").upper() == "VIDEO":
        return "type_video"
    if meta.get("serial") and kid not in KEEP_SERIAL_IDS:
        return "tv_series"
    length = meta.get("filmLength")
    try:
        length_min = int(length) if length is not None else None
    except (TypeError, ValueError):
        length_min = None
    if meta.get("shortFilm") and length_min is not None and length_min < 15:
        return "short"
    if length_min is not None and length_min < MIN_FEATURE_LENGTH_MIN and kid not in KEEP_SERIAL_IDS:
        return "under_min_length"
    return None


def enrich_film(meta: dict, kid: int) -> dict:
    title = meta.get("nameRu") or meta.get("nameEn") or meta.get("nameOriginal") or f"film #{kid}"
    year = meta.get("year")
    yi = int(year) if isinstance(year, (int, float)) else None
    rating = meta.get("ratingKinopoisk")
    try:
        rk = float(rating) if rating is not None else None
    except (TypeError, ValueError):
        rk = None
    fl = meta.get("filmLength")
    try:
        fli = int(fl) if fl is not None else None
    except (TypeError, ValueError):
        fli = None
    return {
        "kinopoisk_id": kid,
        "title": title,
        "year": yi,
        "poster_url": (meta.get("posterUrl") or "").strip(),
        "genres": genres_list(meta),
        "short_description": (meta.get("shortDescription") or "").strip() or None,
        "description": (meta.get("description") or "").strip() or None,
        "imdb_id": (meta.get("imdbId") or "").strip() or None,
        "film_length": fli,
        "rating_kinopoisk": rk,
    }


def main() -> int:
    api_key = os.environ.get("KINOPOISK_API_KEY", "").strip()
    base = os.environ.get("KINOPOISK_API_BASE_URL", "https://kinopoiskapiunofficial.tech/api").strip()
    if not api_key:
        print("KINOPOISK_API_KEY required", file=sys.stderr)
        return 2

    manifest = merge_phase2()
    cache: dict[int, dict] = {}
    skipped_log: list[dict] = []
    out_directors: list[dict] = []

    for director in manifest["directors"]:
        kept: list[dict] = []
        for row in director["films"]:
            kid = int(row["kinopoisk_id"])
            meta = fetch_film(base, api_key, kid, cache)
            time.sleep(0.1)
            title = row.get("title") or meta.get("nameRu") or ""
            reason = should_skip(kid, title, meta)
            if reason:
                skipped_log.append(
                    {"slug": director["slug"], "kinopoisk_id": kid, "title": title, "reason": reason}
                )
                continue
            kept.append(enrich_film(meta, kid))
        kept.sort(key=lambda x: (-(x["year"] or 0), x["title"].lower()))
        out_directors.append(
            {
                "slug": director["slug"],
                "title": director["title"],
                "description": director["description"],
                "person_id": director["person_id"],
                "cover_url": director["cover_url"],
                "films": kept,
            }
        )
        print(f"{director['slug']}: kept {len(kept)}, skipped {len(director['films']) - len(kept)}", flush=True)

    out_path = GEN / "directors_nine_enriched.json"
    out_path.write_text(json.dumps({"directors": out_directors}, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    (GEN / "directors_nine_enrich_skipped.json").write_text(
        json.dumps(skipped_log, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )

    # Sync split manifests for regen of old seeds on fresh envs.
    five_slugs = {
        "director-akira-kurosawa",
        "director-quentin-tarantino",
        "director-christopher-nolan",
        "director-park-chan-wook",
        "director-david-fincher",
    }
    five = [d for d in out_directors if d["slug"] in five_slugs]
    phase2 = [d for d in out_directors if d["slug"] not in five_slugs]
    (GEN / "directors_five_kinopoisk.json").write_text(
        json.dumps({"directors": five}, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )
    (GEN / "directors_phase2_kinopoisk.json").write_text(
        json.dumps({"directors": phase2}, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )
    print(
        "wrote",
        out_path,
        "total films",
        sum(len(d["films"]) for d in out_directors),
        file=sys.stderr,
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
