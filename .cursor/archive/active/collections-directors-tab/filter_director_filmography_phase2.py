#!/usr/bin/env python3
"""Marathon curation rules (phase-1 parity) + drop films without Kinopoisk poster."""

from __future__ import annotations

import json
import os
import re
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent
IN_PATH = ROOT / "manifests" / "directors_phase2_draft.json"
OUT_JSON = ROOT / "manifests" / "directors_phase2_filtered.json"
OUT_REPORT = ROOT / "manifests" / "directors_phase2_filtered_report.md"
OUT_REMOVED = ROOT / "manifests" / "directors_phase2_removed.json"

FORCE_KEEP_FILM_IDS: set[int] = set()

MIN_FEATURE_LENGTH_MIN = 55

KEEP_SERIAL_FILM_IDS: set[int] = set()

FORCE_ADD_FILMS: dict[str, list[int]] = {}

MANUAL_EXCLUDE: dict[str, set[int]] = {
    "ridley_scott": set(),
    "martin_scorsese": set(),
    "bong_joon_ho": set(),
    "denis_villeneuve": set(),
}

AD_KEYWORDS = (
    "nike",
    "levi",
    "coca-cola",
    "coca cola",
    "calvin klein",
    "hewlett packard",
    "cancer society",
    "blade roller",
)

MV_TITLE_RE = re.compile(
    r"^(Madonna|Michael Jackson|Aerosmith|Justin Timberlake|George Michael|Sting|"
    r"Paula Abdul|Wire Train|Foreigner|Loverboy|The Outfield|Johnny Hates Jazz|"
    r"Patty Smyth|Neneh Cherry|Rick Springfield|Roy Orbison|Ry Cooder|Steve Winwood|"
    r"Martha Davis|Don Henley|Eddie Money|Jermaine Stewart|Jody Watley|"
    r"Iggy Pop|Billy Idol|A Perfect Circle|Gipsy Kings|Howard Hewett|Bourgeois Tagg|"
    r"Karen O|Foreigner|Stabilizers|The Motels|The Hooters|Christopher Cross|Eminem)",
    re.I,
)

COMPILATION_KEYWORDS = ("видеохиты", "видео-коллекция", "video collection", "видеосинхрон", "dangerous: the short films")


def fetch_film(base: str, key: str, film_id: int, cache: dict) -> dict:
    if film_id in cache:
        return cache[film_id]
    url = f"{base.rstrip('/')}/v2.2/films/{film_id}"
    req = urllib.request.Request(url, headers={"X-API-KEY": key})
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            data = json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        data = {"_error": e.code}
    if isinstance(data, dict):
        cache[film_id] = data
    return data


def classify_exclude(director_label: str, film_id: int, row: dict, meta: dict) -> tuple[bool, str]:
    if film_id in FORCE_KEEP_FILM_IDS:
        return False, ""

    manual = MANUAL_EXCLUDE.get(director_label, set())
    if film_id in manual:
        return True, "manual_exclude"

    if meta.get("_error"):
        return True, f"api_error_{meta['_error']}"

    poster = (meta.get("posterUrl") or meta.get("posterURL") or "").strip()
    if not poster:
        return True, "no_poster"

    title_ru = (meta.get("nameRu") or row.get("title_ru") or row.get("title_display") or "").strip()
    title_en = (meta.get("nameEn") or row.get("title_en") or "").strip()
    combined = f"{title_ru} {title_en}".lower()
    ftype = (meta.get("type") or "").upper()
    is_serial = bool(meta.get("serial"))
    is_short = bool(meta.get("shortFilm"))
    length = meta.get("filmLength")
    try:
        length_min = int(length) if length is not None else None
    except (TypeError, ValueError):
        length_min = None

    if ftype == "VIDEO":
        return True, "type_video"

    if is_serial and film_id not in KEEP_SERIAL_FILM_IDS:
        return True, "tv_series"

    for kw in AD_KEYWORDS:
        if kw in combined:
            return True, "advertisement"

    if any(k in combined for k in COMPILATION_KEYWORDS):
        return True, "compilation"

    if "untitled" in combined:
        return True, "untitled"

    if "реклам" in combined or film_id in {667416, 1130405}:
        return True, "advertisement"

    if ":" in title_ru or ":" in title_en:
        head = (title_ru.split(":")[0] if title_ru else title_en.split(":")[0]).strip()
        if MV_TITLE_RE.match(head) or MV_TITLE_RE.match(title_en):
            return True, "music_video"
        if length_min is not None and length_min < 15:
            return True, "short_clip_colon_title"

    if is_short and length_min is not None and length_min < 15:
        return True, "short_under_15m"

    if is_short and length_min is None:
        return True, "short_unknown_length"

    if (
        length_min is not None
        and length_min < MIN_FEATURE_LENGTH_MIN
        and film_id not in FORCE_KEEP_FILM_IDS
        and film_id not in KEEP_SERIAL_FILM_IDS
    ):
        return True, "under_min_feature_length"

    return False, ""


