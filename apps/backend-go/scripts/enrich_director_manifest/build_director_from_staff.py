#!/usr/bin/env python3
"""Build director-collection manifest from Kinopoisk staff filmography + enrich filters."""
from __future__ import annotations

import json
import os
import re
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from main import enrich_film, fetch_film, should_skip  # noqa: E402

NO_POSTER = "no-poster.png"
GEN = Path(__file__).resolve().parents[1] / "gen_director_collections_migration"

DIRECTORS: list[dict] = [
    {
        "person_id": 16550,
        "slug": "director-ingmar-bergman",
        "title": "Ингмар Бергман",
        "description": (
            "Швед, который снимал душу крупным планом — страх, веру и тишину между репликами."
        ),
    },
    {
        "person_id": 27977,
        "slug": "director-james-cameron",
        "title": "Джеймс Кэмерон",
        "description": (
            "Каждый фильм — рекорд бюджета и шанс, что герой не успеет выдохнуть под водой."
        ),
    },
]


def head_ok(url: str, api_key: str) -> tuple[bool, int | str]:
    if not url or NO_POSTER in url:
        return False, "placeholder"
    req = urllib.request.Request(url, method="HEAD", headers={"X-API-KEY": api_key})
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            return 200 <= resp.status < 400, resp.status
    except urllib.error.HTTPError as e:
        return False, e.code
    except Exception as e:  # noqa: BLE001
        return False, str(e)


def load_staff(person_id: int, api_key: str) -> dict:
    req = urllib.request.Request(
        f"https://kinopoiskapiunofficial.tech/api/v1/staff/{person_id}",
        headers={"X-API-KEY": api_key},
    )
    with urllib.request.urlopen(req, timeout=60) as resp:
        return json.loads(resp.read())


def build_one(director: dict, base: str, api_key: str, cache: dict[int, dict]) -> dict:
    staff = load_staff(director["person_id"], api_key)
    person_id = int(director["person_id"])
    cover_url = f"https://kinopoiskapiunofficial.tech/images/actor_posters/kp/{person_id}.jpg"

    candidates: list[tuple[int, str]] = []
    seen: set[int] = set()
    for row in staff.get("films") or []:
        if row.get("professionKey") != "DIRECTOR":
            continue
        kid = int(row["filmId"])
        if kid in seen:
            continue
        seen.add(kid)
        title = (row.get("nameRu") or row.get("nameEn") or "").strip()
        candidates.append((kid, title))

    kept: list[dict] = []
    skipped: list[dict] = []

    for kid, title in sorted(candidates, key=lambda x: x[0]):
        meta = fetch_film(base, api_key, kid, cache)
        time.sleep(0.12)
        reason = should_skip(kid, title, meta)
        if reason:
            skipped.append(
                {
                    "kinopoisk_id": kid,
                    "title": title or meta.get("nameRu") or meta.get("nameEn"),
                    "reason": reason,
                }
            )
            continue
        film = enrich_film(meta, kid)
        poster = film.get("poster_url") or ""
        if NO_POSTER in poster:
            skipped.append({"kinopoisk_id": kid, "title": film["title"], "reason": "no_real_poster"})
            continue
        pok, pstat = head_ok(poster, api_key)
        if not pok:
            skipped.append(
                {"kinopoisk_id": kid, "title": film["title"], "reason": f"poster_head_{pstat}"}
            )
            continue
        if not re.search(rf"/kp/{kid}\.jpg", poster):
            skipped.append(
                {"kinopoisk_id": kid, "title": film["title"], "reason": "poster_url_mismatch"}
            )
            continue
        kept.append(film)

    kept.sort(key=lambda x: (-(x["year"] or 0), x["title"].lower()))
    return {
        "slug": director["slug"],
        "title": director["title"],
        "description": director["description"],
        "person_id": person_id,
        "cover_url": cover_url,
        "films": kept,
        "_stats": {
            "director_credits": len(candidates),
            "kept": len(kept),
            "skipped": len(skipped),
        },
        "_skipped": skipped,
    }


def main() -> int:
    api_key = os.environ.get("KINOPOISK_API_KEY", "").strip()
    base = os.environ.get(
        "KINOPOISK_API_BASE_URL", "https://kinopoiskapiunofficial.tech/api"
    ).strip()
    if not api_key:
        print("KINOPOISK_API_KEY required", file=sys.stderr)
        return 2

    cache: dict[int, dict] = {}
    out_directors: list[dict] = []
    audit: dict = {}

    for spec in DIRECTORS:
        built = build_one(spec, base, api_key, cache)
        print(
            f"{built['slug']}: kept {built['_stats']['kept']}, skipped {built['_stats']['skipped']}",
            flush=True,
        )
        audit[built["slug"]] = {
            "stats": built.pop("_stats"),
            "skipped": built.pop("_skipped"),
        }
        out_directors.append(built)

    out_path = GEN / "directors_bergman_cameron_kinopoisk.json"
    out_path.write_text(
        json.dumps({"directors": out_directors}, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    audit_path = GEN / "directors_bergman_cameron_audit.json"
    audit_path.write_text(json.dumps(audit, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"wrote {out_path}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
