#!/usr/bin/env bash
set -euo pipefail
# Applies db/schema.sql to DATABASE_TEST_URL (integration tests).
URL="${DATABASE_TEST_URL:-${DATABASE_URL:?DATABASE_URL or DATABASE_TEST_URL required}}"
SCHEMA="${PYTEST_DB_SCHEMA:-public}"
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
psql "$URL" -v ON_ERROR_STOP=1 <<SQL
DROP SCHEMA IF EXISTS ${SCHEMA} CASCADE;
CREATE SCHEMA ${SCHEMA};
SET search_path TO ${SCHEMA};
SQL
grep -v '^\\' "$ROOT/db/schema.sql" | sed "s/public\\./${SCHEMA}./g" | psql "$URL" -v ON_ERROR_STOP=1
echo "bootstrap ok schema=${SCHEMA}"