-- +goose Up
CREATE TABLE IF NOT EXISTS monthly_recap_visibility (
    user_id uuid NOT NULL REFERENCES "user" (id) ON DELETE CASCADE,
    year integer NOT NULL,
    month integer NOT NULL,
    is_hidden boolean DEFAULT false NOT NULL,
    PRIMARY KEY (user_id, year, month),
    CONSTRAINT monthly_recap_visibility_month_check CHECK (month >= 1 AND month <= 12)
);

-- +goose Down
DROP TABLE IF EXISTS monthly_recap_visibility;
