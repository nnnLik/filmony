#!/usr/bin/env bash
# Rewrite homelab-postgres host to 127.0.0.1:COMPOSE_PG_PORT for commands on the Mac/host.
# Inside Docker (BACKEND_GO_DOCKER=1) URLs stay homelab-postgres — same homelab-infra-network.
set -euo pipefail

rewrite_homelab_db_urls_for_host() {
	if [[ "${BACKEND_GO_DOCKER:-1}" == "1" ]]; then
		return 0
	fi
	if [[ "${SKIP_DATABASE_URL_HOST_REWRITE:-0}" == "1" ]]; then
		return 0
	fi
	local port="${COMPOSE_PG_PORT:-15432}"
	local needle='@homelab-postgres:5432'
	local repl="@127.0.0.1:${port}"
	if [[ "${DATABASE_URL:-}" == *"${needle}"* ]]; then
		export DATABASE_URL="${DATABASE_URL//${needle}/${repl}}"
	fi
	if [[ "${DATABASE_TEST_URL:-}" == *"${needle}"* ]]; then
		export DATABASE_TEST_URL="${DATABASE_TEST_URL//${needle}/${repl}}"
	fi
}
