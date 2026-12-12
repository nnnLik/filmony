#!/usr/bin/env bash
set -euo pipefail

backend_go_repo_root() {
	cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd
}

load_backend_go_env() {
	local root
	root="$(backend_go_repo_root)"
	export FILMONY_REPO_ROOT="$root"
	if [[ -f "$root/vars/.env.development" ]]; then
		set -a
		# shellcheck disable=SC1091
		source "$root/vars/.env.development"
		set +a
	fi
	if [[ -f "$root/vars/.env.development.local" ]]; then
		set -a
		# shellcheck disable=SC1091
		source "$root/vars/.env.development.local"
		set +a
	fi
	export DATABASE_TEST_URL="${DATABASE_TEST_URL:-${DATABASE_URL:-}}"
}

run_backend_go_tool() {
	local root cmd
	root="$(backend_go_repo_root)"
	cmd="$1"
	if [[ "${BACKEND_GO_DOCKER:-1}" == "1" ]]; then
		docker compose -f "$root/docker-compose.yml" --profile tools run --rm -T backend-go-tool bash -lc "$cmd"
	else
		cd "$root/apps/backend-go"
		export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.12}"
		bash -lc "$cmd"
	fi
}