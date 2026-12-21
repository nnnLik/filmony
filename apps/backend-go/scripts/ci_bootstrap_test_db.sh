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
export PGAPPNAME="${PGAPPNAME:-filmony-test-bootstrap}"
export INTEGRATION_SKIP_SEED_MIGRATIONS="${INTEGRATION_SKIP_SEED_MIGRATIONS:-1}"

LOCK_DIR="${TMPDIR:-/tmp}"
LOCK_FILE="${FILMONY_INTEGRATION_BOOTSTRAP_LOCK:-${LOCK_DIR}/filmony-integration-db-bootstrap.lock}"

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

psql_url() {
  psql "$URL" -v ON_ERROR_STOP=1 "$@"
}

psql_admin() {
  psql "$(admin_psql_url)" -v ON_ERROR_STOP=1 "$@"
}

terminate_sessions_on_test_db() {
  local db="$1"
  local i
  for i in 1 2 3 4 5; do
  while read -r pid; do
    [[ -z "$pid" ]] && continue
    log "terminate session pid=${pid} on \"${db}\" (attempt ${i})"
    psql_admin -c "SELECT pg_cancel_backend(${pid});" >/dev/null 2>&1 || true
    psql_admin -c "SELECT pg_terminate_backend(${pid});" >/dev/null 2>&1 || true
  done < <(
    psql_admin -tA -c "
SELECT pid::text
FROM pg_stat_activity
WHERE datname = '${db}'
  AND pid <> pg_backend_pid()
  AND usename IS NOT NULL;
")
    local remaining
    remaining="$(psql_admin -tA -c "
SELECT count(*)::text FROM pg_stat_activity
WHERE datname = '${db}' AND pid <> pg_backend_pid();
")"
    if [[ "${remaining}" == "0" ]]; then
      return 0
    fi
    sleep 1
  done
  log "warn: ${remaining} session(s) still connected to \"${db}\" after terminate retries"
}

schema_user_table_count() {
  psql_url -tA -c "
SELECT count(*)::text
FROM pg_tables
WHERE schemaname = '${SCHEMA}'
  AND tablename <> 'alembic_version';
"
}

drop_and_recreate_schema() {
  local i
  for i in 1 2 3; do
    terminate_sessions_on_test_db "$(test_db_name)"
    if psql_url <<SQL; then
SET lock_timeout = '20s';
SET statement_timeout = '120s';
DROP SCHEMA IF EXISTS ${SCHEMA} CASCADE;
CREATE SCHEMA ${SCHEMA};
GRANT ALL ON SCHEMA ${SCHEMA} TO CURRENT_USER;
ALTER SCHEMA ${SCHEMA} OWNER TO CURRENT_USER;
SET search_path TO ${SCHEMA};
SQL
      return 0
    fi
    log "DROP SCHEMA ${SCHEMA} failed (attempt ${i}); retrying after terminating sessions…"
    sleep 2
  done
  log "ERROR: could not reset schema ${SCHEMA} (lock timeout). Try: docker restart homelab-postgres"
  log "  Stuck backends: psql admin → SELECT pid, query FROM pg_stat_activity WHERE datname = '$(test_db_name)';"
  return 1
}

ensure_empty_schema_ready() {
  local tables
  tables="$(schema_user_table_count)"
  if [[ "${tables}" != "0" ]]; then
    log "schema ${SCHEMA} has ${tables} table(s); full reset"
    drop_and_recreate_schema
    return
  fi
  log "schema ${SCHEMA} has no tables; skipping DROP SCHEMA (avoids lock fights on public)"
  psql_url <<SQL
SET lock_timeout = '10s';
CREATE SCHEMA IF NOT EXISTS ${SCHEMA};
GRANT ALL ON SCHEMA ${SCHEMA} TO CURRENT_USER;
SET search_path TO ${SCHEMA};
SQL
}

apply_schema_sql() {
  local SCHEMA_FILE="$ROOT/db/schema.sql"
  local tmp
  tmp="$(mktemp "${TMPDIR:-/tmp}/filmony-schema.XXXXXX.sql")"
  trap 'rm -f "$tmp"' RETURN
  log "apply ${SCHEMA_FILE} ($(wc -l <"$SCHEMA_FILE" | tr -d ' ') lines, ~10–30s)…"
  grep -v '^\\' "$SCHEMA_FILE" | sed "s/public\\./${SCHEMA}./g" >"$tmp"
  psql_url -f "$tmp"
  rm -f "$tmp"
  trap - RETURN
}

apply_pending_migrations() {
  log "filmony-cli migrate up (pending goose migrations)…"
  (
    cd "$ROOT"
    export DATABASE_URL="$URL"
    if command -v filmony-cli >/dev/null 2>&1; then
      filmony-cli migrate up
    else
      go run ./cmd/filmony-cli migrate up
    fi
  )
}

verify_schema_ready() {
  local tables min_tables
  min_tables="${INTEGRATION_BOOTSTRAP_MIN_TABLES:-5}"
  tables="$(schema_user_table_count)"
  if [[ "${tables}" -lt "${min_tables}" ]]; then
    log "ERROR: expected at least ${min_tables} tables in ${SCHEMA}, found ${tables}"
    return 1
  fi
  log "ok schema=${SCHEMA} tables=${tables}"
}

bootstrap_stamp() {
  local s f base
  s=""
  s+=$(shasum -a 256 "$ROOT/db/schema.sql" 2>/dev/null | awk '{print $1}')
  for f in "$ROOT/db/migrations/"*.sql; do
    [[ -f "$f" ]] || continue
    base="$(basename "$f")"
    [[ "$base" == *"_seed_"* ]] && continue
    s+=$(shasum -a 256 "$f" | awk '{print $1}')
  done
  printf '%s' "$s" | shasum -a 256 | awk '{print $1}'
}

stamp_file() {
  if [[ -n "${INTEGRATION_BOOTSTRAP_STAMP_FILE:-}" ]]; then
    echo "${INTEGRATION_BOOTSTRAP_STAMP_FILE}"
    return
  fi
  echo "$ROOT/db/integration-bootstrap.stamp"
}

bootstrap_already_ready() {
  if [[ "${INTEGRATION_BOOTSTRAP_FORCE:-0}" == "1" ]]; then
    return 1
  fi
  if [[ "${INTEGRATION_BOOTSTRAP_SKIP_IF_READY:-1}" != "1" ]]; then
    return 1
  fi
  local want have tables
  want="$(bootstrap_stamp)"
  have=""
  if [[ -f "$(stamp_file)" ]]; then
    have="$(tr -d '[:space:]' <"$(stamp_file)")"
  fi
  if [[ -z "$have" || "$want" != "$have" ]]; then
    return 1
  fi
  tables="$(schema_user_table_count)"
  if [[ "${tables}" -lt "${INTEGRATION_BOOTSTRAP_MIN_TABLES:-5}" ]]; then
    return 1
  fi
  if ! psql_url -c "SELECT 1 FROM schema_migrations LIMIT 1" >/dev/null 2>&1; then
    return 1
  fi
  log "skip bootstrap (schema ready, stamp match, ${tables} tables) — TRUNCATE-only test run"
  return 0
}

bootstrap_body() {
  if bootstrap_already_ready; then
    return 0
  fi
  log "database $(test_db_name) schema ${SCHEMA}"
  if [[ "${SKIP_ENSURE_FILMONY_TEST_DATABASE:-0}" != "1" && -f "${FILMONY_REPO_ROOT:-}/infra/scripts/ensure-filmony-test-database.sh" ]]; then
    bash "${FILMONY_REPO_ROOT}/infra/scripts/ensure-filmony-test-database.sh"
  fi
  terminate_sessions_on_test_db "$(test_db_name)"
  ensure_empty_schema_ready
  apply_schema_sql
  apply_pending_migrations
  verify_schema_ready
  bootstrap_stamp >"$(stamp_file)"
}

acquire_bootstrap_lock() {
  local waited=0
  while ! mkdir "${LOCK_FILE}" 2>/dev/null; do
    if [[ "$waited" -eq 0 ]]; then
      log "waiting for another bootstrap (lock ${LOCK_FILE})…"
    fi
    sleep 1
    waited=$((waited + 1))
    if [[ "$waited" -ge 600 ]]; then
      log "ERROR: bootstrap lock timeout after 10m (${LOCK_FILE})"
      return 1
    fi
  done
  trap 'rmdir "${LOCK_FILE}" 2>/dev/null || true' EXIT
}

acquire_bootstrap_lock
bootstrap_body
