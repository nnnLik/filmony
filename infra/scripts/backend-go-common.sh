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
	if [[ -z "${BACKEND_GO_DOCKER:-}" ]]; then
		if command -v go >/dev/null 2>&1; then
			export BACKEND_GO_DOCKER=0
		else
			export BACKEND_GO_DOCKER=1
		fi
	fi
	# shellcheck disable=SC1091
	source "$root/infra/scripts/rewrite-homelab-db-urls.sh"
	rewrite_homelab_db_urls_for_host
}

run_backend_go_tool() {
	local root cmd
	root="$(backend_go_repo_root)"
	load_backend_go_env
	cmd="$1"
	if [[ "${BACKEND_GO_DOCKER:-1}" == "1" ]]; then
		# bash -c (not -lc): login shells can strip PATH and hide go/psql from the go-base image.
		docker compose -f "$root/docker-compose.yml" --profile tools run --rm -T --remove-orphans \
			-e BACKEND_GO_DOCKER=1 \
			-e DATABASE_URL -e DATABASE_TEST_URL -e INTEGRATION_DB_SCHEMA \
			-e AUTH_JWT_SECRET -e REDIS_URL -e CELERY_BROKER_URL \
			-e SKIP_SCHEMA_RESET -e SKIP_ENSURE_FILMONY_TEST_DATABASE \
			-e INTEGRATION_RECREATE_TEST_DB \
			-e INTEGRATION_SKIP_SEED_MIGRATIONS -e INTEGRATION_BOOTSTRAP_SKIP_IF_READY \
			-e INTEGRATION_BOOTSTRAP_FORCE -e INTEGRATION_BOOTSTRAP_STAMP_FILE \
			-e BACKEND_TEST_QUIET_HTTP \
			-e HOMELAB_PG_SUPERUSER -e HOMELAB_PG_SUPERPASS \
			backend-go-tool bash -c "set -euo pipefail; $cmd"
	else
		cd "$root/apps/backend-go"
		export GOTOOLCHAIN="${GOTOOLCHAIN:-go1.26.12}"
		# Non-login shell: avoid sourcing ~/.profile (e.g. stale uv paths in /tmp).
		bash -c "$cmd"
	fi
}
