"""Catalog of year-recap film loops stored in RustFS.

One Kinopoisk id maps to one object. Several ids may share a loop file
(same cue uploaded under each key).
"""

from __future__ import annotations

import json
from dataclasses import dataclass
from functools import lru_cache
from pathlib import Path

from conf import settings

YEAR_RECAP_MUSIC_KEY_PREFIX = 'year_recap_music/v1/'
YEAR_RECAP_MUSIC_CACHE_CONTROL = 'public, max-age=31536000, immutable'
_CATALOG_PATH = Path(__file__).resolve().parents[1] / 'data' / 'year_recap_film_music.json'


@dataclass(frozen=True, slots=True)
class FilmMusicEntry:
    kinopoisk_id: int
    loop_filename: str
    title: str
    source_note: str
    start_sec: float

    @property
    def asset_key(self) -> str:
        return f'{YEAR_RECAP_MUSIC_KEY_PREFIX}{self.kinopoisk_id}.mp3'


@lru_cache(maxsize=1)
def film_music_by_kinopoisk_id() -> dict[int, FilmMusicEntry]:
    raw = json.loads(_CATALOG_PATH.read_text(encoding='utf-8'))
    entries: dict[int, FilmMusicEntry] = {}
    for item in raw:
        entry = FilmMusicEntry(
            kinopoisk_id=int(item['kinopoisk_id']),
            loop_filename=str(item['loop_filename']),
            title=str(item['title']),
            source_note=str(item['source_note']),
            start_sec=float(item['start_sec']),
        )
        entries[entry.kinopoisk_id] = entry
    return entries


def soundtrack_payload_for_kinopoisk(kinopoisk_id: int | None) -> dict[str, object] | None:
    """Slide soundtrack dict, or None when the film has no licensed loop."""
    if kinopoisk_id is None:
        return None
    entry = film_music_by_kinopoisk_id().get(int(kinopoisk_id))
    if entry is None:
        return None
    url = resolve_year_recap_music_url(entry.kinopoisk_id)
    if url is None:
        return None
    return {
        'url': url,
        'title': entry.title,
        'kinopoisk_id': entry.kinopoisk_id,
    }


def resolve_year_recap_music_url(kinopoisk_id: int) -> str | None:
    """Public URL for a catalogued loop.

    When RustFS is configured the client uses the API proxy (cache headers
    we control). Otherwise fall back to the public media base, then the proxy
    path so snapshots stay stable in tests.
    """
    if kinopoisk_id not in film_music_by_kinopoisk_id():
        return None
    internal = settings.reaction_media.rustfs_internal_base_url.strip()
    if internal:
        return f'/api/year-recap/music/{kinopoisk_id}.mp3'
    base = settings.reaction_media.public_base_url.strip().rstrip('/')
    if base:
        return f'{base}/{YEAR_RECAP_MUSIC_KEY_PREFIX}{kinopoisk_id}.mp3'
    return f'/api/year-recap/music/{kinopoisk_id}.mp3'
