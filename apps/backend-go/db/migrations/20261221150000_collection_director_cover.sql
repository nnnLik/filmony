-- +goose Up
-- Director collections: optional cover image and Kinopoisk director id.

ALTER TABLE collection ADD COLUMN IF NOT EXISTS cover_url character varying(2048);
ALTER TABLE collection ADD COLUMN IF NOT EXISTS director_kinopoisk_id integer;

-- +goose Down
ALTER TABLE collection DROP COLUMN IF EXISTS director_kinopoisk_id;
ALTER TABLE collection DROP COLUMN IF EXISTS cover_url;
