import { ApiError, apiFetch, apiJson } from './client'
import { readHttpErrorDetail } from './readHttpErrorDetail'
import type {
  CardCompany,
  CardMoodAfter,
  CardMoodBefore,
  FeedListMode,
  FeedMovieCard,
  Film,
  FilmCommunityCardsPage,
  FollowingRatingsResponse,
  GlobalFeedKind,
  MovieCard,
  MovieCardComment,
  MovieCardCommentPage,
  UserCardProvider,
} from './profileTypes'
import type { CatalogCommunityCardsPage, CatalogItemDetail } from './catalogTypes'
import { resolveCommentAuthor } from '../lib/authorDisplayName'
import type { FeedMovieCardPage, FeedPageItem, MediaNewsInFeed } from './feedListPageTypes'
import { normalizeFeedPostInFeed } from './feedPostApi'
import type { WatchedInlinePickerItem } from './watchedInlinePickerTypes'

export { uploadMovieCardCommentImage } from './movieCardCommentImageApi'
export type { WatchedInlinePickerItem } from './watchedInlinePickerTypes'

export type CreateMovieCardFilmPayload = {
  film_id: number
  kinopoisk_id: number
  genres: string[]
  rating: number
  company: CardCompany
  mood_before: CardMoodBefore
  mood_after: CardMoodAfter
  custom_tags: string[]
  watch_note?: string
  display_summary?: string | null
  display_cover_url?: string | null
  category_id?: number
}

export type CreateMovieCardCatalogPayload = {
  catalog_item_id: number
  /** Обязательно для каталога без `film` (например RAWG): бэкенд требует display-поля. */
  display_title?: string | null
  display_cover_url?: string | null
  display_summary?: string | null
  genres?: string[]
  rating: number
  company: CardCompany
  mood_before: CardMoodBefore
  mood_after: CardMoodAfter
  custom_tags: string[]
  watch_note?: string
  category_id?: number
}

/** POST /api/cards — только Kinopoisk external id (альтернатива `film_id` / `catalog_item_id`). */
export type CreateMovieCardKinopoiskPayload = {
  provider: Extract<UserCardProvider, 'kinopoisk'>
  external_id: string
  genres?: string[]
  rating: number
  company: CardCompany
  mood_before: CardMoodBefore
  mood_after: CardMoodAfter
  custom_tags: string[]
  watch_note?: string
  category_id?: number
}

export type CreateMovieCardManualPayload = {
  provider: Extract<UserCardProvider, 'no_provider'>
  display_title: string
  display_cover_url?: string | null
  display_summary?: string | null
  genres?: string[]
  rating: number
  company: CardCompany
  mood_before: CardMoodBefore
  mood_after: CardMoodAfter
  custom_tags: string[]
  watch_note?: string
  category_id?: number
}

/** POST /api/cards — YouTube video (abstract card, no catalog_item / film). */
export type CreateMovieCardYoutubePayload = {
  provider: Extract<UserCardProvider, 'youtube'>
  external_id: string
  display_title: string
  display_cover_url?: string | null
  display_summary?: string | null
  source_url?: string
  rating: number
  company: CardCompany
  mood_before: CardMoodBefore
  mood_after: CardMoodAfter
  custom_tags: string[]
  watch_note?: string
  category_id?: number
}

export type CreateMovieCardPayload =
  | CreateMovieCardFilmPayload
  | CreateMovieCardCatalogPayload
  | CreateMovieCardKinopoiskPayload
  | CreateMovieCardManualPayload
  | CreateMovieCardYoutubePayload

export type UpdateMovieCardPayload = {
  rating?: number
  company?: CardCompany
  mood_before?: CardMoodBefore
  mood_after?: CardMoodAfter
  custom_tags?: string[]
  watch_note?: string
  is_favorite?: boolean
  category_id?: number
}

export async function createMovieCard(body: CreateMovieCardPayload): Promise<MovieCard> {
  return apiJson<MovieCard>('/api/cards', {
    method: 'POST',
    body: JSON.stringify(body),
    headers: { 'Content-Type': 'application/json' },
  })
}

async function readActionErrorDetail(res: Response): Promise<unknown> {
  return readHttpErrorDetail(res)
}

