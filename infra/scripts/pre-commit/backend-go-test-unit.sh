#!/usr/bin/env bash
set -euo pipefail
# shellcheck disable=SC1091
source "$(dirname "$0")/common.sh"

precommit_run_backend_go 'pkgs=$(go list ./... | grep -v /tests/integration || true); if [[ -z "$pkgs" ]]; then exit 0; fi; go test -count=1 $pkgs'
