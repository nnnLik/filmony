import type { FeedPageItem } from '../api/feedListPageTypes'

function isNonEmptyUserId(id: string | null | undefined): id is string {
  return id != null && id.trim() !== ''
}

function dedupeUserIds(ids: Iterable<string>): string[] {
  return [...new Set([...ids].filter(isNonEmptyUserId))].sort()
}

/**
 * Collects primary (page-visible) author ids for batch rating-streak badge queries.
 * Comment authors from expanded panels are registered separately via FeedAuthorBadgesProvider.
 */
export function collectFeedPrimaryAuthorIds(items: FeedPageItem[], _viewerUserId: string | null): string[] {
  const streakUserIds = new Set<string>()

  for (const item of items) {
    if (item.kind === 'media_news') {
      for (const c of item.comments_preview) {
        if (isNonEmptyUserId(c.author.id)) {
          streakUserIds.add(c.author.id)
        }
      }
      continue
    }
    if (item.kind === 'feed_post') {
      if (isNonEmptyUserId(item.user_id)) {
        streakUserIds.add(item.user_id)
      }

      const sourceAuthorId = item.source_comment?.author.id
      if (isNonEmptyUserId(sourceAuthorId)) {
        streakUserIds.add(sourceAuthorId)
      }
    } else {
      if (isNonEmptyUserId(item.user_id)) {
        streakUserIds.add(item.user_id)
      }
    }
  }

  return dedupeUserIds(streakUserIds)
}
