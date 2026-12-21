#!/usr/bin/env bash
set -euo pipefail
# Applies db/schema.sql to DATABASE_TEST_URL (integration tests).
URL="${DATABASE_TEST_URL:-${DATABASE_URL:?DATABASE_URL or DATABASE_TEST_URL required}}"
SCHEMA="${INTEGRATION_DB_SCHEMA:-public}"
if [[ -n "${FILMONY_REPO_ROOT:-}" && -f "${FILMONY_REPO_ROOT}/apps/backend-go/db/schema.sql" ]]; then
  ROOT="${FILMONY_REPO_ROOT}/apps/backend-go"
else
  ROOT="$(cd "$(dirname "$0")/.." && pwd)"
fi
export PGPASSWORD="${PGPASSWORD:-filmony}"

log() {
  echo "bootstrap: $*" >&2
}

# postgresql://user:pass@host:port/db → same host, connect to postgres for admin.
admin_psql_url() {
  local base="${URL%%\?*}"
  local suffix=""
  if [[ "$URL" == *"?"* ]]; then
    suffix="${URL#"$base"}"
  fi
  if [[ "$base" =~ ^postgresql://([^/]+)/ ]]; then
    echo "postgresql://${BASH_REMATCH[1]}/postgres${suffix}"
    return
  fi
  echo "$URL"
}

test_db_name() {
  local base="${URL%%\?*}"
  base="${base#postgresql://}"
  base="${base#*@}"
  echo "${base#*/}"
}

terminate_other_test_sessions() {
  local db admin
  db="$(test_db_name)"
  admin="$(admin_psql_url)"
  log "terminating other sessions on database \"${db}\"…"
  psql "$admin" -v ON_ERROR_STOP=1 -c "
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity
WHERE datname = '${db}'
  AND pid <> pg_backend_pid()
  AND backend_type = 'client backend';
"
}

terminate_other_test_sessions

log "reset schema ${SCHEMA}…"
psql "$URL" -v ON_ERROR_STOP=1 <<SQL
SET lock_timeout = '120s';
SET statement_timeout = '300s';
DROP SCHEMA IF EXISTS ${SCHEMA} CASCADE;
CREATE SCHEMA ${SCHEMA};
GRANT ALL ON SCHEMA ${SCHEMA} TO CURRENT_USER;
SET search_path TO ${SCHEMA};
SQL

SCHEMA_FILE="$ROOT/db/schema.sql"
log "apply ${SCHEMA_FILE} ($(wc -l <"$SCHEMA_FILE" | tr -d ' ') lines, ~10–30s)…"
grep -v '^\\' "$SCHEMA_FILE" | sed "s/public\\./${SCHEMA}./g" | psql "$URL" -v ON_ERROR_STOP=1

log "ok schema=${SCHEMA}"
