#!/usr/bin/env python3
"""Deprecated wrapper — use infra/scripts/prod_benchmark_get_endpoints.sh or filmony-cli.

Go implementation: filmony-cli benchmark get-endpoints
Matches short/full profiles and 45s timeout from the original FastAPI in-process script,
but uses HTTP against the running filmony-api (feed/global included; SSE events skipped).
"""
from __future__ import annotations

import sys
from pathlib import Path

def main() -> None:
    sh = Path(__file__).resolve().with_name("prod_benchmark_get_endpoints.sh")
    print(
        "Python ASGI benchmark is retired. Run:\n"
        f"  {sh}\n"
        "or: docker exec filmony-backend filmony-cli benchmark get-endpoints ...",
        file=sys.stderr,
    )
    raise SystemExit(2)


if __name__ == "__main__":
    main()