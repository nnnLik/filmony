#!/usr/bin/env python3
"""Trim local OST sources to ~50s year-recap loops.

Inputs live in frontend/public/audio/year-recap/personal/ (gitignored).
"""
from __future__ import annotations

import re
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path

LOOP_SEC = 50.0
FADE_IN = 2.0
FADE_OUT = 3.0
OUT_RATE = 44100
OUT_BITRATE = "128k"

_REPO = Path(__file__).resolve().parents[1]
PERSONAL = _REPO / "frontend" / "public" / "audio" / "year-recap" / "personal"
RAW = PERSONAL / "raw"
LOOPS = PERSONAL / "loops"


@dataclass(frozen=True)
class Source:
    raw_name: str
    loop_name: str
    start_sec: float | None = None  # None → auto-pick for long scores


# start_sec hints: iconic moment; None triggers loudness scan (30s window step 15s)
SOURCES: list[Source] = [
    Source("amazing-digital-circus_theme-from-tadc.aac", "amazing-digital-circus_theme.mp3", 0.0),
    Source("chamgyoyuk_burning-petals.mp3", "chamgyoyuk_burning-petals.mp3", 45.0),
    Source("come-and-see_ride-of-the-valkyries.mp3", "come-and-see_valkyries.mp3", 55.0),
    Source(
        "come-and-see_yanchenko-score-full.mp3",
        "come-and-see_yanchenko-organ-theme.mp3",
        1245.0,
    ),
    Source("gravity-falls_main-title.mp3", "gravity-falls_theme.mp3", 0.0),
    Source("how-to-train-your-dragon_test-drive.mp3", "how-to-train-your-dragon_test-drive.mp3", 72.0),
    Source("how-to-train-your-dragon_this-is-berk.aac", "how-to-train-your-dragon_this-is-berk.mp3", 0.0),
    Source("seven-samurai_main-theme.mp3", "seven-samurai_theme.mp3", 118.0),
    Source("smeshariki_marafonec.mp3", "smeshariki_marafonec.mp3", 52.0),
    Source("star-wars_main-title-and-escape.mp3", "star-wars_main-title.mp3", 8.0),
    Source("taxi-driver_main-title.aac", "taxi-driver_main-title.mp3", 0.0),
    Source("the-conjuring-2_ost-clip.aac", "the-conjuring-2_theme.mp3", 4.0),
    Source("the-grinch_youre-a-mean-one.mp3", "the-grinch_mean-one.mp3", 12.0),
    Source("the-hobbit_misty-mountains.aac", "the-hobbit_misty-mountains.mp3", 68.0),
]


def probe_duration(path: Path) -> float:
    out = subprocess.check_output(
        [
            "ffprobe",
            "-v",
            "error",
            "-show_entries",
            "format=duration",
            "-of",
            "csv=p=0",
            str(path),
        ],
        text=True,
    ).strip()
    return float(out)


def mean_volume_db(path: Path, start: float, dur: float) -> float:
    proc = subprocess.run(
        [
            "ffmpeg",
            "-hide_banner",
            "-loglevel",
            "error",
            "-ss",
            f"{start:.3f}",
            "-t",
            f"{dur:.3f}",
            "-i",
            str(path),
            "-af",
            "volumedetect",
            "-f",
            "null",
            "-",
        ],
        capture_output=True,
        text=True,
    )
    text = proc.stderr
    m = re.search(r"mean_volume:\s*([-\d.]+)\s*dB", text)
    if not m:
        return -100.0
    return float(m.group(1))


def pick_start_auto(path: Path, duration: float) -> float:
    if duration > 1200:
        window = 45.0
        step = 60.0
    else:
        window = 30.0
        step = 15.0
    last_start = max(0.0, duration - LOOP_SEC)
    best_start = 0.0
    best_score = -1e9
    start = 0.0
    while start <= last_start:
        mean_db = mean_volume_db(path, start, min(window, duration - start))
        # Prefer audible but not crushed; penalize near-silence and clipping band
        score = mean_db
        if mean_db < -45:
            score -= 20
        if mean_db > -6:
            score -= 10
        if score > best_score:
            best_score = score
            best_start = start
        start += step
    return min(best_start, max(0.0, duration - LOOP_SEC))


def export_loop(src: Path, dst: Path, start: float) -> None:
    fade_out_start = max(0.0, LOOP_SEC - FADE_OUT)
    af = (
        f"afade=t=in:st=0:d={FADE_IN},"
        f"afade=t=out:st={fade_out_start}:d={FADE_OUT},"
        f"aresample={OUT_RATE}"
    )
    subprocess.run(
        [
            "ffmpeg",
            "-hide_banner",
            "-y",
            "-loglevel",
            "error",
            "-ss",
            f"{start:.3f}",
            "-t",
            f"{LOOP_SEC:.3f}",
            "-i",
            str(src),
            "-af",
            af,
            "-ac",
            "2",
            "-b:a",
            OUT_BITRATE,
            str(dst),
        ],
        check=True,
    )


def main() -> int:
    LOOPS.mkdir(parents=True, exist_ok=True)
    missing: list[str] = []
    for spec in SOURCES:
        src = RAW / spec.raw_name
        if not src.is_file():
            missing.append(spec.raw_name)
            continue
        duration = probe_duration(src)
        if duration <= LOOP_SEC + 1:
            start = 0.0
        elif spec.start_sec is not None:
            start = min(spec.start_sec, max(0.0, duration - LOOP_SEC))
        else:
            start = pick_start_auto(src, duration)
        dst = LOOPS / spec.loop_name
        print(f"{spec.loop_name}: start={start:.1f}s (dur={duration:.1f}s)")
        export_loop(src, dst, start)
    if missing:
        print("Missing raw:", ", ".join(missing), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())