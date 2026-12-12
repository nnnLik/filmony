#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/backend-go-common.sh"

mode="${1:-all}"
shift || true

normalize_pytest_target() {
	local raw="$1"
	local pkg="" run=""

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
	./tests/* | tests/* | ./internal/* | internal/*)
		pkg="${raw#./}"
		[[ "$pkg" == tests/* || "$pkg" == internal/* ]] && pkg="./${pkg}" || pkg="./${pkg}"
		;;
	*)
		pkg="$raw"
		;;
	esac

	if [[ -n "$run" ]]; then
		local goName
		goName="$(python3 -c "import sys; p=sys.argv[1]; print(''.join(w.capitalize() for w in p.split('_')))" "$run")"
		echo "go test -count=1 -run ${goName} ${pkg}"
	else
		echo "go test -count=1 ${pkg}"
	fi
}

run_tests() {
	load_backend_go_env
	run_backend_go_tool "$1"
}

case "$mode" in
all)
	run_tests 'go test ./...'
	;;
unit)
	run_tests 'pkgs=$(go list ./... | grep -v /tests/integration || true); if [[ -n "$pkgs" ]]; then go test -count=1 $pkgs; fi'
	;;
integration)
	run_tests 'if [[ "${SKIP_SCHEMA_RESET:-}" != "1" ]]; then bash "${FILMONY_REPO_ROOT}/infra/scripts/ci_bootstrap_test_db.sh"; fi; go test -count=1 ./tests/integration/...'
	;;
one)
	if [[ $# -lt 1 || -z "${1:-}" ]]; then
		echo 'usage: backend-go-test.sh one <package-or-legacy-pytest-target>' >&2
		exit 1
	fi
	run_tests "$(normalize_pytest_target "$1")"
	;;
*)
	echo "unknown mode: $mode" >&2
	exit 1
	;;
esac
