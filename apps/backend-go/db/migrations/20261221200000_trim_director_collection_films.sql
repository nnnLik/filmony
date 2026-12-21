-- +goose Up
-- +goose StatementBegin

-- Remove curated-out films from director collections (films stay in catalog).
DELETE FROM collection_film cf
USING collection c, film f
WHERE cf.collection_id = c.id
  AND cf.film_id = f.id
  AND c.kind = 'director'
  AND f.kinopoisk_id IN (
    8350, 81803,
    4417005, 1435399, 81770, 75872,
    462656, 958500, 780, 12198,
    157070, 22362, 81400, 64018, 95633, 70936, 161214, 99886, 161213, 64016,
    161212, 161211, 60258, 78064
  );

UPDATE collection co
SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = co.id),
  content_updated_at = NOW()
WHERE co.kind = 'director'
  AND co.slug IN (
    'director-akira-kurosawa',
    'director-quentin-tarantino',
    'director-christopher-nolan',
    'director-park-chan-wook',
    'director-david-fincher'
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
    'director-akira-kurosawa',
    'director-quentin-tarantino',
    'director-christopher-nolan',
    'director-park-chan-wook',
    'director-david-fincher'
  );

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Irreversible without re-running seed migration from JSON.
SELECT 1;
-- +goose StatementEnd
