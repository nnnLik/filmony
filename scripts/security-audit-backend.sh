#!/usr/bin/env bash
# Audit backend lockfile with `uv audit`. Exit 0 always (advisory / non-blocking).
# Requires a uv build that supports the `audit` subcommand (uv >= 0.13.10).
set -u
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT/backend"

if ! command -v uv >/dev/null 2>&1 || ! uv audit --help >/dev/null 2>&1; then
  echo 'security-audit-backend: uv with `audit` not found; install uv >= 0.13.10 (e.g. `uv self update`); skip' >&2
  exit 0
fi

set +e
uv audit --frozen --preview-features audit-command \
  --ignore-until-fixed PYSEC-2026-4405 \
  --ignore-until-fixed PYSEC-2026-4403 \
  --ignore-until-fixed PYSEC-2026-4406
status=$?
set -e

if [[ "$status" -eq 0 ]]; then
  echo 'security-audit-backend: no known vulnerabilities'
else
  echo "security-audit-backend: audit finished with findings (exit ${status}; non-blocking)" >&2
fi
exit 0