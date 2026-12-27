import { ApiError, apiFetch, readErrorDetail } from './client'

async function assertNoContent(res: Response): Promise<void> {
  if (!res.ok) {
    throw new ApiError(res.status, await readErrorDetail(res))
  }
}

export async function hideFeedSourceBySlug(sourceSlug: string): Promise<void> {
  const slug = sourceSlug.trim()
  const res = await apiFetch(
    `/api/me/feed-preferences/sources/${encodeURIComponent(slug)}/hide`,
    { method: 'POST' },
  )
  await assertNoContent(res)
}

export type FeedDismissalTargetType = 'media_news'

export async function dismissFeedItem(
  targetType: FeedDismissalTargetType,
  targetId: number,
): Promise<void> {
  const res = await apiFetch('/api/me/feed-dismissals', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ target_type: targetType, target_id: targetId }),
  })
  await assertNoContent(res)
}

export async function putTrailerReminder(filmId: number): Promise<void> {
  const res = await apiFetch('/api/me/trailer-reminders', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ film_id: filmId }),
  })
  await assertNoContent(res)
}
