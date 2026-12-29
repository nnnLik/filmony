import { ApiError, apiFetch, apiFetchCredentialsOnly, apiJson, readErrorDetail } from './client'
import {
  parseAppBootstrapJson,
  type AppBootstrapPayload,
} from '../lib/appBootstrapHydration'
import { normalizeFeedPostInFeed } from './feedPostApi'
import type {
  CardCompany,
  CardMoodAfter,
  CardMoodBefore,
  MovieCardPage,
  MyMovieCardTagStatsResponse,
  MyProfile,
  MyUserCardCategory,
  MyUserCardCategoryListResponse,
  PublicProfile,
  TasteDuelResult,
  TasteDuelSetting,
  UserActivityHeatmap,
  UserMovieCardStats,
  MonthlyRecap,
  WatchlistEntryItem,
  WatchlistEntryPage,
  WatchlistMembership,
  PlannedUserCard,
  WatchTag,
} from './profileTypes'

export type { WatchTag } from './profileTypes'
import type { UserFeedPostsPage } from './feedInFeedTypes'

export type ProfileCardsSort = 'recent' | 'rating_desc' | 'rating_asc'

export type GetUserCardsParams = {
  cursor?: string | null
  limit?: number
  favoritesOnly?: boolean
  sort?: ProfileCardsSort
  /** Повторяется как `tag=` — пересечение на бэкенде */
  tags?: string[]
  yearMin?: number | null
  yearMax?: number | null
  company?: CardCompany | null
  moodBefore?: CardMoodBefore | null
  moodAfter?: CardMoodAfter | null
  /** Подстрока в отображаемом названии темы карточки пользователя. */
  filmTitle?: string | null
  /** Полка владельца списка; несовпадение id и владельца даёт 422 на бэкенде. */
  categoryId?: number | null
  /** ISO date YYYY-MM-DD — только карточки, завершённые в этот день. */
  completedOn?: string | null
  /** Kinopoisk staff id основного режиссёра фильма. */
  directorKinopoiskId?: number | null
  /** Kinopoisk staff id актёра из cast. */
  actorKinopoiskId?: number | null
  /** Стабильный ключ франшизы фильма, напр. `kp_franchise:301`. */
  franchiseKey?: string | null
  /** Slug жанра (Film.genres). */
  genre?: string | null
  yearRecapsOnly?: boolean
  /** Inclusive lower bound for card rating filter. */
  ratingMin?: number | null
  /** Exclusive upper bound for card rating filter. */
  ratingMax?: number | null
}

export type CreateWatchlistEntryBody = {
  film_id?: number
  catalog_item_id?: number
  card_id?: string
  provider_meta?: Record<string, unknown>
  watch_tag?: WatchTag
  company?: CardCompany
  category_id?: number | null
  watch_note?: string
  watch_with_user_id?: string | null
  watch_with_user_ids?: string[]
}

async function readActionErrorDetail(res: Response): Promise<unknown> {
  const ct = res.headers.get('content-type') ?? ''
  if (ct.includes('application/json')) {
    try {
      const body = (await res.json()) as { detail?: unknown }
      return body.detail ?? body
    } catch {
      return null
    }
  }
  return await res.text()
}

async function assertActionOk(res: Response): Promise<void> {
  if (!res.ok) {
    throw new ApiError(res.status, await readActionErrorDetail(res))
  }
}

function normalizeWatchlistEntry(raw: WatchlistEntryItem): WatchlistEntryItem {
  const title = raw.title || raw.film_title || 'Untitled'
  const poster = raw.poster_url ?? raw.film_poster_url ?? null
  const year = raw.year ?? raw.film_year ?? null
  return {
    ...raw,
    title,
    poster_url: poster,
    year,
    film_genres: raw.film_genres ?? [],
  }
}

function normalizeWatchlistPage(body: WatchlistEntryPage): WatchlistEntryPage {
  return {
    next_cursor: body.next_cursor,
    items: body.items.map((it) => normalizeWatchlistEntry(it)),
  }
}

