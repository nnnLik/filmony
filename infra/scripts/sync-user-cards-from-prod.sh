#!/usr/bin/env bash
# Copy one user's library slice from prod homelab Postgres into local dev Postgres.
set -euo pipefail

TELEGRAM_USER_ID="${1:-475835202}"
SSH_HOST="${SSH_HOST:-homelab}"
PROD_PG="${PROD_PG:-homelab-postgres}"
LOCAL_PG="${LOCAL_PG:-homelab-postgres}"
DB_USER="${DB_USER:-filmony}"
DB_NAME="${DB_NAME:-filmony}"

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
WORKDIR="$(mktemp -d /tmp/filmony-sync.XXXXXX)"
cleanup() { rm -rf "$WORKDIR"; }
trap cleanup EXIT

prod_psql() {
	ssh -o ConnectTimeout=20 "$SSH_HOST" \
		"docker exec -i $PROD_PG psql -U $DB_USER -d $DB_NAME -v ON_ERROR_STOP=1"
}

local_psql() {
	docker exec -i "$LOCAL_PG" psql -U "$DB_USER" -d "$DB_NAME" -v ON_ERROR_STOP=1 "$@"
}

USER_ID="$(
	ssh -o ConnectTimeout=20 "$SSH_HOST" \
		"docker exec -i $PROD_PG psql -U $DB_USER -d $DB_NAME -t -A -c \
		\"SELECT id::text FROM \\\"user\\\" WHERE telegram_user_id = ${TELEGRAM_USER_ID} LIMIT 1;\""
)"
if [[ -z "$USER_ID" ]]; then
	echo "sync: user telegram_user_id=${TELEGRAM_USER_ID} not found on prod" >&2
	exit 1
fi

echo "sync: prod user_id=${USER_ID} (telegram ${TELEGRAM_USER_ID})" >&2

copy_query() {
	local name="$1"
	local query="$2"
	local format="${3:-csv}"
	echo "sync: export ${name}" >&2
	if [[ "$format" == "binary" ]]; then
		prod_psql <<SQL >"${WORKDIR}/${name}.bin"
\\copy (${query}) TO STDOUT WITH (FORMAT binary)
SQL
	elif [[ "$format" == "csv_quote" ]]; then
		prod_psql <<SQL >"${WORKDIR}/${name}.csv"
\\copy (${query}) TO STDOUT WITH (FORMAT csv, HEADER true, FORCE_QUOTE *)
SQL
	else
		prod_psql <<SQL >"${WORKDIR}/${name}.csv"
\\copy (${query}) TO STDOUT WITH (FORMAT csv, HEADER true)
SQL
	fi
}

copy_query "user" "SELECT * FROM \"user\" WHERE id = '${USER_ID}'::uuid"
copy_query "user_card_category" "SELECT * FROM user_card_category WHERE user_id = '${USER_ID}'::uuid"
copy_query "user_card" "SELECT * FROM user_card WHERE user_id = '${USER_ID}'::uuid" csv_quote
copy_query "card_tag" \
	"SELECT ct.* FROM card_tag ct JOIN user_card uc ON uc.id = ct.card_id WHERE uc.user_id = '${USER_ID}'::uuid"
copy_query "film" \
	"SELECT f.* FROM film f WHERE f.id IN (SELECT DISTINCT film_id FROM user_card WHERE user_id = '${USER_ID}'::uuid AND film_id IS NOT NULL UNION SELECT DISTINCT ci.film_id FROM catalog_item ci JOIN user_card uc ON uc.catalog_item_id = ci.id WHERE uc.user_id = '${USER_ID}'::uuid AND ci.film_id IS NOT NULL)" \
	csv_quote
copy_query "game" \
	"SELECT g.* FROM game g WHERE g.id IN (SELECT DISTINCT ci.game_id FROM catalog_item ci JOIN user_card uc ON uc.catalog_item_id = ci.id WHERE uc.user_id = '${USER_ID}'::uuid AND ci.game_id IS NOT NULL)" \
	csv_quote
copy_query "catalog_item" \
	"SELECT ci.* FROM catalog_item ci WHERE ci.id IN (SELECT DISTINCT catalog_item_id FROM user_card WHERE user_id = '${USER_ID}'::uuid AND catalog_item_id IS NOT NULL)" \
	csv_quote

