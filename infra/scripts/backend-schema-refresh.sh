#!/usr/bin/env bash
# Refreshes apps/backend-go/db/schema.sql from DATABASE_TEST_URL at migration head.
# Run after squashing DDL into baseline (rare) or when sqlc needs a full dump — not every migration.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export FILMONY_REPO_ROOT="$ROOT"
export INTEGRATION_BOOTSTRAP_FORCE=1
export INTEGRATION_BOOTSTRAP_SKIP_IF_READY=0
export SKIP_ENSURE_FILMONY_TEST_DATABASE="${SKIP_ENSURE_FILMONY_TEST_DATABASE:-0}"

source "$ROOT/infra/scripts/backend-go-common.sh"

load_backend_go_env

if [[ "${BACKEND_GO_DOCKER:-0}" == "1" ]]; then
	echo "backend-schema-refresh: run on host (homelab ensure + pg_dump), not inside backend-go-tool" >&2
	exit 1
fi

bash "$ROOT/infra/scripts/ensure-homelab-postgres.sh"
export DATABASE_TEST_URL="${DATABASE_TEST_URL:-postgresql://filmony:filmony@127.0.0.1:${COMPOSE_PG_PORT:-15432}/filmony_test}"

echo ">>> bootstrap test DB at migration head" >&2
bash "$ROOT/infra/scripts/ci_bootstrap_test_db.sh"

OUT="$ROOT/apps/backend-go/db/schema.sql"
TMP="$(mktemp)"
echo ">>> pg_dump --schema-only → $OUT" >&2
# Match server major version (homelab Postgres 18); host brew pg_dump often lags.
if docker inspect homelab-postgres >/dev/null 2>&1; then
	docker exec -e PGPASSWORD="${PGPASSWORD:-filmony}" homelab-postgres \
		pg_dump -h localhost -U filmony -d filmony_test \
		--schema-only --no-owner --no-privileges \
		| grep -v '^\\' \
		>"$TMP"
else
	PGPASSWORD="${PGPASSWORD:-filmony}" pg_dump "$DATABASE_TEST_URL" \
		--schema-only --no-owner --no-privileges \
		| grep -v '^\\' \
		>"$TMP"
fi
mv "$TMP" "$OUT"

# Record which goose files are folded into this baseline (for humans; migrate up still runs idempotent DDL).
{
	echo "# Generated $(date -u +%Y-%m-%dT%H:%M:%SZ) by infra/scripts/backend-schema-refresh.sh"
	echo "# New DDL after this squash: add db/migrations/*.sql only; refresh this file occasionally."
	for f in "$ROOT/apps/backend-go/db/migrations/"*.sql; do
		[[ -f "$f" ]] && basename "$f"
	done
} >"$ROOT/apps/backend-go/db/schema-baseline.manifest"

bash "$ROOT/apps/backend-go/scripts/ci_bootstrap_test_db.sh" >/dev/null
echo ">>> ok schema.sql + integration-bootstrap.stamp updated" >&2