async function assertActionOk(res: Response): Promise<void> {
  if (!res.ok) {
    throw new ApiError(res.status, await readActionErrorDetail(res))
  }
}

export async function resolveFilmByKinopoiskUrl(url: string): Promise<Film> {
  return apiJson<Film>('/api/films/resolve', {
    method: 'POST',
    body: JSON.stringify({ url }),
    headers: { 'Content-Type': 'application/json' },
  })
}

export async function getFilmById(filmId: number): Promise<Film> {
  return apiJson<Film>(`/api/films/${filmId}`)
}

export async function getFilmCommunityCardsPage(
  filmId: number,
  params?: { cursor?: string | null; limit?: number },
): Promise<FilmCommunityCardsPage> {
  const sp = new URLSearchParams()
  if (params?.cursor != null && params.cursor !== '') {
    sp.set('cursor', params.cursor)
  }
  if (params?.limit != null) {
    sp.set('limit', String(params.limit))
  }
  const q = sp.toString()
  return apiJson<FilmCommunityCardsPage>(`/api/films/${filmId}/community-cards${q ? `?${q}` : ''}`)
}

export async function getCatalogItemById(catalogItemId: number): Promise<CatalogItemDetail> {
  return apiJson<CatalogItemDetail>(`/api/catalog/items/${catalogItemId}`)
}

export async function getCatalogCommunityCardsPage(
  catalogItemId: number,
  params?: { cursor?: string | null; limit?: number },
): Promise<CatalogCommunityCardsPage> {
  const sp = new URLSearchParams()
  if (params?.cursor != null && params.cursor !== '') {
    sp.set('cursor', params.cursor)
  }
  if (params?.limit != null) {
    sp.set('limit', String(params.limit))
  }
  const q = sp.toString()
  return apiJson<CatalogCommunityCardsPage>(
    `/api/catalog/items/${catalogItemId}/community-cards${q ? `?${q}` : ''}`,
  )
}

export async function getMovieCardById(cardId: number): Promise<MovieCard> {
  return apiJson<MovieCard>(`/api/cards/${cardId}`)
}

export async function getFollowingRatingsForCard(cardId: number): Promise<FollowingRatingsResponse> {
  return apiJson<FollowingRatingsResponse>(`/api/cards/${cardId}/following-ratings`)
}

export async function getFollowingRatingsForFilm(filmId: number): Promise<FollowingRatingsResponse> {
  return apiJson<FollowingRatingsResponse>(`/api/films/${filmId}/following-ratings`)
}

export async function getFollowingRatingsForCatalogItem(
  catalogItemId: number,
): Promise<FollowingRatingsResponse> {
  return apiJson<FollowingRatingsResponse>(
    `/api/catalog/items/${catalogItemId}/following-ratings`,
  )
}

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

