#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/backend-go-common.sh"

mode="${1:-all}"
shift || true

normalize_test_target() {
	local raw="$1"
	local pkg="" run=""

	# Legacy pytest-style "path::test_name" still accepted for make backend-test-one.
	if [[ "$raw" == *"::"* ]]; then
		run="${raw#*::}"
		run="${run#test_}"
		raw="${raw%%::*}"
	fi

	raw="${raw%.py}"
	case "$raw" in
	src/tests/integration/*)
		pkg="./tests/integration"
		;;
	src/tests/unit/*)
		local rest="${raw#src/tests/unit/}"
		rest="${rest%/test_*}"
		rest="${rest#services/}"
		pkg="./internal/${rest}"
		;;
	./tests/integration/* | tests/integration/*)
		pkg="./tests/integration"
		;;
	./tests/* | tests/* | ./internal/* | internal/*)
		pkg="${raw#./}"
		[[ "$pkg" == tests/* || "$pkg" == internal/* ]] && pkg="./${pkg}" || pkg="./${pkg}"
		;;
	*)
		pkg="$raw"
		;;
	esac

	local tags=""
	if [[ "$pkg" == *tests/integration* ]]; then
		pkg="./tests/integration"
		tags="-tags=integration -v"
	fi
	if [[ -n "$run" ]]; then
		local goName
		goName="$(python3 -c "import sys; p=sys.argv[1]; print(''.join(w.capitalize() for w in p.split('_')))" "$run")"
		echo "go test ${tags} -count=1 -run ${goName} ${pkg}"
	else
		echo "go test ${tags} -count=1 ${pkg}"
	fi
}

integration_env() {
	load_backend_go_env
	# Postgres/Redis live on homelab-infra Docker network — run tests in backend-go-tool, not on the Mac host.
	export BACKEND_GO_DOCKER=1
	export INTEGRATION_DB_SCHEMA="${INTEGRATION_DB_SCHEMA:-public}"
	export AUTH_JWT_SECRET="${AUTH_JWT_SECRET:-development-only-change-me-32chars!!}"
	export REDIS_URL="${REDIS_URL:-${CELERY_BROKER_URL:-redis://homelab-redis:6379/15}}"
	export SKIP_ENSURE_FILMONY_TEST_DATABASE=1
	export INTEGRATION_SKIP_SEED_MIGRATIONS="${INTEGRATION_SKIP_SEED_MIGRATIONS:-1}"
}

run_tests() {
	load_backend_go_env
	run_backend_go_tool "$1"
}

integration_go_test_cmd='if [[ "${SKIP_SCHEMA_RESET:-}" != "1" ]]; then echo ">>> bootstrap db/schema.sql → ${DATABASE_TEST_URL} (schema ${INTEGRATION_DB_SCHEMA:-public})" >&2; bash "${FILMONY_REPO_ROOT}/infra/scripts/ci_bootstrap_test_db.sh"; fi; export SKIP_SCHEMA_RESET=1; echo ">>> go test -tags=integration -v ./tests/integration/..." >&2; go test -tags=integration -v -count=1 -p 2 ./tests/integration/...'

case "$mode" in
all)
	bash "$(dirname "$0")/ensure-homelab-postgres.sh"
	integration_env
	run_tests 'pkgs=$(go list ./... | grep -v /tests/integration || true); if [[ -n "$pkgs" ]]; then go test -count=1 $pkgs; fi; '"$integration_go_test_cmd"
	;;
unit)
	run_tests 'pkgs=$(go list ./... | grep -v /tests/integration || true); if [[ -n "$pkgs" ]]; then go test -count=1 $pkgs; fi'
	;;
integration)
	bash "$(dirname "$0")/ensure-homelab-postgres.sh"
	integration_env
	echo ">>> DATABASE_TEST_URL=${DATABASE_TEST_URL}" >&2
	echo ">>> INTEGRATION_DB_SCHEMA=${INTEGRATION_DB_SCHEMA}" >&2
	run_tests "$integration_go_test_cmd"
	;;
one)
	if [[ $# -lt 1 || -z "${1:-}" ]]; then
		echo 'usage: backend-go-test.sh one <./tests/integration/... or -run TestName>' >&2
		exit 1
	fi
	if [[ "$1" == *tests/integration* ]]; then
		bash "$(dirname "$0")/ensure-homelab-postgres.sh"
		integration_env
		bash "$(dirname "$0")/ci_bootstrap_test_db.sh"
		export SKIP_SCHEMA_RESET=1
	fi
	run_tests "$(normalize_test_target "$1")"
	;;
*)
	echo "unknown mode: $mode" >&2
	exit 1
	;;
esac
