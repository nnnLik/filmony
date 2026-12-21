#!/usr/bin/env python3
"""Fetch director filmography (DIRECTOR only) for phase-2 curated collections."""

from __future__ import annotations

import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

DIRECTORS: list[dict[str, str]] = [
    {"label": "ridley_scott", "search_ru": "Ридли Скотт"},
    {"label": "martin_scorsese", "search_ru": "Мартин Скорсезе"},
    {"label": "bong_joon_ho", "search_ru": "Бон Джун Хо"},
    {"label": "denis_villeneuve", "search_ru": "Дени Вильнёв"},
]

OUT_DIR = Path(__file__).resolve().parent / "manifests"


def api_get(base_url: str, api_key: str, path: str, query: dict[str, str] | None = None) -> dict:
    url = base_url.rstrip("/") + path
    if query:
        url += "?" + urllib.parse.urlencode(query)
    req = urllib.request.Request(url, headers={"X-API-KEY": api_key})
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            body = resp.read().decode("utf-8")
    except urllib.error.HTTPError as e:
        detail = e.read().decode("utf-8", errors="replace")[:500]
        raise RuntimeError(f"HTTP {e.code} for {path}: {detail}") from e
    return json.loads(body)


def pick_person(items: list[dict], search_ru: str) -> dict | None:
    if not items:
        return None
    needle = search_ru.strip().lower()
    for item in items:
        name_ru = (item.get("nameRu") or "").strip()
        if name_ru.lower() == needle:
            return item
    for item in items:
        name_ru = (item.get("nameRu") or "").strip().lower()
        if needle in name_ru or name_ru in needle:
            return item
    return items[0]


def director_films(person_payload: dict) -> list[dict]:
    films_raw = person_payload.get("films")
    if not isinstance(films_raw, list):
        return []
    out: list[dict] = []
    seen: set[int] = set()
    for row in films_raw:
        if not isinstance(row, dict) or row.get("professionKey") != "DIRECTOR":
            continue
        film_id = row.get("filmId")
        if film_id is None:
            continue
        try:
            fid = int(film_id)
        except (TypeError, ValueError):
            continue
        if fid in seen:
            continue
        seen.add(fid)
        title = row.get("nameRu") or row.get("nameEn") or f"film #{fid}"
        out.append(
            {
                "film_id": fid,
                "title_ru": row.get("nameRu"),
                "title_en": row.get("nameEn"),
                "title_display": title if isinstance(title, str) else str(title),
                "rating_kp": row.get("rating"),
                "description": row.get("description"),
                "profession_key": row.get("professionKey"),
            }
        )
    out.sort(key=lambda x: (x.get("title_display") or "").lower())
    return out


def main() -> int:
    api_key = os.environ.get("KINOPOISK_API_KEY", "").strip()
    base_url = os.environ.get(
        "KINOPOISK_API_BASE_URL",
        "https://kinopoiskapiunofficial.tech/api",
    ).strip()
    if not api_key:
        print("KINOPOISK_API_KEY is empty", file=sys.stderr)
        return 2

    OUT_DIR.mkdir(parents=True, exist_ok=True)
    manifest: dict = {"fetched_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "directors": []}

    for d in DIRECTORS:
        label = d["label"]
        search_ru = d["search_ru"]
        print(f"\n=== {search_ru} ({label}) ===", flush=True)

        search = api_get(base_url, api_key, "/v1/persons", {"name": search_ru, "page": "1"})
        items = search.get("items") if isinstance(search.get("items"), list) else []
        person_hit = pick_person(items, search_ru)
        if person_hit is None:
            manifest["directors"].append({"label": label, "search_ru": search_ru, "error": "person_not_found"})
            continue

        raw_id = person_hit.get("kinopoiskId") or person_hit.get("personId")
        if raw_id is None:
            manifest["directors"].append({"label": label, "search_ru": search_ru, "error": "person_id_missing"})
            continue
        person_id = int(raw_id)

        time.sleep(0.25)
        person_full = api_get(base_url, api_key, f"/v1/staff/{person_id}")
        films = director_films(person_full)
        print(f"  personId={person_id} DIRECTOR films: {len(films)}", flush=True)

        manifest["directors"].append(
            {
                "label": label,
                "search_ru": search_ru,
                "person_id": person_id,
                "name_ru": person_full.get("nameRu") or person_hit.get("nameRu"),
                "name_en": person_full.get("nameEn") or person_hit.get("nameEn"),
                "poster_url": person_full.get("posterUrl"),
                "films_count_director": len(films),
                "films": films,
            }
        )
        time.sleep(0.35)

    out_path = OUT_DIR / "directors_phase2_draft.json"
    out_path.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"\nWrote {out_path}", flush=True)

    report_path = OUT_DIR / "directors_phase2_draft_report.md"
    lines = ["# Phase-2 filmography draft (DIRECTOR only)\n", f"Generated: `{manifest['fetched_at']}`\n"]
    for entry in manifest["directors"]:
        if "error" in entry:
            lines.append(f"## {entry['search_ru']}\n\n**Error:** {entry['error']}\n\n")
            continue
        lines.append(
            f"## {entry['name_ru']} ({entry.get('name_en') or '—'})\n\n"
            f"- **personId:** {entry['person_id']}\n"
            f"- **DIRECTOR films:** {entry['films_count_director']}\n\n"
            "| filmId | title | KP rating |\n|--------|-------|----------|\n"
        )
        for f in entry["films"]:
            title = f["title_display"].replace("|", "\\|")
            rk = f.get("rating_kp") or "—"
            lines.append(f"| {f['film_id']} | {title} | {rk} |\n")
        lines.append("\n")
    report_path.write_text("".join(lines), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
