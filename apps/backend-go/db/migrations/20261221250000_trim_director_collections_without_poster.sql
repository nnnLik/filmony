-- +goose Up
-- +goose StatementBegin

-- Drop collection links to skeleton films (migration seed without poster_url).
DELETE FROM collection_film cf
USING collection c, film f
WHERE cf.collection_id = c.id
  AND cf.film_id = f.id
  AND c.kind = 'director'
  AND c.slug IN (
    'director-ridley-scott',
    'director-martin-scorsese',
    'director-bong-joon-ho',
    'director-denis-villeneuve'
  )
  AND (f.poster_url IS NULL OR btrim(f.poster_url) = '');

UPDATE collection co
SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = co.id),
  content_updated_at = NOW()
WHERE co.kind = 'director'
  AND co.slug IN (
    'director-ridley-scott',
    'director-martin-scorsese',
    'director-bong-joon-ho',
    'director-denis-villeneuve'
  );

UPDATE user_collection_progress ucp
SET
  total_count = tc.total_count,
  rated_count = COALESCE(rc.rated_count, 0),
  completed_at = CASE
    WHEN COALESCE(rc.rated_count, 0) >= tc.total_count AND tc.total_count > 0
      THEN COALESCE(ucp.completed_at, NOW())
    ELSE NULL
  END
FROM collection c
JOIN (
  SELECT cf.collection_id, COUNT(*)::int AS total_count
  FROM collection_film cf
  GROUP BY cf.collection_id
) tc ON tc.collection_id = c.id
LEFT JOIN (
  SELECT cf.collection_id, uc.user_id, COUNT(DISTINCT cf.film_id)::int AS rated_count
  FROM collection_film cf
  JOIN user_card uc ON uc.film_id = cf.film_id
  WHERE uc.is_planned IS FALSE AND uc.rating >= 1
  GROUP BY cf.collection_id, uc.user_id
) rc ON rc.collection_id = c.id AND rc.user_id = ucp.user_id
WHERE ucp.collection_id = c.id
  AND c.kind = 'director'
  AND c.slug IN (
    'director-ridley-scott',
    'director-martin-scorsese',
    'director-bong-joon-ho',
    'director-denis-villeneuve'
  );

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
