#!/usr/bin/env python3
"""Deprecated wrapper — use: make sync-reactions-rustfs or scripts/sync-reactions-rustfs.sh"""
from __future__ import annotations

import subprocess
import sys
from pathlib import Path


def main() -> int:
    root = Path(__file__).resolve().parents[1]
    argv = [str(root / "scripts" / "sync-reactions-rustfs.sh")]
    for a in sys.argv[1:]:
        if a == "--sync-db":
            continue
        argv.append(a)
    if "--sync-db" in sys.argv[1:]:
        import os

        os.environ["WITH_DB"] = "1"
    proc = subprocess.run(argv, cwd=root)
    return int(proc.returncode)


if __name__ == "__main__":
    raise SystemExit(main())
