-- Repair prod schema after filmony-cli migrate incorrectly executed goose Down sections.
-- Idempotent re-apply of achievements v2 user_achievement columns.

ALTER TABLE user_achievement ADD COLUMN IF NOT EXISTS unlock_context json;
ALTER TABLE user_achievement ADD COLUMN IF NOT EXISTS notified_at timestamp with time zone;