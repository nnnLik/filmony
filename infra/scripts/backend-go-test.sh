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
		tags="-tags=integration"
	fi
	if [[ -n "$run" ]]; then
		local goName
		goName="$(python3 -c "import sys; p=sys.argv[1]; print(''.join(w.capitalize() for w in p.split('_')))" "$run")"
		echo "go test ${tags} -json -count=1 -run ${goName} ${pkg}"
	else
		echo "go test ${tags} -json -count=1 ${pkg}"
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
	export BACKEND_TEST_QUIET_HTTP="${BACKEND_TEST_QUIET_HTTP:-1}"
}

run_tests() {
	load_backend_go_env
	run_backend_go_tool "$1"
}

unit_go_test_cmd='pkgs=$(go list ./... | grep -v /tests/integration || true); if [[ -n "$pkgs" ]]; then set -o pipefail; go test -json -count=1 $pkgs | python3 "${FILMONY_REPO_ROOT}/infra/scripts/backend-go-test-report.py" --label unit; fi'

integration_go_test_cmd='if [[ "${SKIP_SCHEMA_RESET:-}" != "1" ]]; then echo ">>> bootstrap db/schema.sql → ${DATABASE_TEST_URL} (schema ${INTEGRATION_DB_SCHEMA:-public})" >&2; bash "${FILMONY_REPO_ROOT}/infra/scripts/ci_bootstrap_test_db.sh"; fi; export SKIP_SCHEMA_RESET=1; echo ">>> integration tests (quiet HTTP logs)" >&2; set -o pipefail; go test -json -count=1 -tags=integration -p 2 ./tests/integration/... | python3 "${FILMONY_REPO_ROOT}/infra/scripts/backend-go-test-report.py" --label integration'

print_overall() {
	local unit_rc="${1:-0}" int_rc="${2:-0}"
	echo ""
	echo "════════════════════════════════════════════════════════"
	if [[ "$unit_rc" -eq 0 && "$int_rc" -eq 0 ]]; then
		echo "✅ Итог overall: unit и integration — OK"
	else
		echo "❌ Итог overall:"
		[[ "$unit_rc" -ne 0 ]] && echo "   • unit — есть падения"
		[[ "$int_rc" -ne 0 ]] && echo "   • integration — есть падения"
	fi
	echo "════════════════════════════════════════════════════════"
}

case "$mode" in
all)
	bash "$(dirname "$0")/ensure-homelab-postgres.sh"
	integration_env
	unit_rc=0
	int_rc=0
	run_tests "$unit_go_test_cmd" || unit_rc=$?
	run_tests "$integration_go_test_cmd" || int_rc=$?
	print_overall "$unit_rc" "$int_rc"
	[[ "$unit_rc" -eq 0 && "$int_rc" -eq 0 ]]
	;;
unit)
	run_tests "$unit_go_test_cmd"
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
		export BACKEND_TEST_QUIET_HTTP="${BACKEND_TEST_QUIET_HTTP:-1}"
	fi
	cmd="$(normalize_test_target "$1")"
	# shellcheck disable=SC2086
	run_tests "set -o pipefail; $cmd | python3 \"\${FILMONY_REPO_ROOT}/infra/scripts/backend-go-test-report.py\" --label one"
	;;
*)
	echo "unknown mode: $mode" >&2
	exit 1
	;;
esac