export async function getMyProfile(): Promise<MyProfile> {
  return apiJson<MyProfile>('/api/me/profile')
}

export type { AppBootstrapPayload } from '../lib/appBootstrapHydration'

export async function fetchAppBootstrap(): Promise<AppBootstrapPayload> {
  const body = await apiJson<{ profile: MyProfile }>('/api/me/bootstrap')
  return parseAppBootstrapJson(body)
}

export async function fetchAppBootstrapWithCredentials(): Promise<AppBootstrapPayload | null> {
  const res = await apiFetchCredentialsOnly('/api/me/bootstrap', { method: 'GET' })
  if (!res.ok) {
    return null
  }
  const body = (await res.json()) as { profile: MyProfile }
  return parseAppBootstrapJson(body)
}

export async function uploadMyAvatar(file: File): Promise<MyProfile> {
  const form = new FormData()
  form.append('file', file)
  const res = await apiFetch('/api/me/avatar', { method: 'POST', body: form })
  if (!res.ok) {
    throw new ApiError(res.status, await readErrorDetail(res))
  }
  return (await res.json()) as MyProfile
}

export async function deleteMyAvatar(): Promise<MyProfile> {
  return apiJson<MyProfile>('/api/me/avatar', { method: 'DELETE' })
}

export async function getMyMovieCardTagStats(): Promise<MyMovieCardTagStatsResponse> {
  return apiJson<MyMovieCardTagStatsResponse>('/api/me/movie-card-tags')
}

export type PatchMyProfileResponse = {
  status: 'ok'
}

export async function patchMyProfile(body: {
  display_name?: string | null
}): Promise<PatchMyProfileResponse> {
  return apiJson<PatchMyProfileResponse>('/api/me/profile', {
    method: 'PATCH',
    body: JSON.stringify(body),
    headers: { 'Content-Type': 'application/json' },
  })
}

export async function getPublicProfileById(userId: string): Promise<PublicProfile> {
  return apiJson<PublicProfile>(`/api/users/${encodeURIComponent(userId)}`)
}

export async function getMyTasteDuelSetting(): Promise<TasteDuelSetting> {
  return apiJson<TasteDuelSetting>('/api/me/taste-duel')
}

export async function patchMyTasteDuelSetting(body: TasteDuelSetting): Promise<TasteDuelSetting> {
  return apiJson<TasteDuelSetting>('/api/me/taste-duel', {
    method: 'PATCH',
    body: JSON.stringify(body),
    headers: { 'Content-Type': 'application/json' },
  })
}

export async function getProfileDuel(targetUserId: string): Promise<TasteDuelResult> {
  return apiJson<TasteDuelResult>(`/api/profile/duel/${encodeURIComponent(targetUserId)}`)
}

export async function getUserCards(userId: string, params: GetUserCardsParams): Promise<MovieCardPage> {
  const q = new URLSearchParams()
  if (params.cursor) {
    q.set('cursor', params.cursor)
  }
  if (params.limit != null) {
    q.set('limit', String(params.limit))
  }
  if (params.favoritesOnly === true) {
    q.set('favorites_only', 'true')
  }
  const sort = params.sort ?? 'recent'
  q.set('sort', sort)
  for (const t of params.tags ?? []) {
    const s = t.trim()
    if (s !== '') {
      q.append('tag', s)
    }
  }
  if (params.yearMin != null) {
    q.set('year_min', String(params.yearMin))
  }
  if (params.yearMax != null) {
    q.set('year_max', String(params.yearMax))
  }
  if (params.company != null) {
    q.set('company', params.company)
  }
  if (params.moodBefore != null) {
    q.set('mood_before', params.moodBefore)
  }
  if (params.moodAfter != null) {
    q.set('mood_after', params.moodAfter)
  }
  if (params.filmTitle != null && params.filmTitle.trim() !== '') {
    q.set('film_title', params.filmTitle.trim())
  }
  if (params.categoryId != null && params.categoryId >= 1) {
    q.set('category_id', String(params.categoryId))
  }
  if (params.completedOn != null && params.completedOn.trim() !== '') {
    q.set('completed_on', params.completedOn.trim())
  }
  if (params.directorKinopoiskId != null && params.directorKinopoiskId >= 1) {
    q.set('director_kinopoisk_id', String(params.directorKinopoiskId))
  }
  if (params.actorKinopoiskId != null && params.actorKinopoiskId >= 1) {
    q.set('actor_kinopoisk_id', String(params.actorKinopoiskId))
  }
  if (params.franchiseKey != null && params.franchiseKey.trim() !== '') {
    q.set('franchise_key', params.franchiseKey.trim())
  }
  if (params.genre != null && params.genre.trim() !== '') {
    q.set('genre', params.genre.trim())
  }
  if (params.yearRecapsOnly === true) {
    q.set('year_recaps_only', 'true')
  }
  if (params.ratingMin != null) {
    q.set('rating_min', String(params.ratingMin))
  }
  if (params.ratingMax != null) {
    q.set('rating_max', String(params.ratingMax))
  }
  const suffix = q.toString() ? `?${q.toString()}` : ''
  return apiJson<MovieCardPage>(`/api/users/${encodeURIComponent(userId)}/cards${suffix}`)
}

