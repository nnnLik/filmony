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
HOST="${PGHOST:-localhost}"
PORT="${PGPORT:-5432}"
USER="${PGUSER:-filmony}"
DB="${PGDATABASE:-filmony_test}"
if [[ "$URL" == postgresql://* ]]; then
  # naive parse for CI defaults
  :
fi
# One bootstrap at a time (parallel `go test` or repeated make must not overlap DROP/CREATE).
psql "$URL" -v ON_ERROR_STOP=1 <<SQL
SELECT pg_advisory_lock(71239421);
DROP SCHEMA IF EXISTS ${SCHEMA} CASCADE;
CREATE SCHEMA ${SCHEMA};
GRANT ALL ON SCHEMA ${SCHEMA} TO CURRENT_USER;
SET search_path TO ${SCHEMA};
SQL
grep -v '^\\' "$ROOT/db/schema.sql" | sed "s/public\\./${SCHEMA}./g" | psql "$URL" -v ON_ERROR_STOP=1
psql "$URL" -v ON_ERROR_STOP=1 -c "SELECT pg_advisory_unlock(71239421);"
echo "bootstrap ok schema=${SCHEMA}"
