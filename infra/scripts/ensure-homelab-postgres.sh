#!/usr/bin/env bash
# Ensures homelab-infra Postgres is up and accepting connections (dev: 127.0.0.1:15432).
set -euo pipefail

HOMELAB_INFRA_ROOT="${HOMELAB_INFRA_ROOT:-$HOME/Projects/github/homelab-infra}"
COMPOSE_PG_PORT="${COMPOSE_PG_PORT:-15432}"
PGUSER="${PGUSER:-filmony}"
PGDATABASE="${PGDATABASE:-filmony}"

postgres_healthy() {
	docker inspect homelab-postgres --format '{{.State.Health.Status}}' 2>/dev/null | grep -q healthy \
		|| docker inspect homelab-postgres --format '{{.State.Running}}' 2>/dev/null | grep -q true
}

wait_port() {
	local i
	for i in $(seq 1 30); do
		if command -v pg_isready >/dev/null 2>&1; then
			pg_isready -h 127.0.0.1 -p "$COMPOSE_PG_PORT" -U "$PGUSER" -d "$PGDATABASE" >/dev/null 2>&1 && return 0
		elif command -v psql >/dev/null 2>&1; then
			PGPASSWORD="${PGPASSWORD:-filmony}" psql -h 127.0.0.1 -p "$COMPOSE_PG_PORT" -U "$PGUSER" -d "$PGDATABASE" -c 'SELECT 1' >/dev/null 2>&1 && return 0
		else
			nc -z 127.0.0.1 "$COMPOSE_PG_PORT" >/dev/null 2>&1 && return 0
		fi
		sleep 1
	done
	return 1
}

if postgres_healthy && wait_port; then
	exit 0
fi

echo "ensure-homelab-postgres: starting homelab-infra (expected: homelab-postgres on 127.0.0.1:${COMPOSE_PG_PORT})…" >&2
if [[ ! -f "$HOMELAB_INFRA_ROOT/Makefile" ]]; then
	echo "ensure-homelab-postgres: homelab-infra not found at $HOMELAB_INFRA_ROOT (set HOMELAB_INFRA_ROOT)" >&2
	exit 1
fi

docker rm -f homelab-postgres-port-conflict 2>/dev/null || true
if docker ps -a --format '{{.Names}}' | grep -qx homelab-postgres; then
	if ! postgres_healthy; then
		docker rm -f homelab-postgres 2>/dev/null || true
	fi
fi

make -C "$HOMELAB_INFRA_ROOT" dev-up

if ! wait_port; then
	echo "ensure-homelab-postgres: Postgres still not reachable on 127.0.0.1:${COMPOSE_PG_PORT}" >&2
	echo "  Check: docker ps --filter name=homelab-postgres && docker logs homelab-postgres --tail 30" >&2
	exit 1
fi

echo "ensure-homelab-postgres: ok" >&2

if [[ "${SKIP_ENSURE_FILMONY_TEST_DATABASE:-0}" != "1" ]]; then
	bash "$(dirname "$0")/ensure-filmony-test-database.sh"
fi
