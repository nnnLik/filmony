-- name: ListGlobalFeedCardEntries :many
SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
       (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
FROM user_card uc
WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedCardEntriesExcludeViewer :many
SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
       (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
FROM user_card uc
WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL AND uc.user_id != $2
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedCardEntriesBeforeCursor :many
SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
       (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
FROM user_card uc
WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL
  AND (
    date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') < $2
    OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 < $3)
    OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 = $3 AND uc.id < $4)
  )
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedCardEntriesBeforeCursorExcludeViewer :many
SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
       (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
FROM user_card uc
WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL AND uc.user_id != $5
  AND (
    date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') < $2
    OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 < $3)
    OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 = $3 AND uc.id < $4)
  )
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedPostEntries :many
SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
       (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
FROM feed_post fp
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedPostEntriesExcludeViewer :many
SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
       (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
FROM feed_post fp
WHERE fp.user_id != $2
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedPostEntriesBeforeCursor :many
SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
       (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
FROM feed_post fp
WHERE (
    date_trunc('second', fp.created_at AT TIME ZONE 'UTC') < $2
    OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 < $3)
    OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 = $3 AND fp.id < $4)
  )
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedPostEntriesBeforeCursorExcludeViewer :many
SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
       (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
FROM feed_post fp
WHERE fp.user_id != $5
  AND (
    date_trunc('second', fp.created_at AT TIME ZONE 'UTC') < $2
    OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 < $3)
    OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 = $3 AND fp.id < $4)
  )
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedNewsEntries :many
SELECT 'news'::text AS kind, 2 AS kind_rank, c.id AS eid,
       (date_trunc('second', c.sort_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
FROM media_news_cluster c
JOIN media_rss_source s ON s.id = c.primary_source_id
WHERE NOT EXISTS (
  SELECT 1 FROM user_hidden_feed_source h
  WHERE h.user_id = $2 AND h.source_slug = s.slug
)
AND NOT EXISTS (
  SELECT 1 FROM user_feed_dismissal d
  WHERE d.user_id = $2 AND d.target_type = 'media_news' AND d.target_id = c.id
)
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedNewsEntriesBeforeCursor :many
SELECT 'news'::text AS kind, 2 AS kind_rank, c.id AS eid,
       (date_trunc('second', c.sort_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
FROM media_news_cluster c
JOIN media_rss_source s ON s.id = c.primary_source_id
WHERE NOT EXISTS (
  SELECT 1 FROM user_hidden_feed_source h
  WHERE h.user_id = $5 AND h.source_slug = s.slug
)
AND NOT EXISTS (
  SELECT 1 FROM user_feed_dismissal d
  WHERE d.user_id = $5 AND d.target_type = 'media_news' AND d.target_id = c.id
)
  AND (
    date_trunc('second', c.sort_at AT TIME ZONE 'UTC') < $2
    OR (date_trunc('second', c.sort_at AT TIME ZONE 'UTC') = $2 AND 2 < $3)
    OR (date_trunc('second', c.sort_at AT TIME ZONE 'UTC') = $2 AND 2 = $3 AND c.id < $4)
  )
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedAllEntries :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
  UNION ALL
  SELECT 'news'::text AS kind, 2 AS kind_rank, c.id AS eid,
         (date_trunc('second', c.sort_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM media_news_cluster c
  JOIN media_rss_source s ON s.id = c.primary_source_id
  WHERE NOT EXISTS (
    SELECT 1 FROM user_hidden_feed_source h
    WHERE h.user_id = $2 AND h.source_slug = s.slug
  )
  AND NOT EXISTS (
    SELECT 1 FROM user_feed_dismissal d
    WHERE d.user_id = $2 AND d.target_type = 'media_news' AND d.target_id = c.id
  )
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedAllEntriesExcludeViewer :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL AND uc.user_id != $2
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
  WHERE fp.user_id != $2
  UNION ALL
  SELECT 'news'::text AS kind, 2 AS kind_rank, c.id AS eid,
         (date_trunc('second', c.sort_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM media_news_cluster c
  JOIN media_rss_source s ON s.id = c.primary_source_id
  WHERE NOT EXISTS (
    SELECT 1 FROM user_hidden_feed_source h
    WHERE h.user_id = $2 AND h.source_slug = s.slug
  )
  AND NOT EXISTS (
    SELECT 1 FROM user_feed_dismissal d
    WHERE d.user_id = $2 AND d.target_type = 'media_news' AND d.target_id = c.id
  )
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedAllEntriesBeforeCursor :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL
    AND (
      date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') < $2
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 < $3)
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 = $3 AND uc.id < $4)
    )
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
  WHERE (
      date_trunc('second', fp.created_at AT TIME ZONE 'UTC') < $2
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 < $3)
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 = $3 AND fp.id < $4)
    )
  UNION ALL
  SELECT 'news'::text AS kind, 2 AS kind_rank, c.id AS eid,
         (date_trunc('second', c.sort_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM media_news_cluster c
  JOIN media_rss_source s ON s.id = c.primary_source_id
  WHERE NOT EXISTS (
    SELECT 1 FROM user_hidden_feed_source h
    WHERE h.user_id = $5 AND h.source_slug = s.slug
  )
  AND NOT EXISTS (
    SELECT 1 FROM user_feed_dismissal d
    WHERE d.user_id = $5 AND d.target_type = 'media_news' AND d.target_id = c.id
  )
  AND (
      date_trunc('second', c.sort_at AT TIME ZONE 'UTC') < $2
      OR (date_trunc('second', c.sort_at AT TIME ZONE 'UTC') = $2 AND 2 < $3)
      OR (date_trunc('second', c.sort_at AT TIME ZONE 'UTC') = $2 AND 2 = $3 AND c.id < $4)
    )
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedAllEntriesBeforeCursorExcludeViewer :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL AND uc.user_id != $5
    AND (
      date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') < $2
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 < $3)
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 = $3 AND uc.id < $4)
    )
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
  WHERE fp.user_id != $5
    AND (
      date_trunc('second', fp.created_at AT TIME ZONE 'UTC') < $2
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 < $3)
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 = $3 AND fp.id < $4)
    )
  UNION ALL
  SELECT 'news'::text AS kind, 2 AS kind_rank, c.id AS eid,
         (date_trunc('second', c.sort_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM media_news_cluster c
  JOIN media_rss_source s ON s.id = c.primary_source_id
  WHERE NOT EXISTS (
    SELECT 1 FROM user_hidden_feed_source h
    WHERE h.user_id = $5 AND h.source_slug = s.slug
  )
  AND NOT EXISTS (
    SELECT 1 FROM user_feed_dismissal d
    WHERE d.user_id = $5 AND d.target_type = 'media_news' AND d.target_id = c.id
  )
  AND (
      date_trunc('second', c.sort_at AT TIME ZONE 'UTC') < $2
      OR (date_trunc('second', c.sort_at AT TIME ZONE 'UTC') = $2 AND 2 < $3)
      OR (date_trunc('second', c.sort_at AT TIME ZONE 'UTC') = $2 AND 2 = $3 AND c.id < $4)
    )
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedNotSeenEntries :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL
    AND (uc.film_id IS NOT NULL OR uc.catalog_item_id IS NOT NULL)
    AND NOT EXISTS (
      SELECT 1 FROM user_card v
      WHERE v.user_id = $2 AND v.is_planned IS FALSE AND v.completed_at IS NOT NULL
        AND (
          (uc.film_id IS NOT NULL AND v.film_id = uc.film_id)
          OR (uc.film_id IS NULL AND uc.catalog_item_id IS NOT NULL AND v.catalog_item_id = uc.catalog_item_id)
        )
    )
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
  WHERE fp.referenced_card_id IS NOT NULL
    AND EXISTS (
      SELECT 1 FROM user_card ref WHERE ref.id = fp.referenced_card_id
        AND (ref.film_id IS NOT NULL OR ref.catalog_item_id IS NOT NULL)
        AND NOT EXISTS (
          SELECT 1 FROM user_card v
          WHERE v.user_id = $2 AND v.is_planned IS FALSE AND v.completed_at IS NOT NULL
            AND (
              (ref.film_id IS NOT NULL AND v.film_id = ref.film_id)
              OR (ref.film_id IS NULL AND ref.catalog_item_id IS NOT NULL AND v.catalog_item_id = ref.catalog_item_id)
            )
        )
    )
  UNION ALL
  SELECT 'news'::text AS kind, 2 AS kind_rank, c.id AS eid,
         (date_trunc('second', c.sort_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM media_news_cluster c
  JOIN media_rss_source s ON s.id = c.primary_source_id
  WHERE NOT EXISTS (
    SELECT 1 FROM user_hidden_feed_source h
    WHERE h.user_id = $2 AND h.source_slug = s.slug
  )
  AND NOT EXISTS (
    SELECT 1 FROM user_feed_dismissal d
    WHERE d.user_id = $2 AND d.target_type = 'media_news' AND d.target_id = c.id
  )
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedNotSeenEntriesBeforeCursor :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL
    AND (uc.film_id IS NOT NULL OR uc.catalog_item_id IS NOT NULL)
    AND NOT EXISTS (
      SELECT 1 FROM user_card v
      WHERE v.user_id = $2 AND v.is_planned IS FALSE AND v.completed_at IS NOT NULL
        AND (
          (uc.film_id IS NOT NULL AND v.film_id = uc.film_id)
          OR (uc.film_id IS NULL AND uc.catalog_item_id IS NOT NULL AND v.catalog_item_id = uc.catalog_item_id)
        )
    )
    AND (
      date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') < $3
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $3 AND 0 < $4)
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $3 AND 0 = $4 AND uc.id < $5)
    )
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
  WHERE fp.referenced_card_id IS NOT NULL
    AND EXISTS (
      SELECT 1 FROM user_card ref WHERE ref.id = fp.referenced_card_id
        AND (ref.film_id IS NOT NULL OR ref.catalog_item_id IS NOT NULL)
        AND NOT EXISTS (
          SELECT 1 FROM user_card v
          WHERE v.user_id = $2 AND v.is_planned IS FALSE AND v.completed_at IS NOT NULL
            AND (
              (ref.film_id IS NOT NULL AND v.film_id = ref.film_id)
              OR (ref.film_id IS NULL AND ref.catalog_item_id IS NOT NULL AND v.catalog_item_id = ref.catalog_item_id)
            )
        )
    )
    AND (
      date_trunc('second', fp.created_at AT TIME ZONE 'UTC') < $3
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $3 AND 1 < $4)
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $3 AND 1 = $4 AND fp.id < $5)
    )
  UNION ALL
  SELECT 'news'::text AS kind, 2 AS kind_rank, c.id AS eid,
         (date_trunc('second', c.sort_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM media_news_cluster c
  JOIN media_rss_source s ON s.id = c.primary_source_id
  WHERE NOT EXISTS (
    SELECT 1 FROM user_hidden_feed_source h
    WHERE h.user_id = $2 AND h.source_slug = s.slug
  )
  AND NOT EXISTS (
    SELECT 1 FROM user_feed_dismissal d
    WHERE d.user_id = $2 AND d.target_type = 'media_news' AND d.target_id = c.id
  )
  AND (
      date_trunc('second', c.sort_at AT TIME ZONE 'UTC') < $3
      OR (date_trunc('second', c.sort_at AT TIME ZONE 'UTC') = $3 AND 2 < $4)
      OR (date_trunc('second', c.sort_at AT TIME ZONE 'UTC') = $3 AND 2 = $4 AND c.id < $5)
    )
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedAllEntriesNoNews :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedAllEntriesExcludeViewerNoNews :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL AND uc.user_id != $2
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
  WHERE fp.user_id != $2
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedAllEntriesBeforeCursorNoNews :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL
    AND (
      date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') < $2
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 < $3)
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 = $3 AND uc.id < $4)
    )
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
  WHERE (
      date_trunc('second', fp.created_at AT TIME ZONE 'UTC') < $2
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 < $3)
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 = $3 AND fp.id < $4)
    )
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedAllEntriesBeforeCursorExcludeViewerNoNews :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL AND uc.user_id != $5
    AND (
      date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') < $2
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 < $3)
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $2 AND 0 = $3 AND uc.id < $4)
    )
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
  WHERE fp.user_id != $5
    AND (
      date_trunc('second', fp.created_at AT TIME ZONE 'UTC') < $2
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 < $3)
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $2 AND 1 = $3 AND fp.id < $4)
    )
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedNotSeenEntriesNoNews :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL
    AND (uc.film_id IS NOT NULL OR uc.catalog_item_id IS NOT NULL)
    AND NOT EXISTS (
      SELECT 1 FROM user_card v
      WHERE v.user_id = $2 AND v.is_planned IS FALSE AND v.completed_at IS NOT NULL
        AND (
          (uc.film_id IS NOT NULL AND v.film_id = uc.film_id)
          OR (uc.film_id IS NULL AND uc.catalog_item_id IS NOT NULL AND v.catalog_item_id = uc.catalog_item_id)
        )
    )
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
  WHERE fp.referenced_card_id IS NOT NULL
    AND EXISTS (
      SELECT 1 FROM user_card ref WHERE ref.id = fp.referenced_card_id
        AND (ref.film_id IS NOT NULL OR ref.catalog_item_id IS NOT NULL)
        AND NOT EXISTS (
          SELECT 1 FROM user_card v
          WHERE v.user_id = $2 AND v.is_planned IS FALSE AND v.completed_at IS NOT NULL
            AND (
              (ref.film_id IS NOT NULL AND v.film_id = ref.film_id)
              OR (ref.film_id IS NULL AND ref.catalog_item_id IS NOT NULL AND v.catalog_item_id = ref.catalog_item_id)
            )
        )
    )
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;

