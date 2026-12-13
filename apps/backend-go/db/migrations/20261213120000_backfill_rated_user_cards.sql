-- Rated cards that stayed is_planned or lack completed_at sort last / miss feed.
UPDATE user_card
SET
  is_planned = FALSE,
  completed_at = COALESCE(completed_at, created_at, now()),
  updated_at = now()
WHERE is_planned IS TRUE
  AND rating >= 1;

UPDATE user_card
SET
  completed_at = COALESCE(completed_at, created_at, now()),
  updated_at = now()
WHERE is_planned IS FALSE
  AND rating >= 1
  AND completed_at IS NULL;