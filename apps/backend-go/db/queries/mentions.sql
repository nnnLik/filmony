-- name: ListUserIDsByProfileSlugsLower :many
SELECT id, lower(profile_slug) AS profile_slug_lower
FROM "user" WHERE lower(profile_slug) = ANY(@profile_slugs_lower::text[]);
