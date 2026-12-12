#!/usr/bin/env bash
set -euo pipefail
MSG="${1:-}"
if [[ -z "$MSG" ]]; then
	echo 'usage: go-new-sql-migration.sh <short_description>' >&2
	exit 1
fi
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
DIR="$ROOT/apps/backend-go/db/migrations"
slug="$(echo "$MSG" | tr '[:upper:]' '[:lower:]' | tr -cs 'a-z0-9' '_' | sed 's/^_*//;s/_*$//')"
stamp="$(date -u +%Y%m%d%H%M%S)"
file="$DIR/${stamp}_${slug}.sql"
mkdir -p "$DIR"
cat >"$file" <<SQL
-- $MSG
-- Apply: make migrate (filmony-cli migrate up) after review.

SQL
echo "created $file"
