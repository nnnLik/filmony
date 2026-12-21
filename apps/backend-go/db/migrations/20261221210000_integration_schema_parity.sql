-- +goose Up
-- DDL that existed in prod/Alembic but was missing from frozen schema.sql (integration + sqlc parity).

CREATE TABLE IF NOT EXISTS gate_access_request (
    id uuid PRIMARY KEY,
    telegram_user_id bigint NOT NULL,
    username character varying(255),
    first_name character varying(255),
    last_name character varying(255),
    photo_url character varying(2048),
    language_code character varying(32),
    cool_requested_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT uq_gate_access_request_telegram_user_id UNIQUE (telegram_user_id)
);

CREATE INDEX IF NOT EXISTS ix_gate_access_request_telegram_user_id ON gate_access_request (telegram_user_id);

CREATE TABLE IF NOT EXISTS year_recap_snapshot (
    user_id uuid NOT NULL REFERENCES "user" (id) ON DELETE CASCADE,
    year integer NOT NULL,
    payload jsonb NOT NULL,
    payload_version integer NOT NULL,
    computed_at timestamp with time zone NOT NULL,
    is_final boolean DEFAULT false NOT NULL,
    is_hidden boolean DEFAULT false NOT NULL,
    library_listed_at timestamp with time zone,
    PRIMARY KEY (user_id, year)
);

ALTER TABLE reaction_type
    ADD COLUMN IF NOT EXISTS shortcode character varying(64);

CREATE UNIQUE INDEX IF NOT EXISTS uq_reaction_type_shortcode
    ON reaction_type (shortcode)
    WHERE shortcode IS NOT NULL AND shortcode <> '';

ALTER TABLE feed_post
    ADD COLUMN IF NOT EXISTS achievement_id integer;

ALTER TABLE feed_post DROP CONSTRAINT IF EXISTS feed_post_achievement_id_fkey;
ALTER TABLE feed_post
    ADD CONSTRAINT feed_post_achievement_id_fkey
    FOREIGN KEY (achievement_id) REFERENCES achievement (id) ON DELETE SET NULL;

ALTER TABLE user_subscription
    ALTER COLUMN id SET DEFAULT gen_random_uuid();

-- +goose Down
-- Irreversible on shared environments.
SELECT 1;
