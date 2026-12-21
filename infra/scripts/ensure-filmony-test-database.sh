#!/usr/bin/env bash
# Ensures filmony_test exists and accepts DDL (recreates if wedged after interrupted DROP SCHEMA).
set -euo pipefail

source "$(dirname "$0")/backend-go-common.sh"

COMPOSE_PG_PORT="${COMPOSE_PG_PORT:-15432}"
PGUSER="${PGUSER:-filmony}"
TEST_DB="${FILMONY_TEST_DATABASE:-filmony_test}"
HOMELAB_PG_SUPERUSER="${HOMELAB_PG_SUPERUSER:-homelab}"
HOMELAB_PG_SUPERPASS="${HOMELAB_PG_SUPERPASS:-homelab}"

log() {
	echo "ensure-filmony-test-database: $*" >&2
}

PG_ADMIN_PASSWORD="${HOMELAB_PG_SUPERPASS}"

host_admin_url() {
	local db="${1:-postgres}"
	echo "postgresql://${HOMELAB_PG_SUPERUSER}:${HOMELAB_PG_SUPERPASS}@127.0.0.1:${COMPOSE_PG_PORT}/${db}"
}

test_db_url() {
	local base="${DATABASE_TEST_URL:-}"
	if [[ -z "$base" ]]; then
		base="postgresql://${PGUSER}:filmony@127.0.0.1:${COMPOSE_PG_PORT}/${TEST_DB}"
	fi
	if [[ "${BACKEND_GO_DOCKER:-1}" == "1" ]]; then
		echo "$base"
		return
	fi
	local needle='@homelab-postgres:5432'
	local repl="@127.0.0.1:${COMPOSE_PG_PORT}"
	echo "${base/@homelab-postgres:5432/${repl}}"
}

is_homelab_compose_pg() {
	local base="${DATABASE_TEST_URL:-}"
	[[ "$base" == *"@homelab-postgres:5432"* ]] && return 0
	[[ "$base" == *"@127.0.0.1:${COMPOSE_PG_PORT}/"* ]] && return 0
	[[ "$base" == *"@127.0.0.1:${COMPOSE_PG_PORT}" ]] && return 0
	[[ "$base" == *"@localhost:${COMPOSE_PG_PORT}/"* ]] && return 0
	return 1
}

host_admin_url_from_database_test_url() {
	local db="${1:-postgres}"
	local url="${DATABASE_TEST_URL:-}"
	local base="${url%%\?*}"
	local suffix=""
	if [[ "$url" == *"?"* ]]; then
		suffix="${url#"$base"}"
	fi
	if [[ "$base" =~ ^postgresql://([^/]+)/ ]]; then
		echo "postgresql://${BASH_REMATCH[1]}/${db}${suffix}"
		return
	fi
	host_admin_url "$db"
}

pg_admin_password_from_database_test_url() {
	local url="${DATABASE_TEST_URL%%\?*}"
	if [[ "$url" =~ ^postgresql://([^:@]+):([^@]+)@ ]]; then
		echo "${BASH_REMATCH[2]}"
		return
	fi
	echo "${PGPASSWORD:-filmony}"
}

terminate_test_db_sessions() {
	local i
	for i in 1 2 3 4 5; do
		PGPASSWORD="${PG_ADMIN_PASSWORD}" psql "$(host_admin_url postgres)" -v ON_ERROR_STOP=0 -c "
SELECT pg_cancel_backend(pid);
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity
WHERE datname = '${TEST_DB}' AND pid <> pg_backend_pid();
" >/dev/null 2>&1 || true
		sleep 1
	done
}

database_exists() {
	PGPASSWORD="${PG_ADMIN_PASSWORD}" psql "$(host_admin_url postgres)" -tA -c \
		"SELECT 1 FROM pg_database WHERE datname = '${TEST_DB}'" 2>/dev/null | grep -q 1
}

create_test_database() {
	log "creating database \"${TEST_DB}\" (owner ${PGUSER})"
	PGPASSWORD="${PG_ADMIN_PASSWORD}" psql "$(host_admin_url postgres)" -v ON_ERROR_STOP=1 -c \
		"CREATE DATABASE \"${TEST_DB}\" OWNER \"${PGUSER}\";"
}

recreate_test_database() {
	log "recreating database \"${TEST_DB}\" (stale DDL locks / interrupted bootstrap)"
	terminate_test_db_sessions
	PGPASSWORD="${PG_ADMIN_PASSWORD}" psql "$(host_admin_url postgres)" -v ON_ERROR_STOP=1 <<-SQL
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity
WHERE datname = '${TEST_DB}' AND pid <> pg_backend_pid();
DROP DATABASE IF EXISTS "${TEST_DB}";
SQL
	create_test_database
}

ddl_probe_ok() {
	local url="$1"
	PGPASSWORD="${PGPASSWORD:-filmony}" psql "$url" -v ON_ERROR_STOP=1 \
		-c "SET lock_timeout = '3s'; SET statement_timeout = '8s';" \
		-c "CREATE TABLE public.__filmony_integration_ddl_probe (id integer NOT NULL);" \
		-c "DROP TABLE public.__filmony_integration_ddl_probe;" \
		>/dev/null 2>&1
}

load_backend_go_env

if [[ "${BACKEND_GO_DOCKER:-1}" == "1" ]]; then
	# Inside backend-go-tool, homelab host is homelab-postgres; superuser URL from env or default in-container.
	host_admin_url() {
		local db="${1:-postgres}"
		echo "postgresql://${HOMELAB_PG_SUPERUSER}:${HOMELAB_PG_SUPERPASS}@homelab-postgres:5432/${db}"
	}
	test_db_url() {
		echo "${DATABASE_TEST_URL:-postgresql://${PGUSER}:filmony@homelab-postgres:5432/${TEST_DB}}"
	}
	PG_ADMIN_PASSWORD="${HOMELAB_PG_SUPERPASS}"
elif is_homelab_compose_pg; then
	PG_ADMIN_PASSWORD="${HOMELAB_PG_SUPERPASS}"
else
	host_admin_url() {
		host_admin_url_from_database_test_url "$@"
	}
	PG_ADMIN_PASSWORD="$(pg_admin_password_from_database_test_url)"
fi

URL="$(test_db_url)"
export PGPASSWORD="${PGPASSWORD:-filmony}"

if [[ "${INTEGRATION_RECREATE_TEST_DB:-0}" == "1" ]]; then
	recreate_test_database
elif ! database_exists; then
	create_test_database
elif ! ddl_probe_ok "$URL"; then
	recreate_test_database
	if ! ddl_probe_ok "$URL"; then
		log "ERROR: \"${TEST_DB}\" still fails DDL probe after recreate"
		log "  Try: docker restart homelab-postgres && make backend-test-integration"
		exit 1
	fi
fi

log "ok (${TEST_DB})"
