#!/usr/bin/env bash
set -euo pipefail
# shellcheck disable=SC1091
source "$(dirname "$0")/common.sh"

echo 'pre-commit backend-go: unit tests…' >&2
precommit_run_backend_go 'pkgs=$(go list ./... | grep -v /tests/integration || true); if [[ -z "$pkgs" ]]; then exit 0; fi; go test -count=1 $pkgs'

if [[ -z "${DATABASE_TEST_URL:-}" ]]; then
	echo 'pre-commit backend-go: skip integration tests (DATABASE_TEST_URL unset)' >&2
	exit 0
fi
if [[ "${DATABASE_TEST_URL}" == *homelab-postgres* ]] && ! (getent hosts homelab-postgres >/dev/null 2>&1 || ping -c 1 -W 1 homelab-postgres >/dev/null 2>&1); then
	echo 'pre-commit backend-go: skip integration tests (homelab-postgres unreachable on host)' >&2
	exit 0
fi

echo 'pre-commit backend-go: integration tests…' >&2
root="$(filmony_repo_root)"
export SKIP_SCHEMA_RESET=1
bash "$root/infra/scripts/backend-go-test.sh" integration