local_psql <<SQL
BEGIN;
DELETE FROM "user" WHERE telegram_user_id = ${TELEGRAM_USER_ID};
COMMIT;
DROP TABLE IF EXISTS _sync_catalog_item_id_map;
DROP TABLE IF EXISTS _sync_film_id_map;
CREATE TABLE _sync_film_id_map (
  prod_id integer PRIMARY KEY,
  local_id integer NOT NULL REFERENCES film(id) ON DELETE CASCADE
);
CREATE TABLE _sync_catalog_item_id_map (
  prod_id integer PRIMARY KEY,
  local_id integer NOT NULL REFERENCES catalog_item(id) ON DELETE CASCADE
);
SQL

import_csv() {
	local file_name="$1"
	local table_sql="$2"
	local format="${3:-csv}"
	local path="${WORKDIR}/${file_name}.csv"
	local container_path="/tmp/filmony_sync.csv"
	local copy_clause="WITH (FORMAT csv, HEADER true)"
	if [[ "$format" == "binary" ]]; then
		path="${WORKDIR}/${file_name}.bin"
		container_path="/tmp/filmony_sync.bin"
		copy_clause="WITH (FORMAT binary)"
	elif [[ "$format" == "csv_quote" ]]; then
		copy_clause="WITH (FORMAT csv, HEADER true)"
	fi
	if [[ ! -s "$path" ]]; then
		return 0
	fi
	echo "sync: import ${file_name} (${format})" >&2
	docker cp "$path" "${LOCAL_PG}:${container_path}" >/dev/null
	local_psql <<SQL
BEGIN;
CREATE TEMP TABLE sync_import (LIKE ${table_sql} INCLUDING DEFAULTS);
TRUNCATE sync_import;
\\copy sync_import FROM '${container_path}' ${copy_clause}
INSERT INTO ${table_sql} SELECT * FROM sync_import ON CONFLICT DO NOTHING;
COMMIT;
SQL
}

import_csv_upsert_user() {
	local path="${WORKDIR}/user.csv"
	[[ -s "$path" ]] || return 0
	echo "sync: import user (replace by telegram)" >&2
	docker cp "$path" "${LOCAL_PG}:/tmp/filmony_sync.csv" >/dev/null
	local_psql <<SQL
BEGIN;
CREATE TEMP TABLE sync_import (LIKE "user" INCLUDING DEFAULTS);
TRUNCATE sync_import;
\\copy sync_import FROM '/tmp/filmony_sync.csv' WITH (FORMAT csv, HEADER true)
INSERT INTO "user" SELECT * FROM sync_import;
COMMIT;
SQL
}

import_csv_upsert_user

echo "sync: import film (csv_quote)" >&2
path="${WORKDIR}/film.csv"
if [[ -s "$path" ]]; then
	docker cp "$path" "${LOCAL_PG}:/tmp/filmony_sync.csv" >/dev/null
	local_psql <<SQL
BEGIN;
CREATE TEMP TABLE sync_import (LIKE film INCLUDING DEFAULTS);
TRUNCATE sync_import;
\\copy sync_import FROM '/tmp/filmony_sync.csv' WITH (FORMAT csv, HEADER true)
INSERT INTO film
SELECT s.* FROM sync_import s
WHERE NOT EXISTS (SELECT 1 FROM film f WHERE f.kinopoisk_id IS NOT DISTINCT FROM s.kinopoisk_id)
ON CONFLICT (id) DO NOTHING;
INSERT INTO _sync_film_id_map (prod_id, local_id)
SELECT s.id, COALESCE(f.id, s.id)
FROM sync_import s
LEFT JOIN film f ON f.kinopoisk_id IS NOT DISTINCT FROM s.kinopoisk_id;
COMMIT;
SQL
fi

import_csv "game" 'game' csv_quote

echo "sync: import catalog_item (csv_quote)" >&2
path="${WORKDIR}/catalog_item.csv"
if [[ -s "$path" ]]; then
	docker cp "$path" "${LOCAL_PG}:/tmp/filmony_sync.csv" >/dev/null
	local_psql <<SQL
