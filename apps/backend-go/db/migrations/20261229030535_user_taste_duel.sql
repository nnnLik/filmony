-- +goose Up
CREATE TABLE IF NOT EXISTS user_taste_duel (
    user_id uuid NOT NULL REFERENCES "user" (id) ON DELETE CASCADE,
    enabled boolean DEFAULT false NOT NULL,
    updated_at timestamp with time zone,
    PRIMARY KEY (user_id)
);

-- +goose Down
DROP TABLE IF EXISTS user_taste_duel;
