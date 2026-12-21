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

WITH director_collections AS (
  SELECT id
  FROM collection
  WHERE kind = 'director'
    AND slug IN (
      'director-ridley-scott',
      'director-martin-scorsese',
      'director-bong-joon-ho',
      'director-denis-villeneuve'
    )
),
collection_totals AS (
  SELECT cf.collection_id, COUNT(*)::int AS total_count
  FROM collection_film cf
  JOIN director_collections dc ON dc.id = cf.collection_id
  GROUP BY cf.collection_id
),
progress_counts AS (
  SELECT
    ucp.id AS progress_id,
    ct.total_count,
    COALESCE((
      SELECT COUNT(DISTINCT cf.film_id)::int
      FROM collection_film cf
      JOIN user_card uc ON uc.film_id = cf.film_id AND uc.user_id = ucp.user_id
      WHERE cf.collection_id = ucp.collection_id
        AND uc.is_planned IS FALSE AND uc.rating >= 1
    ), 0) AS rated_count
  FROM user_collection_progress ucp
  JOIN director_collections dc ON dc.id = ucp.collection_id
  JOIN collection_totals ct ON ct.collection_id = ucp.collection_id
)
UPDATE user_collection_progress ucp
SET
  total_count = pc.total_count,
  rated_count = pc.rated_count,
  completed_at = CASE
    WHEN pc.rated_count >= pc.total_count AND pc.total_count > 0
      THEN COALESCE(ucp.completed_at, NOW())
    ELSE NULL
  END
FROM progress_counts pc
WHERE ucp.id = pc.progress_id;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
