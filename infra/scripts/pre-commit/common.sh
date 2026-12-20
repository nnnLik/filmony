#!/usr/bin/env bash
# Shared helpers for local pre-commit hooks (host Go/npm preferred; Docker fallback for Go).
set -euo pipefail

filmony_repo_root() {
	cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd
}

precommit_backend_go_env() {
	local root
	root="$(filmony_repo_root)"
	# shellcheck disable=SC1091
	source "$root/infra/scripts/backend-go-common.sh"
	load_backend_go_env
	export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.12}"
	if command -v go >/dev/null 2>&1; then
		export BACKEND_GO_DOCKER=0
	else
		export BACKEND_GO_DOCKER=1
	fi
}

precommit_run_backend_go() {
	precommit_backend_go_env
	run_backend_go_tool "$1"
}

precommit_frontend_dir() {
	local root
	root="$(filmony_repo_root)"
	cd "$root/apps/frontend"
}

precommit_frontend_ensure_deps() {
	precommit_frontend_dir
	if [[ ! -d node_modules ]]; then
		echo 'pre-commit frontend: installing npm deps (npm ci)…' >&2
		npm ci
	fi
}
