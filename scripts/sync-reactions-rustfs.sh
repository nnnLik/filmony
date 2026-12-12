#!/usr/bin/env bash
set -euo pipefail
source "$(dirname "$0")/backend-go-common.sh"

load_backend_go_env

ARGS=()
if [[ "${WITH_DB:-0}" == "1" || "${WITH_DB}" == "true" || "${WITH_DB}" == "yes" ]]; then
	if [[ "${SKIP_DATABASE_URL_HOST_REWRITE:-0}" != "1" && "${DATABASE_URL:-}" == *"@homelab-postgres:5432"* ]]; then
		export DATABASE_URL="${DATABASE_URL//@homelab-postgres:5432/@127.0.0.1:${COMPOSE_PG_PORT:-15432}/}"
		echo "sync-reactions-rustfs: DATABASE_URL -> 127.0.0.1:${COMPOSE_PG_PORT:-15432} для запуска с хоста" >&2
	fi
	ARGS+=(--sync-db)
fi

run_backend_go_tool "go run ./cmd/filmony-cli reactions sync-rustfs --emoji-root /repo/emoji ${ARGS[*]} $*"
