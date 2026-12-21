-- +goose Up
-- +goose StatementBegin

-- Upcoming / skeleton Kinopoisk entries (poster but no usable release year in UI).
DELETE FROM collection_film cf
USING collection c, film f
WHERE cf.collection_id = c.id
  AND cf.film_id = f.id
  AND c.kind = 'director'
  AND f.kinopoisk_id IN (
    1043874, 471665, 5453107, 4858987, 432729, 4816564, 577224, 893109,
    817919, 5454653, 7054416, 7572808, 7728074, 5515514, 5070755, 9147466, 1057245,
    5501631, 718229, 462565, 573924
  );

UPDATE collection co
SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = co.id),
  content_updated_at = NOW()
WHERE co.kind = 'director'
  AND co.slug IN (
    'director-ridley-scott',
    'director-martin-scorsese',
    'director-denis-villeneuve'
  );

UPDATE user_collection_progress ucp
SET
  total_count = (
    SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = ucp.collection_id
  ),
  rated_count = (
    SELECT COUNT(DISTINCT cf.film_id)::int
    FROM collection_film cf
    JOIN user_card uc ON uc.film_id = cf.film_id AND uc.user_id = ucp.user_id
    WHERE cf.collection_id = ucp.collection_id
      AND uc.is_planned IS FALSE
      AND uc.rating >= 1
  ),
  completed_at = CASE
    WHEN (
      SELECT COUNT(DISTINCT cf.film_id)::int
      FROM collection_film cf
      JOIN user_card uc ON uc.film_id = cf.film_id AND uc.user_id = ucp.user_id
      WHERE cf.collection_id = ucp.collection_id
        AND uc.is_planned IS FALSE
        AND uc.rating >= 1
    ) >= (
      SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = ucp.collection_id
    )
    AND (SELECT COUNT(*) FROM collection_film cf WHERE cf.collection_id = ucp.collection_id) > 0
      THEN COALESCE(ucp.completed_at, NOW())
    ELSE NULL
  END
WHERE ucp.collection_id IN (
  SELECT id FROM collection
  WHERE kind = 'director'
    AND slug IN (
      'director-ridley-scott',
      'director-martin-scorsese',
      'director-denis-villeneuve'
    )
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
