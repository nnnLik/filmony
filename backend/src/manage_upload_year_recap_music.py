"""Upload year-recap film loops to RustFS.

  docker exec -w /opt/app/src filmony-backend \\
    uv run python manage_upload_year_recap_music.py --loops-dir /path/to/loops

Objects: year_recap_music/v1/{kinopoisk_id}.mp3
Cache-Control: public, max-age=31536000, immutable
"""

from __future__ import annotations

import argparse
from pathlib import Path

from const.year_recap_film_music import (
    YEAR_RECAP_MUSIC_CACHE_CONTROL,
    film_music_by_kinopoisk_id,
)
from core.rustfs_s3_client import RustfsS3Client


def main() -> int:
    parser = argparse.ArgumentParser(description='Upload year recap music loops to RustFS')
    parser.add_argument('--loops-dir', type=Path, required=True)
    parser.add_argument('--dry-run', action='store_true')
    args = parser.parse_args()
    loops_dir: Path = args.loops_dir
    if not loops_dir.is_dir():
        print(f'missing loops dir: {loops_dir}')
        return 1

    client = None if args.dry_run else RustfsS3Client.try_build_from_settings()
    if client is None and not args.dry_run:
        print('RustFS is not configured')
        return 1

    uploaded: set[str] = set()
    for entry in film_music_by_kinopoisk_id().values():
        src = loops_dir / entry.loop_filename
        if not src.is_file():
            print(f'missing {src.name} for kp {entry.kinopoisk_id}')
            return 1
        key = entry.asset_key
        if args.dry_run:
            print(f'dry-run {src.name} -> {key}')
            continue
        assert client is not None
        body = src.read_bytes()
        client.put_object(
            key,
            body,
            'audio/mpeg',
            cache_control=YEAR_RECAP_MUSIC_CACHE_CONTROL,
        )
        uploaded.add(key)
        print(f'uploaded {key} ({len(body)} bytes) from {src.name}')

    print(f'done: {len(uploaded)} objects')
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