export function normalizeFeedPageItem(raw: Record<string, unknown>): FeedPageItem {
  if (raw.kind === 'media_news') {
    const preview = Array.isArray(raw.comments_preview)
      ? (raw.comments_preview as MediaNewsInFeed['comments_preview'])
      : []
    const item: MediaNewsInFeed = {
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
    return item
  }
  if (raw.kind === 'feed_post') {
    return normalizeFeedPostInFeed(raw)
  }
  const userIdRaw = raw.user_id
  const user_id =
    typeof userIdRaw === 'string'
      ? userIdRaw
      : typeof userIdRaw === 'number' && Number.isFinite(userIdRaw)
        ? String(userIdRaw)
        : ''
  const cardAuthorRaw = raw.card_author
  const card_author = resolveCommentAuthor(
    cardAuthorRaw != null && typeof cardAuthorRaw === 'object'
      ? (cardAuthorRaw as FeedMovieCard['card_author'])
      : null,
    user_id,
  )
  return {
    ...(raw as unknown as FeedMovieCard),
    kind: 'movie_card',
    user_id,
    card_author,
    comments_count: feedCommentsCount(raw),
    comments_preview: Array.isArray(raw.comments_preview)
      ? (raw.comments_preview as FeedMovieCard['comments_preview'])
      : [],
  }
}

export async function getMovieCardFeedPage(params?: {
  cursor?: string | null
  limit?: number
  /** Совпадает с query `mode` на бэкенде; передавайте при пагинации тот же режим */
  mode?: FeedListMode
}): Promise<FeedMovieCardPage> {
  const search = new URLSearchParams()
  if (params?.cursor) search.set('cursor', params.cursor)
  if (params?.limit != null) search.set('limit', String(params.limit))
  if (params?.mode != null && params.mode !== 'default') search.set('mode', params.mode)
  const suffix = search.toString()
  const body = await apiJson<{
    items: Record<string, unknown>[]
    next_cursor: string | null
    feed_head_version?: number
  }>(`/api/cards/feed${suffix ? `?${suffix}` : ''}`)
  return parseFeedMovieCardPageFromApi(body)
}

export function parseFeedMovieCardPageFromApi(body: {
  items: Record<string, unknown>[]
  next_cursor: string | null
  feed_head_version?: number
}): FeedMovieCardPage {
  return {
    next_cursor: body.next_cursor,
    items: body.items.map(normalizeFeedPageItem),
    feed_head_version: typeof body.feed_head_version === 'number' ? body.feed_head_version : 0,
  }
}

/** Глобальная лента: GET /api/feed/global */
export async function getGlobalFeedPage(params?: {
  cursor?: string | null
  limit?: number
  kind?: GlobalFeedKind
  /** Unused: feed client no longer sends exclude_own. */
  excludeOwn?: boolean
  excludeNews?: boolean
}): Promise<FeedMovieCardPage> {
  const search = new URLSearchParams()
  if (params?.cursor) search.set('cursor', params.cursor)
  if (params?.limit != null) search.set('limit', String(params.limit))
  const kind = params?.kind ?? 'all'
  if (kind !== 'all') search.set('kind', kind)
  if (params?.excludeNews === true && kind !== 'news') search.set('exclude_news', 'true')
  const suffix = search.toString()
  const body = await apiJson<{
    items: Record<string, unknown>[]
    next_cursor: string | null
    feed_head_version?: number
  }>(`/api/feed/global${suffix ? `?${suffix}` : ''}`)
  return {
    next_cursor: body.next_cursor,
    items: body.items.map(normalizeFeedPageItem),
    feed_head_version: typeof body.feed_head_version === 'number' ? body.feed_head_version : 0,
  }
}

export const updateMovieCard: (cardId: number, body: UpdateMovieCardPayload) => Promise<MovieCard> = async (
  cardId: number,
  body: UpdateMovieCardPayload
) => {
  return apiJson<MovieCard>(`/api/cards/${cardId}`, {
    method: 'PATCH',
    body: JSON.stringify(body),
    headers: { 'Content-Type': 'application/json' },
  })
}

export const deleteMovieCard: (cardId: number) => Promise<void> = async (cardId: number) => {
  const res = await apiFetch(`/api/cards/${cardId}`, {
    method: 'DELETE',
  })
  await assertActionOk(res)
}

export async function uploadUserCardCover(file: File): Promise<string> {
  const form = new FormData()
  form.append('file', file)
  const res = await apiFetch('/api/cards/covers/upload', {
    method: 'POST',
    body: form,
  })
  if (!res.ok) {
    throw new ApiError(res.status, await readActionErrorDetail(res))
  }
  const data = (await res.json()) as { url?: string }
  if (typeof data.url !== 'string' || data.url.trim() === '') {
    throw new ApiError(res.status, 'invalid upload response')
  }
  return data.url.trim()
}

export async function uploadUserCardAudio(cardId: number, file: File): Promise<{ url: string }> {
  const body = new FormData()
  body.append('file', file)
  const res = await apiFetch(`/api/cards/${cardId}/audio`, {
    method: 'POST',
    body,
  })
  if (!res.ok) {
    throw new ApiError(res.status, await readActionErrorDetail(res))
  }
  return (await res.json()) as { url: string }
}

export async function deleteUserCardAudio(cardId: number): Promise<void> {
  const res = await apiFetch(`/api/cards/${cardId}/audio`, {
    method: 'DELETE',
  })
  await assertActionOk(res)
}

export type UserCardAudioTelegramResponse = {
  status: 'sent'
}

export async function postSendUserCardAudioToTelegram(
  cardId: number
): Promise<UserCardAudioTelegramResponse> {
  return apiJson<UserCardAudioTelegramResponse>(`/api/cards/${cardId}/audio/send-telegram`, {
    method: 'POST',
  })
}

export async function getMovieCardComments(
  cardId: number,
  params?: { cursor?: string | null; limit?: number }
): Promise<MovieCardCommentPage> {
  const search = new URLSearchParams()
  if (params?.cursor) search.set('cursor', params.cursor)
  if (params?.limit != null) search.set('limit', String(params.limit))
  const suffix = search.toString()
  return apiJson<MovieCardCommentPage>(`/api/cards/${cardId}/comments${suffix ? `?${suffix}` : ''}`)
}

/** Fetches every comment for the card (flat list, oldest first), following `next_cursor` until exhausted. */
export async function listAllMovieCardComments(cardId: number): Promise<MovieCardComment[]> {
  const all: MovieCardComment[] = []
  let cursor: string | null | undefined
  const maxPages = 500
  for (let page = 0; page < maxPages; page++) {
    const chunk = await getMovieCardComments(cardId, {
      cursor: cursor ?? undefined,
      limit: 50,
    })
    all.push(...chunk.items)
    if (chunk.next_cursor == null || chunk.items.length === 0) break
    cursor = chunk.next_cursor
  }
  return all
}

export async function getMovieCardCommentReplies(
  cardId: number,
  commentId: number,
  params?: { cursor?: string | null; limit?: number }
): Promise<MovieCardCommentPage> {
  const search = new URLSearchParams()
  if (params?.cursor) search.set('cursor', params.cursor)
  if (params?.limit != null) search.set('limit', String(params.limit))
  const suffix = search.toString()
  return apiJson<MovieCardCommentPage>(
    `/api/cards/${cardId}/comments/${commentId}/replies${suffix ? `?${suffix}` : ''}`
  )
}

export async function createMovieCardComment(
  cardId: number,
  body: { text: string; parent_comment_id?: number | null; image_url?: string | null }
): Promise<MovieCardComment> {
  return apiJson<MovieCardComment>(`/api/cards/${cardId}/comments`, {
    method: 'POST',
    body: JSON.stringify(body),
    headers: { 'Content-Type': 'application/json' },
  })
}

export async function updateMovieCardComment(
  cardId: number,
  commentId: number,
  body: { text: string; image_url?: string | null },
): Promise<MovieCardComment> {
  return apiJson<MovieCardComment>(`/api/cards/${cardId}/comments/${commentId}`, {
    method: 'PATCH',
    body: JSON.stringify(body),
    headers: { 'Content-Type': 'application/json' },
  })
}

export async function deleteMovieCardComment(cardId: number, commentId: number): Promise<void> {
  const res = await apiFetch(`/api/cards/${cardId}/comments/${commentId}`, {
    method: 'DELETE',
  })
  await assertActionOk(res)
}

export type WatchedInlinePickerListResponse = {
  items: WatchedInlinePickerItem[]
}

export async function listWatchedInlinePicker(params?: {
  q?: string
  limit?: number
}): Promise<WatchedInlinePickerListResponse> {
  const sp = new URLSearchParams()
  if (params?.q != null && params.q.trim() !== '') {
    sp.set('q', params.q.trim())
  }
  if (params?.limit != null) {
    sp.set('limit', String(params.limit))
  }
  const qs = sp.toString()
  return apiJson<WatchedInlinePickerListResponse>(
    `/api/cards/watched-inline-picker${qs ? `?${qs}` : ''}`,
  )
}

export type ShareMovieCardResponse = {
  queued: number
}

export async function shareMovieCardWithFollowers(
  cardId: number,
  recipientUserIds: string[],
  options?: { shareComment?: string }
): Promise<ShareMovieCardResponse> {
  return apiJson<ShareMovieCardResponse>(`/api/cards/${cardId}/share`, {
    method: 'POST',
    body: JSON.stringify({
      recipient_user_ids: recipientUserIds,
      share_comment: options?.shareComment?.trim() ?? '',
    }),
    headers: { 'Content-Type': 'application/json' },
  })
}
