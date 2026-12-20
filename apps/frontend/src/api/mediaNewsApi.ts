import { ApiError, apiFetch, apiJson } from './client'
import { readHttpErrorDetail } from './readHttpErrorDetail'
import type { MediaNewsComment, MediaNewsCommentPage } from './profileTypes'
import type { MediaNewsInFeed } from './feedListPageTypes'
function feedCommentsCount(raw: Record<string, unknown>): number {
  const v = raw.comments_count
  return typeof v === 'number' && Number.isFinite(v) ? Math.trunc(v) : 0
}

function feedStringField(raw: Record<string, unknown>, key: string): string {
  const value = raw[key]
  return typeof value === 'string' ? value : ''
}

function feedNullableStringField(raw: Record<string, unknown>, key: string): string | null {
  const value = raw[key]
  if (typeof value !== 'string') {
    return null
  }
  const trimmed = value.trim()
  return trimmed === '' ? null : value
}

function feedNumberId(raw: Record<string, unknown>): number {
  const value = raw.id
  return typeof value === 'number' && Number.isFinite(value) ? value : 0
}

function parseCommentPage(raw: {
  items?: unknown
  next_cursor?: unknown
}): MediaNewsCommentPage {
  const items = Array.isArray(raw.items) ? (raw.items as MediaNewsComment[]) : []
  let next_cursor: string | null = null
  const nc = raw.next_cursor
  if (typeof nc === 'number' && Number.isFinite(nc)) {
    next_cursor = String(Math.trunc(nc))
  } else if (typeof nc === 'string' && nc.trim() !== '') {
    next_cursor = nc.trim()
  }
  return { items, next_cursor }
}

export function normalizeMediaNewsInFeed(raw: Record<string, unknown>): MediaNewsInFeed {
  const preview = Array.isArray(raw.comments_preview)
    ? (raw.comments_preview as MediaNewsComment[])
    : []
  return {
    kind: 'media_news',
    id: feedNumberId(raw),
    published_at: feedStringField(raw, 'published_at'),
    title: feedStringField(raw, 'title'),
    summary: feedStringField(raw, 'summary'),
    image_url: feedNullableStringField(raw, 'image_url'),
    link: feedStringField(raw, 'link'),
    source_slug: feedStringField(raw, 'source_slug'),
    source_label: feedStringField(raw, 'source_label'),
    comments_count: feedCommentsCount(raw),
    comments_preview: preview,
    reactions: (raw as { reactions?: MediaNewsInFeed['reactions'] }).reactions,
  }
}

export async function getMediaNewsById(clusterId: number): Promise<MediaNewsInFeed> {
  const raw = await apiJson<Record<string, unknown>>(`/api/media-news/${clusterId}`)
  return normalizeMediaNewsInFeed(raw)
}

export async function getMediaNewsComments(
  clusterId: number,
  params?: { cursor?: string | null; limit?: number },
): Promise<MediaNewsCommentPage> {
  const search = new URLSearchParams()
  if (params?.cursor) search.set('cursor', params.cursor)
  if (params?.limit != null) search.set('limit', String(params.limit))
  const suffix = search.toString()
  const raw = await apiJson<{ items?: unknown; next_cursor?: unknown }>(
    `/api/media-news/${clusterId}/comments${suffix ? `?${suffix}` : ''}`,
  )
  return parseCommentPage(raw)
}

export async function listAllMediaNewsComments(clusterId: number): Promise<MediaNewsComment[]> {
  const acc: MediaNewsComment[] = []
  let cursor: string | null = null
  for (;;) {
    const page = await getMediaNewsComments(clusterId, { cursor, limit: 50 })
    acc.push(...page.items)
    if (page.next_cursor == null || page.next_cursor === '') {
      break
    }
    cursor = page.next_cursor
  }
  return acc
}

export async function createMediaNewsComment(
  clusterId: number,
  body: { text: string; parent_comment_id?: number | null },
): Promise<MediaNewsComment> {
  return apiJson<MediaNewsComment>(`/api/media-news/${clusterId}/comments`, {
    method: 'POST',
    body: JSON.stringify(body),
    headers: { 'Content-Type': 'application/json' },
  })
}

export async function updateMediaNewsComment(
  clusterId: number,
  commentId: number,
  body: { text: string },
): Promise<MediaNewsComment> {
  return apiJson<MediaNewsComment>(`/api/media-news/${clusterId}/comments/${commentId}`, {
    method: 'PATCH',
    body: JSON.stringify(body),
    headers: { 'Content-Type': 'application/json' },
  })
}

export async function deleteMediaNewsComment(clusterId: number, commentId: number): Promise<void> {
  const res = await apiFetch(`/api/media-news/${clusterId}/comments/${commentId}`, {
    method: 'DELETE',
  })
  if (!res.ok) {
    throw new ApiError(res.status, await readHttpErrorDetail(res))
  }
}