export async function getMyCardCategories(): Promise<MyUserCardCategoryListResponse> {
  return apiJson<MyUserCardCategoryListResponse>('/api/me/card-categories')
}

/** Полки пользователя для фильтра в чужом (и своём через публичный URL) профиле. */
export async function getUserPublicCardCategories(
  userId: string,
): Promise<MyUserCardCategoryListResponse> {
  return apiJson<MyUserCardCategoryListResponse>(
    `/api/users/${encodeURIComponent(userId)}/card-categories`,
  )
}

export async function createMyCardCategory(body: { name: string }): Promise<MyUserCardCategory> {
  return apiJson<MyUserCardCategory>('/api/me/card-categories', {
    method: 'POST',
    body: JSON.stringify(body),
    headers: { 'Content-Type': 'application/json' },
  })
}

export async function renameMyCardCategory(
  categoryId: number,
  body: { name: string },
): Promise<MyUserCardCategory> {
  return apiJson<MyUserCardCategory>(
    `/api/me/card-categories/${encodeURIComponent(String(categoryId))}`,
    {
      method: 'PATCH',
      body: JSON.stringify(body),
      headers: { 'Content-Type': 'application/json' },
    },
  )
}

export async function getUserMovieCardTags(userId: string): Promise<MyMovieCardTagStatsResponse> {
  return apiJson<MyMovieCardTagStatsResponse>(
    `/api/users/${encodeURIComponent(userId)}/movie-card-tags`,
  )
}

export async function getUserRatedDirectors(userId: string): Promise<UserRatedDirectorsResponse> {
  return apiJson<UserRatedDirectorsResponse>(
    `/api/users/${encodeURIComponent(userId)}/rated-directors`,
  )
}

export async function getUserFeedPosts(
  userId: string,
  params: { cursor?: string | null; limit?: number },
): Promise<UserFeedPostsPage> {
  const q = new URLSearchParams()
  if (params.cursor) {
    q.set('cursor', params.cursor)
  }
  if (params.limit != null) {
    q.set('limit', String(params.limit))
  }
  const suffix = q.toString() ? `?${q.toString()}` : ''
  const body = await apiJson<{ items: Record<string, unknown>[]; next_cursor: string | null }>(
    `/api/users/${encodeURIComponent(userId)}/feed-posts${suffix}`,
  )
  return {
    next_cursor: body.next_cursor,
    items: body.items.map((it) => normalizeFeedPostInFeed(it)),
  }
}

export async function getUserWatchlist(
  userId: string,
  params: { cursor?: string | null; limit?: number },
): Promise<WatchlistEntryPage> {
  const q = new URLSearchParams()
  if (params.cursor) {
    q.set('cursor', params.cursor)
  }
  if (params.limit != null) {
    q.set('limit', String(params.limit))
  }
  const suffix = q.toString() ? `?${q.toString()}` : ''
  const body = await apiJson<WatchlistEntryPage>(
    `/api/users/${encodeURIComponent(userId)}/watchlist${suffix}`,
  )
  return normalizeWatchlistPage(body)
}

