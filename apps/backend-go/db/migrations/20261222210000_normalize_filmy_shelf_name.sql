-- +goose Up
-- Legacy Python migration used default shelf name «Фильмы»; Go uses «Основная».
UPDATE user_card_category AS ucc
SET name = 'Основная'
WHERE ucc.name = 'Фильмы'
  AND NOT EXISTS (
    SELECT 1
    FROM user_card_category u2
    WHERE u2.user_id = ucc.user_id AND u2.name = 'Основная'
  );

-- +goose Down
-- No-op: renaming back would collide with newer «Основная» rows.
