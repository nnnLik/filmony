-- +goose Up
-- Parity objects present on Alembic-managed prod but missing from schema.sql / CI bootstrap.

CREATE TABLE IF NOT EXISTS gate_access_request (
    id uuid NOT NULL,
    telegram_user_id bigint NOT NULL,
    username character varying(255),
    first_name character varying(255),
    last_name character varying(255),
    photo_url character varying(2048),
    language_code character varying(32),
    cool_requested_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT gate_access_request_pkey PRIMARY KEY (id),
    CONSTRAINT uq_gate_access_request_telegram_user_id UNIQUE (telegram_user_id)
);

CREATE INDEX IF NOT EXISTS ix_gate_access_request_telegram_user_id ON gate_access_request USING btree (telegram_user_id);

CREATE SEQUENCE IF NOT EXISTS year_recap_snapshot_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;

CREATE TABLE IF NOT EXISTS year_recap_snapshot (
    id integer NOT NULL DEFAULT nextval('year_recap_snapshot_id_seq'::regclass),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    user_id uuid NOT NULL,
    year integer NOT NULL,
    payload jsonb NOT NULL,
    payload_version integer DEFAULT 1 NOT NULL,
    computed_at timestamp with time zone DEFAULT now() NOT NULL,
    is_final boolean DEFAULT false NOT NULL,
    is_hidden boolean DEFAULT false NOT NULL,
    library_listed_at timestamp with time zone,
    CONSTRAINT year_recap_snapshot_pkey PRIMARY KEY (id),
    CONSTRAINT uq_year_recap_snapshot_user_year UNIQUE (user_id, year),
    CONSTRAINT year_recap_snapshot_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user"(id) ON DELETE CASCADE
);

ALTER SEQUENCE year_recap_snapshot_id_seq OWNED BY year_recap_snapshot.id;

CREATE INDEX IF NOT EXISTS ix_year_recap_snapshot_user_id ON year_recap_snapshot USING btree (user_id);

ALTER TABLE reaction_type ADD COLUMN IF NOT EXISTS shortcode character varying(64);

ALTER TABLE reaction_type DROP CONSTRAINT IF EXISTS uq_reaction_type_shortcode;
ALTER TABLE reaction_type ADD CONSTRAINT uq_reaction_type_shortcode UNIQUE (shortcode);

ALTER TABLE feed_post ADD COLUMN IF NOT EXISTS achievement_id integer;

CREATE INDEX IF NOT EXISTS ix_feed_post_achievement_id ON feed_post USING btree (achievement_id);

ALTER TABLE feed_post DROP CONSTRAINT IF EXISTS fk_feed_post_achievement_id;
ALTER TABLE feed_post ADD CONSTRAINT fk_feed_post_achievement_id FOREIGN KEY (achievement_id) REFERENCES achievement(id) ON DELETE SET NULL;

ALTER TABLE user_subscription ALTER COLUMN id SET DEFAULT gen_random_uuid();

-- +goose Down
ALTER TABLE user_subscription ALTER COLUMN id DROP DEFAULT;

ALTER TABLE feed_post DROP CONSTRAINT IF EXISTS fk_feed_post_achievement_id;
DROP INDEX IF EXISTS ix_feed_post_achievement_id;
ALTER TABLE feed_post DROP COLUMN IF EXISTS achievement_id;

ALTER TABLE reaction_type DROP CONSTRAINT IF EXISTS uq_reaction_type_shortcode;
ALTER TABLE reaction_type DROP COLUMN IF EXISTS shortcode;

DROP TABLE IF EXISTS year_recap_snapshot;
DROP SEQUENCE IF EXISTS year_recap_snapshot_id_seq;

DROP INDEX IF EXISTS ix_gate_access_request_telegram_user_id;
DROP TABLE IF EXISTS gate_access_request;