export async function getUserMovieCardStats(
  userId: string,
  params?: { activityCategoryId?: number | null },
): Promise<UserMovieCardStats> {
  const q = new URLSearchParams()
  if (params?.activityCategoryId != null && params.activityCategoryId >= 1) {
    q.set('activity_category_id', String(params.activityCategoryId))
  }
  const suffix = q.toString() ? `?${q.toString()}` : ''
  return apiJson<UserMovieCardStats>(`/api/users/${encodeURIComponent(userId)}/stats${suffix}`)
}

export async function getUserActivityHeatmap(
  userId: string,
  params?: { activityCategoryId?: number | null },
): Promise<UserActivityHeatmap> {
  const q = new URLSearchParams()
  if (params?.activityCategoryId != null && params.activityCategoryId >= 1) {
    q.set('activity_category_id', String(params.activityCategoryId))
  }
  const suffix = q.toString() ? `?${q.toString()}` : ''
  return apiJson<UserActivityHeatmap>(
    `/api/users/${encodeURIComponent(userId)}/activity-heatmap${suffix}`,
  )
}

export async function postCreateWatchlistEntry(body: CreateWatchlistEntryBody): Promise<WatchlistEntryItem> {
  const raw = await apiJson<WatchlistEntryItem>('/api/me/watchlist', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  return normalizeWatchlistEntry(raw)
}

export type GetMyPlannedCardParams = {
  card_id?: string
  film_id?: number
  catalog_item_id?: number
}

export async function getMyPlannedCard(params: GetMyPlannedCardParams): Promise<PlannedUserCard> {
  const q = new URLSearchParams()
  if (params.card_id != null && params.card_id !== '') {
    q.set('card_id', params.card_id)
  }
  if (params.film_id != null && params.film_id > 0) {
    q.set('film_id', String(params.film_id))
  }
  if (params.catalog_item_id != null && params.catalog_item_id > 0) {
    q.set('catalog_item_id', String(params.catalog_item_id))
  }
  return apiJson<PlannedUserCard>(`/api/me/planned-card?${q.toString()}`)
}

/** Returns null when the user has no «Позже» planned card for the target (404 from API). */
export async function getMyPlannedCardOptional(
  params: GetMyPlannedCardParams,
): Promise<PlannedUserCard | null> {
  try {
    return await getMyPlannedCard(params)
  } catch (e) {
    if (e instanceof ApiError && e.status === 404) {
      return null
    }
    throw e
  }
}

/** @deprecated Use postCreateWatchlistEntry({ film_id }) */
export async function postMyWatchlistFilm(filmId: number): Promise<WatchlistEntryItem> {
  return postCreateWatchlistEntry({ film_id: filmId })
}

export type PatchWatchlistEntryBody = {
  watch_tag?: WatchTag
  company?: CardCompany
  category_id?: number | null
  watch_note?: string
  watch_with_user_ids?: string[]
}

export async function patchMyWatchlistEntry(
  entryId: number,
  body: PatchWatchlistEntryBody,
): Promise<WatchlistEntryItem> {
  const raw = await apiJson<WatchlistEntryItem>(
    `/api/me/watchlist/${encodeURIComponent(String(entryId))}`,
    {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    },
  )
  return normalizeWatchlistEntry(raw)
}

export async function deleteMyWatchlistEntry(entryId: number): Promise<void> {
  const res = await apiFetch(`/api/me/watchlist/${encodeURIComponent(String(entryId))}`, {
    method: 'DELETE',
  })
  await assertActionOk(res)
}

export async function deleteMyWatchlistFilm(filmId: number): Promise<void> {
  const res = await apiFetch(`/api/me/watchlist/films/${encodeURIComponent(String(filmId))}`, {
    method: 'DELETE',
  })
  await assertActionOk(res)
}

export async function getMyWatchlistPresence(cardId: string): Promise<WatchlistMembership> {
  const q = new URLSearchParams({ card_id: cardId })
  return apiJson<WatchlistMembership>(`/api/me/watchlist/presence?${q.toString()}`)
}

export async function getMyWatchlistFilmPresence(filmId: number): Promise<WatchlistMembership> {
  return apiJson<WatchlistMembership>(
    `/api/me/watchlist/films/${encodeURIComponent(String(filmId))}`,
  )
}

export type TelegramAuthAccountKind = 'member' | 'gate_pending'

export type TelegramAuthResponse = {
  account_kind: TelegramAuthAccountKind
  access_token: string
  id?: string | null
  gate_request_id?: string | null
  telegram_user_id: number
  username?: string | null
  first_name?: string | null
  last_name?: string | null
  photo_url?: string | null
  language_code?: string | null
}

export function displayNameFromTelegramAuth(data: TelegramAuthResponse): string | undefined {
  const full = [data.first_name, data.last_name].filter(Boolean).join(' ').trim()
  if (full) {
    return full
  }
  const username = data.username?.trim()
  return username || undefined
}

export async function parseTelegramAuthResponse(res: Response): Promise<TelegramAuthResponse | null> {
  try {
    const data = (await res.json()) as TelegramAuthResponse
    if (
      typeof data.access_token !== 'string' ||
      !data.access_token.trim() ||
      (data.account_kind !== 'member' && data.account_kind !== 'gate_pending')
    ) {
      return null
    }
    return {
      ...data,
      access_token: data.access_token.trim(),
    }
  } catch {
    return null
  }
}

export async function authTelegram(initData: string): Promise<Response> {
  return apiFetch('/api/auth/telegram', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ initData }),
  })
}

