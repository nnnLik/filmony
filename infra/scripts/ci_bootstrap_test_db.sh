#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export FILMONY_REPO_ROOT="$ROOT"
exec bash "$ROOT/apps/backend-go/scripts/ci_bootstrap_test_db.sh"
