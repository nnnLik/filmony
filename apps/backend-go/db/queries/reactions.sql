-- name: ListReactionTypesOrdered :many
SELECT id, image_url, category_slug, asset_key, shortcode FROM reaction_type ORDER BY id ASC;

-- name: ListReactionActorsForTarget :many
SELECT u.id, u.profile_slug, u.display_name, u.username, u.first_name, u.last_name, u.photo_url
FROM "user" u
JOIN user_reaction ur ON ur.user_id = u.id
WHERE ur.target_kind = $1 AND ur.target_id = $2 AND ur.reaction_type_id = $3
ORDER BY ur.id DESC
LIMIT $4;

-- name: ListReactionSummaryByTargets :many
SELECT ur.target_id, ur.reaction_type_id, COUNT(*)::int AS reaction_count,
       COALESCE(rt.image_url, '') AS image_url, COALESCE(rt.asset_key, '') AS asset_key,
       (COALESCE(BOOL_OR(ur.user_id = @viewer_id), false))::boolean AS mine
FROM user_reaction ur
LEFT JOIN reaction_type rt ON rt.id = ur.reaction_type_id
WHERE ur.target_kind = ANY(@target_kinds::text[]) AND ur.target_id = ANY(@target_ids::int[])
GROUP BY ur.target_id, ur.reaction_type_id, rt.image_url, rt.asset_key
ORDER BY ur.target_id, COUNT(*) DESC;