-- name: ListGlobalFeedNotSeenEntriesBeforeCursorNoNews :many
SELECT kind, kind_rank, eid, sort_at FROM (
  SELECT 'card'::text AS kind, 0 AS kind_rank, uc.id AS eid,
         (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM user_card uc
  WHERE uc.is_planned IS FALSE AND uc.completed_at IS NOT NULL
    AND (uc.film_id IS NOT NULL OR uc.catalog_item_id IS NOT NULL)
    AND NOT EXISTS (
      SELECT 1 FROM user_card v
      WHERE v.user_id = $2 AND v.is_planned IS FALSE AND v.completed_at IS NOT NULL
        AND (
          (uc.film_id IS NOT NULL AND v.film_id = uc.film_id)
          OR (uc.film_id IS NULL AND uc.catalog_item_id IS NOT NULL AND v.catalog_item_id = uc.catalog_item_id)
        )
    )
    AND (
      date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') < $3
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $3 AND 0 < $4)
      OR (date_trunc('second', uc.completed_at AT TIME ZONE 'UTC') = $3 AND 0 = $4 AND uc.id < $5)
    )
  UNION ALL
  SELECT 'post'::text AS kind, 1 AS kind_rank, fp.id AS eid,
         (date_trunc('second', fp.created_at AT TIME ZONE 'UTC'))::timestamptz AS sort_at
  FROM feed_post fp
  WHERE fp.referenced_card_id IS NOT NULL
    AND EXISTS (
      SELECT 1 FROM user_card ref WHERE ref.id = fp.referenced_card_id
        AND (ref.film_id IS NOT NULL OR ref.catalog_item_id IS NOT NULL)
        AND NOT EXISTS (
          SELECT 1 FROM user_card v
          WHERE v.user_id = $2 AND v.is_planned IS FALSE AND v.completed_at IS NOT NULL
            AND (
              (ref.film_id IS NOT NULL AND v.film_id = ref.film_id)
              OR (ref.film_id IS NULL AND ref.catalog_item_id IS NOT NULL AND v.catalog_item_id = ref.catalog_item_id)
            )
        )
    )
    AND (
      date_trunc('second', fp.created_at AT TIME ZONE 'UTC') < $3
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $3 AND 1 < $4)
      OR (date_trunc('second', fp.created_at AT TIME ZONE 'UTC') = $3 AND 1 = $4 AND fp.id < $5)
    )
) AS all_entries
ORDER BY sort_at DESC, kind_rank DESC, eid DESC
LIMIT $1;