export type TelegramWidgetAuthPayload = {
  id: number
  auth_date: number
  hash: string
  first_name?: string
  last_name?: string
  username?: string
  photo_url?: string
}

export async function authTelegramWidget(payload: TelegramWidgetAuthPayload): Promise<Response> {
  return apiFetch('/api/auth/telegram-widget', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
}

export type MovieCardsExportCsvResponse = {
  status: string
}

export type UserRatedDirectorItem = {
  kinopoisk_id: number
  name: string
  count: number
}

export type UserRatedDirectorsResponse = {
  items: UserRatedDirectorItem[]
}

export async function postExportMyCardsCsv(): Promise<MovieCardsExportCsvResponse> {
  return apiJson<MovieCardsExportCsvResponse>('/api/me/cards/export-csv', {
    method: 'POST',
  })
}

export async function getMyLatestMonthlyRecap(): Promise<MonthlyRecap> {
  return apiJson<MonthlyRecap>('/api/me/recap/latest')
}

export async function getMyMonthlyRecap(year: number, month: number): Promise<MonthlyRecap> {
  return apiJson<MonthlyRecap>(
    `/api/me/recap/${encodeURIComponent(String(year))}/${encodeURIComponent(String(month))}`,
  )
}

export async function getUserLatestMonthlyRecap(userId: string): Promise<MonthlyRecap> {
  return apiJson<MonthlyRecap>(`/api/users/${encodeURIComponent(userId)}/recap/latest`)
}

export async function getUserMonthlyRecap(
  userId: string,
  year: number,
  month: number,
): Promise<MonthlyRecap> {
  return apiJson<MonthlyRecap>(
    `/api/users/${encodeURIComponent(userId)}/recap/${encodeURIComponent(String(year))}/${encodeURIComponent(String(month))}`,
  )
}

export async function patchMyMonthlyRecapVisibility(
  year: number,
  month: number,
  hidden: boolean,
): Promise<void> {
  const res = await apiFetch(
    `/api/me/recap/${encodeURIComponent(String(year))}/${encodeURIComponent(String(month))}/visibility`,
    {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ hidden }),
    },
  )
  if (!res.ok) {
    throw new ApiError(res.status, await readErrorDetail(res))
  }
}