def main() -> int:
    api_key = os.environ.get("KINOPOISK_API_KEY", "").strip()
    base_url = os.environ.get(
        "KINOPOISK_API_BASE_URL",
        "https://kinopoiskapiunofficial.tech/api",
    ).strip()
    if not api_key:
        print("KINOPOISK_API_KEY empty", file=sys.stderr)
        return 2

    draft = json.loads(IN_PATH.read_text(encoding="utf-8"))
    cache: dict[int, dict] = {}
    filtered_manifest = {
        "source": str(IN_PATH.name),
        "filtered_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "rules_version": "marathon-menu-v1+no_poster",
        "directors": [],
    }
    removed_log: dict = {"directors": []}

    for director in draft["directors"]:
        if "error" in director:
            continue
        label = director["label"]
        kept: list[dict] = []
        removed: list[dict] = []
        film_rows = list(director["films"])

        for add_id in FORCE_ADD_FILMS.get(label, []):
            if not any(int(r["film_id"]) == add_id for r in film_rows):
                film_rows.append(
                    {
                        "film_id": add_id,
                        "title_ru": None,
                        "title_en": None,
                        "title_display": f"film #{add_id}",
                        "rating_kp": None,
                        "description": None,
                        "profession_key": "DIRECTOR",
                    }
                )

        for row in film_rows:
            fid = int(row["film_id"])
            meta = fetch_film(base_url, api_key, fid, cache)
            time.sleep(0.12)
            excl, reason = classify_exclude(label, fid, row, meta)
            enriched = {
                **row,
                "kp_type": meta.get("type"),
                "kp_serial": meta.get("serial"),
                "kp_short_film": meta.get("shortFilm"),
                "kp_film_length_min": meta.get("filmLength"),
                "kp_year": meta.get("year"),
                "kp_poster_url": meta.get("posterUrl"),
            }
            if not enriched.get("title_ru"):
                enriched["title_ru"] = meta.get("nameRu")
            if not enriched.get("title_en"):
                enriched["title_en"] = meta.get("nameEn")
            if enriched.get("title_display", "").startswith("film #"):
                enriched["title_display"] = meta.get("nameRu") or meta.get("nameEn") or enriched["title_display"]

            if excl:
                enriched["exclude_reason"] = reason
                removed.append(enriched)
            else:
                kept.append(enriched)

        def sort_key(item: dict) -> tuple:
            y = item.get("kp_year")
            try:
                yi = -int(y) if y is not None else 0
            except (TypeError, ValueError):
                yi = 0
            return (yi, (item.get("title_display") or "").lower())

        kept.sort(key=sort_key)

        filtered_manifest["directors"].append(
            {
                "label": label,
                "person_id": director["person_id"],
                "name_ru": director["name_ru"],
                "name_en": director["name_en"],
                "poster_url": director["poster_url"],
                "films_count_director": len(kept),
                "films_removed": len(removed),
                "films": [{k: v for k, v in f.items() if k != "exclude_reason"} for f in kept],
            }
        )
        removed_log["directors"].append({"label": label, "name_ru": director["name_ru"], "removed": removed})
        print(f"{director['name_ru']}: kept {len(kept)}, removed {len(removed)}", flush=True)

    OUT_JSON.write_text(json.dumps(filtered_manifest, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    OUT_REMOVED.write_text(json.dumps(removed_log, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")

    lines = [
        "# Phase-2 curated directors (filtered)\n",
        f"Rules: `marathon-menu-v1+no_poster` · {filtered_manifest['filtered_at']}\n\n",
    ]
    total_kept = 0
    for d in filtered_manifest["directors"]:
        total_kept += d["films_count_director"]
        lines.append(
            f"## {d['name_ru']} ({d.get('name_en') or '—'})\n\n"
            f"- **personId:** {d['person_id']}\n"
            f"- **Kept:** {d['films_count_director']} (removed {d['films_removed']})\n\n"
            "| filmId | year | min | title |\n|--------|------|-----|-------|\n"
        )
        for f in d["films"]:
            y = f.get("kp_year") or "—"
            ln = f.get("kp_film_length_min") if f.get("kp_film_length_min") is not None else "—"
            title = (f.get("title_display") or "").replace("|", "\\|")
            lines.append(f"| {f['film_id']} | {y} | {ln} | {title} |\n")
        lines.append("\n")
    lines.insert(2, f"**Total kept:** {total_kept}\n\n")
    OUT_REPORT.write_text("".join(lines), encoding="utf-8")
    print(f"Total kept: {total_kept}", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
