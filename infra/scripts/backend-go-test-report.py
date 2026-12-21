#!/usr/bin/env python3
"""Format `go test -json` for readable terminal output and a final summary."""

from __future__ import annotations

import argparse
import json
import sys
import time
from dataclasses import dataclass, field


@dataclass
class TestResult:
    name: str
    elapsed: float = 0.0
    output: list[str] = field(default_factory=list)


def short_pkg(import_path: str) -> str:
    if "/apps/backend-go/" in import_path:
        return import_path.split("/apps/backend-go/", 1)[-1]
    if import_path.startswith("github.com/filmony/filmony/backend-go/"):
        return import_path.replace("github.com/filmony/filmony/backend-go/", "")
    return import_path


def fmt_duration(seconds: float) -> str:
    if seconds < 1:
        return f"{seconds * 1000:.0f}ms"
    return f"{seconds:.2f}s"


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--label", default="tests", help="Suite name for the summary header")
    args = parser.parse_args()

    tests: dict[str, TestResult] = {}
    status: dict[str, str] = {}
    order: list[str] = []
    packages: dict[str, str] = {}  # import path -> result pass|fail
    suite_start = time.monotonic()
    build_failed: list[str] = []

    for raw_line in sys.stdin:
        raw_line = raw_line.strip()
        if not raw_line:
            continue
        try:
            ev = json.loads(raw_line)
        except json.JSONDecodeError:
            print(raw_line, file=sys.stderr)
            continue

        pkg = ev.get("Package", "")
        action = ev.get("Action", "")
        test_name = ev.get("Test", "")

        if action == "output" and not test_name:
            msg = ev.get("Output", "")
            if msg.strip():
                print(msg, end="" if msg.endswith("\n") else "\n", file=sys.stderr)

        if action == "run" and test_name:
            if test_name not in tests:
                tests[test_name] = TestResult(name=test_name)
                order.append(test_name)

        if action == "output" and test_name:
            tests.setdefault(test_name, TestResult(name=test_name))
            if test_name not in order:
                order.append(test_name)
            tests[test_name].output.append(ev.get("Output", ""))

        if action in ("pass", "fail", "skip") and test_name:
            tr = tests.setdefault(test_name, TestResult(name=test_name))
            if test_name not in order:
                order.append(test_name)
            tr.elapsed = float(ev.get("Elapsed", 0) or 0)
            status[test_name] = action

        if action == "pass" and not test_name and pkg:
            packages[pkg] = "pass"
        if action == "fail" and not test_name and pkg:
            packages[pkg] = "fail"
            build_failed.append(pkg)

    passed = [t for t in order if status.get(t) == "pass"]
    failed = [t for t in order if status.get(t) == "fail"]
    skipped = [t for t in order if status.get(t) == "skip"]

    # Package-level failure without per-test events
    for pkg in build_failed:
        sp = short_pkg(pkg)
        print(f"\n▶ {args.label}  {sp}  (package failed to compile/run)", file=sys.stderr)

    print(f"\n▶ {args.label}", flush=True)
    for name in order:
        tr = tests[name]
        st = status.get(name)
        if st == "skip":
            print(f"  ○ {name}  skipped")
            continue
        if st == "fail":
            print(f"  ✗ {name}  ({fmt_duration(tr.elapsed)})")
            for chunk in tr.output:
                for line in chunk.splitlines():
                    line = line.rstrip()
                    if line:
                        print(f"      {line}")
            continue
        print(f"  ✓ {name}  ({fmt_duration(tr.elapsed)})")

    elapsed = time.monotonic() - suite_start
    print()
    print("─" * 56)
    print(
        f"Итог: {args.label} — "
        f"{len(passed)} passed, {len(failed)} failed, {len(skipped)} skipped "
        f"({fmt_duration(elapsed)})"
    )
    if failed:
        print("Провалены:")
        for name in failed:
            print(f"  • {name}")
    if build_failed:
        print("Пакеты с ошибкой сборки/запуска:")
        for pkg in build_failed:
            print(f"  • {short_pkg(pkg)}")
    print("─" * 56)

    if failed or build_failed:
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
