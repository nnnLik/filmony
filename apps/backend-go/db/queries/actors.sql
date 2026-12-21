-- name: GetPersonByKinopoiskID :one
SELECT id, name, poster_url FROM person WHERE kinopoisk_id = $1;

-- name: GetPersonIDByKinopoiskID :one
SELECT id FROM person WHERE kinopoisk_id = $1;

-- name: CountActorRatedFilmsForUser :one
SELECT COUNT(DISTINCT uc.film_id)::int
FROM user_card uc
JOIN film f ON f.id = uc.film_id
JOIN film_actor fa ON fa.film_id = f.id
WHERE uc.user_id = $1 AND fa.person_id = $2
  AND uc.is_planned IS FALSE AND uc.rating >= 1 AND uc.film_id IS NOT NULL;

-- name: ListActorRatedFilmsForUser :many
SELECT f.id, f.title, f.year, f.poster_url, f.genres, fa.role, uc.id AS card_id, uc.rating,
       COALESCE(uc.completed_at, uc.created_at) AS rated_at
FROM user_card uc
JOIN film f ON f.id = uc.film_id
JOIN film_actor fa ON fa.film_id = f.id AND fa.person_id = $2
WHERE uc.user_id = $1
  AND uc.is_planned IS FALSE AND uc.rating >= 1 AND uc.film_id IS NOT NULL
ORDER BY COALESCE(uc.completed_at, uc.created_at) DESC, f.id DESC
LIMIT $3;