BEGIN;
CREATE TEMP TABLE sync_import (LIKE catalog_item INCLUDING DEFAULTS);
TRUNCATE sync_import;
\\copy sync_import FROM '/tmp/filmony_sync.csv' WITH (FORMAT csv, HEADER true)
UPDATE sync_import ci
SET film_id = m.local_id
FROM _sync_film_id_map m
WHERE ci.film_id = m.prod_id;
INSERT INTO catalog_item
SELECT s.* FROM sync_import s
WHERE NOT EXISTS (
  SELECT 1 FROM catalog_item c
  WHERE c.provider IS NOT DISTINCT FROM s.provider
    AND c.external_id IS NOT DISTINCT FROM s.external_id
)
ON CONFLICT (id) DO NOTHING;
INSERT INTO _sync_catalog_item_id_map (prod_id, local_id)
SELECT s.id, COALESCE(c.id, s.id)
FROM sync_import s
LEFT JOIN catalog_item c
  ON c.provider IS NOT DISTINCT FROM s.provider
 AND c.external_id IS NOT DISTINCT FROM s.external_id;
COMMIT;
SQL
fi
import_csv "user_card_category" 'user_card_category'

echo "sync: import user_card (csv_quote)" >&2
path="${WORKDIR}/user_card.csv"
if [[ -s "$path" ]]; then
	docker cp "$path" "${LOCAL_PG}:/tmp/filmony_sync.csv" >/dev/null
	local_psql <<SQL
BEGIN;
CREATE TEMP TABLE sync_import (LIKE user_card INCLUDING DEFAULTS);
TRUNCATE sync_import;
\\copy sync_import FROM '/tmp/filmony_sync.csv' WITH (FORMAT csv, HEADER true)
UPDATE sync_import uc
SET film_id = m.local_id
FROM _sync_film_id_map m
WHERE uc.film_id = m.prod_id;
UPDATE sync_import uc
SET catalog_item_id = m.local_id
FROM _sync_catalog_item_id_map m
WHERE uc.catalog_item_id = m.prod_id;
DELETE FROM card_tag WHERE card_id IN (SELECT id FROM user_card WHERE user_id = '${USER_ID}'::uuid);
DELETE FROM user_card WHERE user_id = '${USER_ID}'::uuid;
DELETE FROM user_card WHERE id IN (SELECT id FROM sync_import);
DELETE FROM sync_import s1
USING sync_import s2
WHERE s1.catalog_item_id IS NOT NULL
  AND s1.user_id = s2.user_id
  AND s1.catalog_item_id = s2.catalog_item_id
  AND s1.id > s2.id;
DELETE FROM sync_import s1
USING sync_import s2
WHERE s1.film_id IS NOT NULL
  AND s1.user_id = s2.user_id
  AND s1.film_id = s2.film_id
  AND s1.id > s2.id;
INSERT INTO user_card SELECT * FROM sync_import;
COMMIT;
SQL
fi

echo "sync: import card_tag (csv)" >&2
path="${WORKDIR}/card_tag.csv"
if [[ -s "$path" ]]; then
	docker cp "$path" "${LOCAL_PG}:/tmp/filmony_sync.csv" >/dev/null
	local_psql <<SQL
BEGIN;
CREATE TEMP TABLE sync_import (LIKE card_tag INCLUDING DEFAULTS);
TRUNCATE sync_import;
\\copy sync_import FROM '/tmp/filmony_sync.csv' WITH (FORMAT csv, HEADER true)
DELETE FROM sync_import t
WHERE NOT EXISTS (SELECT 1 FROM user_card uc WHERE uc.id = t.card_id);
DELETE FROM card_tag WHERE card_id IN (SELECT card_id FROM sync_import);
INSERT INTO card_tag SELECT * FROM sync_import;
COMMIT;
SQL
fi

local_psql <<SQL
SELECT setval(pg_get_serial_sequence('user_card', 'id'), (SELECT COALESCE(MAX(id), 1) FROM user_card));
SELECT setval(pg_get_serial_sequence('user_card_category', 'id'), (SELECT COALESCE(MAX(id), 1) FROM user_card_category));
SELECT setval(pg_get_serial_sequence('card_tag', 'id'), (SELECT COALESCE(MAX(id), 1) FROM card_tag));
SELECT setval(pg_get_serial_sequence('film', 'id'), (SELECT COALESCE(MAX(id), 1) FROM film));
SELECT setval(pg_get_serial_sequence('game', 'id'), (SELECT COALESCE(MAX(id), 1) FROM game));
SELECT setval(pg_get_serial_sequence('catalog_item', 'id'), (SELECT COALESCE(MAX(id), 1) FROM catalog_item));
SELECT count(*) AS rated_cards
FROM user_card
WHERE user_id = '${USER_ID}'::uuid AND NOT is_planned;
DROP TABLE IF EXISTS _sync_film_id_map;
DROP TABLE IF EXISTS _sync_catalog_item_id_map;
SQL

echo "sync: done" >&2