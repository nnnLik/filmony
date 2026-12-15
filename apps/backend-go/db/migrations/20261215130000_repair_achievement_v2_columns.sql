-- Re-apply achievement v2 columns dropped when goose Down ran inside filmony-cli migrate (pre c632afbb).

ALTER TABLE achievement ADD COLUMN IF NOT EXISTS kind character varying(16) DEFAULT 'collection' NOT NULL;
ALTER TABLE achievement ADD COLUMN IF NOT EXISTS family_slug character varying(64);
ALTER TABLE achievement ADD COLUMN IF NOT EXISTS tier smallint;
ALTER TABLE achievement ADD COLUMN IF NOT EXISTS target_value integer;
ALTER TABLE achievement ADD COLUMN IF NOT EXISTS progress_metric character varying(64);
ALTER TABLE achievement ADD COLUMN IF NOT EXISTS sort_order integer DEFAULT 0 NOT NULL;

ALTER TABLE achievement ALTER COLUMN collection_slug DROP NOT NULL;

ALTER TABLE achievement DROP CONSTRAINT IF EXISTS uq_achievement_collection_slug;

CREATE UNIQUE INDEX IF NOT EXISTS uq_achievement_collection_slug_partial
  ON achievement (collection_slug) WHERE (collection_slug IS NOT NULL);
CREATE INDEX IF NOT EXISTS ix_achievement_kind ON achievement (kind);
CREATE INDEX IF NOT EXISTS ix_achievement_family_slug ON achievement (family_slug);