import type { InfiniteData, QueryClient, QueryKey } from '@tanstack/react-query'

import { ApiError, formatApiDetail } from '../api/client'
import type { CreateWatchlistEntryBody } from '../api/profileApi'
import type {
  CardCompany,
  CardMoodAfter,
  CardMoodBefore,
  FeedMovieCard,
  MovieCard,
  MovieCardCommentAuthor,
  MovieCardPage,
  MyProfile,
  UserCardCategorySnippet,
  WatchlistEntryItem,
} from '../api/profileTypes'
import type { FeedMovieCardPage } from '../api/feedListPageTypes'
import {
  globalFeedQueryRootKey,
  myMovieCardTagStatsQueryKey,
  userMovieCardTagStatsQueryKey,
} from '../feed/feedQueryKeys'
import {
  myProfileQueryKey,
  profileQueryRootKey,
} from './profileQueryKeys'
import {
  type CreationBinding,
  bindingDisplayCover,
  bindingDisplayTitle,
  normalizeRating,
  watchlistCustomCardId,
} from './createCardBinding'
import {
  bumpMyProfileWatchlistCount,
  prependWatchlistEntryToCache,
  removeWatchlistEntryFromCache,
  watchlistListPartialQueryKey,
} from './watchlistQueryCache'
import { watchlistBindingPreview, type WatchlistBinding } from './watchlistBinding'
import { copy } from './copy/ru'
import { clearMyProfileBundleCache } from './myProfileBundleCache'

export type QueryCacheSnapshot = Array<{ queryKey: QueryKey; data: unknown }>

export function nextOptimisticTempId(): number {
  return -Math.floor(Date.now() + Math.random() * 1000)
}

export function nextOptimisticWatchlistEntryId(): number {
  return nextOptimisticTempId()
}

export async function cancelQueriesForRoots(
  queryClient: QueryClient,
  roots: readonly QueryKey[],
): Promise<void> {
  await Promise.all(roots.map((queryKey) => queryClient.cancelQueries({ queryKey })))
}

export function snapshotQueries(queryClient: QueryClient, roots: readonly QueryKey[]): QueryCacheSnapshot {
  const snapshot: QueryCacheSnapshot = []
  for (const root of roots) {
    for (const [queryKey, data] of queryClient.getQueriesData({ queryKey: root })) {
      snapshot.push({ queryKey, data })
    }
  }
  return snapshot
}

export function restoreQueries(queryClient: QueryClient, snapshot: QueryCacheSnapshot): void {
  for (const { queryKey, data } of snapshot) {
    queryClient.setQueryData(queryKey, data)
  }
}

export const ratingMutationSnapshotRoots = [
  globalFeedQueryRootKey,
  [...profileQueryRootKey, 'cards'] as const,
  myProfileQueryKey(),
] as const

export const watchlistMutationSnapshotRoots = [
  watchlistListPartialQueryKey,
  myProfileQueryKey(),
] as const

export function isLikelyNetworkError(error: unknown): boolean {
  if (error instanceof ApiError) {
    return false
  }
  if (error instanceof TypeError) {
    return true
  }
  if (error instanceof Error) {
    const msg = error.message.toLowerCase()
    return msg.includes('fetch') || msg.includes('network') || msg.includes('load failed')
  }
  return false
}

function profileAsCardAuthor(profile: MyProfile): MovieCardCommentAuthor {
  return {
    id: profile.id,
    profile_slug: profile.profile_slug,
    username: profile.username,
    first_name: profile.first_name,
    last_name: profile.last_name,
    photo_url: profile.photo_url,
    display_name: profile.display_name,
  }
}

export type OptimisticCreateCardInput = {
  binding: CreationBinding
  displayTitle: string
  displayCoverUrl: string | null
  displaySummary: string
  rating: number
  company: CardCompany
  moodBefore: CardMoodBefore
  moodAfter: CardMoodAfter
  customTags: string[]
  watchNote: string
  category?: UserCardCategorySnippet | null
}

function movieCardBaseFromBinding(
  input: OptimisticCreateCardInput,
  tempId: number,
  userId: string,
): MovieCard {
  const titleTrimmed = input.displayTitle.trim()
  const primaryTitle = titleTrimmed !== '' ? titleTrimmed : bindingDisplayTitle(input.binding)
  const cover =
    input.displayCoverUrl != null && input.displayCoverUrl.trim() !== ''
      ? input.displayCoverUrl.trim()
      : bindingDisplayCover(input.binding)
  const summaryTrimmed = input.displaySummary.trim()

  const shared = {
    id: tempId,
    user_id: userId,
    rating: normalizeRating(input.rating),
    company: input.company,
    mood_before: input.moodBefore,
    mood_after: input.moodAfter,
    custom_tags: input.customTags,
    watch_note: input.watchNote.trim(),
    display_title: primaryTitle,
    display_cover_url: cover,
    ...(summaryTrimmed !== '' ? { display_summary: summaryTrimmed } : {}),
    ...(input.category != null ? { category: input.category } : {}),
  }

  if (input.binding.kind === 'film') {
    const f = input.binding.film
    return {
      ...shared,
      film_id: f.id,
      film_kinopoisk_id: f.kinopoisk_id,
      film_genres: f.genres ?? [],
      film_title: f.title,
      film_year: f.year,
      film_poster_url: f.poster_url,
      provider: 'kinopoisk',
      external_id: f.kinopoisk_id != null ? String(f.kinopoisk_id) : null,
    }
  }
  if (input.binding.kind === 'catalog_film') {
    const f = input.binding.film
    return {
      ...shared,
      catalog_item_id: input.binding.catalogItemId,
      film_id: f.id,
      film_kinopoisk_id: f.kinopoisk_id,
      film_genres: f.genres ?? [],
      film_title: f.title,
      film_year: f.year,
      film_poster_url: f.poster_url,
      provider: 'kinopoisk',
      external_id: f.kinopoisk_id != null ? String(f.kinopoisk_id) : null,
    }
  }
  if (input.binding.kind === 'catalog_game') {
    return {
      ...shared,
      catalog_item_id: input.binding.catalogItemId,
      film_id: null,
      film_kinopoisk_id: null,
      film_genres: [],
      film_title: primaryTitle,
      film_year: null,
      film_poster_url: cover,
      provider: 'rawg',
      external_id: null,
    }
  }
  if (input.binding.kind === 'youtube_video') {
    const yt = input.binding
    return {
      ...shared,
      film_id: null,
      film_kinopoisk_id: null,
      film_genres: [],
      film_title: primaryTitle,
      film_year: null,
      film_poster_url: cover,
      provider: 'youtube',
      external_id: yt.externalId,
    }
  }
  return {
    ...shared,
    film_id: null,
    film_kinopoisk_id: null,
    film_genres: [],
    film_title: primaryTitle,
    film_year: null,
    film_poster_url: cover,
    provider: 'no_provider',
    external_id: null,
  }
}

export function buildOptimisticFeedMovieCard(
  profile: MyProfile,
  input: OptimisticCreateCardInput,
  tempId: number,
): FeedMovieCard {
  const author = profileAsCardAuthor(profile)
  const base = movieCardBaseFromBinding(input, tempId, profile.id)
  return {
    ...base,
    kind: 'movie_card',
    user_id: profile.id,
    feed_source: 'own_cards',
    card_author: author,
    comments_count: 0,
    comments_preview: [],
  }
}

function prependFeedMovieCard(
  queryClient: QueryClient,
  card: FeedMovieCard,
): void {
  for (const [queryKey] of queryClient.getQueriesData({ queryKey: globalFeedQueryRootKey })) {
    queryClient.setQueryData<InfiniteData<FeedMovieCardPage, string | null>>(queryKey, (old) => {
      if (old == null) {
        return {
          pages: [{ items: [card], next_cursor: null }],
          pageParams: [null],
        }
      }
      const [first, ...rest] = old.pages
      if (first == null) {
        return {
          ...old,
          pages: [{ items: [card], next_cursor: null }],
        }
      }
      const withoutDup = first.items.filter(
        (item) => !(item.kind === 'movie_card' && item.id === card.id),
      )
      return {
        ...old,
        pages: [{ ...first, items: [card, ...withoutDup] }, ...rest],
      }
    })
  }
}

function prependProfileMovieCard(queryClient: QueryClient, userId: string, card: MovieCard): void {
  for (const [queryKey] of queryClient.getQueriesData({
    queryKey: [...profileQueryRootKey, 'cards', userId],
  })) {
    queryClient.setQueryData<InfiniteData<MovieCardPage, string | null>>(queryKey, (old) => {
      if (old == null) {
        return {
          pages: [{ items: [card], next_cursor: null }],
          pageParams: [null],
        }
      }
      const [first, ...rest] = old.pages
      if (first == null) {
        return {
          ...old,
          pages: [{ items: [card], next_cursor: null }],
        }
      }
      const withoutDup = first.items.filter((item) => item.id !== card.id)
      return {
        ...old,
        pages: [{ ...first, items: [card, ...withoutDup] }, ...rest],
      }
    })
  }
}

function removeMovieCardFromFeedCaches(queryClient: QueryClient, cardId: number): void {
  for (const [queryKey] of queryClient.getQueriesData({ queryKey: globalFeedQueryRootKey })) {
    queryClient.setQueryData<InfiniteData<FeedMovieCardPage, string | null>>(queryKey, (old) => {
      if (old == null) {
        return old
      }
      return {
        ...old,
        pages: old.pages.map((page) => ({
          ...page,
          items: page.items.filter((item) => !(item.kind === 'movie_card' && item.id === cardId)),
        })),
      }
    })
  }
}

function removeMovieCardFromProfileCaches(queryClient: QueryClient, userId: string, cardId: number): void {
  for (const [queryKey] of queryClient.getQueriesData({
    queryKey: [...profileQueryRootKey, 'cards', userId],
  })) {
    queryClient.setQueryData<InfiniteData<MovieCardPage, string | null>>(queryKey, (old) => {
      if (old == null) {
        return old
      }
      return {
        ...old,
        pages: old.pages.map((page) => ({
          ...page,
          items: page.items.filter((item) => item.id !== cardId),
        })),
      }
    })
  }
}

export function applyOptimisticCreateMovieCard(
  queryClient: QueryClient,
  profile: MyProfile,
  input: OptimisticCreateCardInput,
  tempId: number,
): FeedMovieCard {
  const feedCard = buildOptimisticFeedMovieCard(profile, input, tempId)
  prependFeedMovieCard(queryClient, feedCard)
  prependProfileMovieCard(queryClient, profile.id, feedCard)
  queryClient.setQueryData<MyProfile>(myProfileQueryKey(), (prev) => {
    if (prev == null) {
      return prev
    }
    return { ...prev, cards_count: prev.cards_count + 1 }
  })
  return feedCard
}

export function rollbackOptimisticCreateMovieCard(
  queryClient: QueryClient,
  userId: string,
  tempId: number,
): void {
  removeMovieCardFromFeedCaches(queryClient, tempId)
  removeMovieCardFromProfileCaches(queryClient, userId, tempId)
}

export type MovieCardRatingPatch = {
  rating: number
  company: CardCompany
  mood_before: CardMoodBefore
  mood_after: CardMoodAfter
  custom_tags: string[]
  watch_note: string
  category?: UserCardCategorySnippet | null
}

function patchMovieCardItem(card: MovieCard, patch: MovieCardRatingPatch): MovieCard {
  return {
    ...card,
    rating: normalizeRating(patch.rating),
    company: patch.company,
    mood_before: patch.mood_before,
    mood_after: patch.mood_after,
    custom_tags: patch.custom_tags,
    watch_note: patch.watch_note.trim(),
    ...(patch.category !== undefined ? { category: patch.category ?? undefined } : {}),
  }
}

function patchFeedMovieCardItem(card: FeedMovieCard, patch: MovieCardRatingPatch): FeedMovieCard {
  return {
    ...card,
    ...patchMovieCardItem(card, patch),
    kind: 'movie_card',
    user_id: card.user_id,
    feed_source: card.feed_source,
    card_author: card.card_author,
    comments_count: card.comments_count,
    comments_preview: card.comments_preview,
  }
}

export function applyOptimisticMovieCardPatch(
  queryClient: QueryClient,
  cardId: number,
  patch: MovieCardRatingPatch,
): void {
  for (const [queryKey] of queryClient.getQueriesData({ queryKey: globalFeedQueryRootKey })) {
    queryClient.setQueryData<InfiniteData<FeedMovieCardPage, string | null>>(queryKey, (old) => {
      if (old == null) {
        return old
      }
      return {
        ...old,
        pages: old.pages.map((page) => ({
          ...page,
          items: page.items.map((item) => {
            if (item.kind !== 'movie_card' || item.id !== cardId) {
              return item
            }
            return patchFeedMovieCardItem(item, patch)
          }),
        })),
      }
    })
  }

  for (const [queryKey] of queryClient.getQueriesData({
    queryKey: [...profileQueryRootKey, 'cards'],
  })) {
    queryClient.setQueryData<InfiniteData<MovieCardPage, string | null>>(queryKey, (old) => {
      if (old == null) {
        return old
      }
      return {
        ...old,
        pages: old.pages.map((page) => ({
          ...page,
          items: page.items.map((item) =>
            item.id === cardId ? patchMovieCardItem(item, patch) : item,
          ),
        })),
      }
    })
  }
}

export function buildOptimisticWatchlistEntry(
  payload: CreateWatchlistEntryBody,
  binding: WatchlistBinding,
  tempEntryId: number,
): WatchlistEntryItem {
  const preview = watchlistBindingPreview(binding)
  let cardId = payload.card_id ?? 'pending'
  if (cardId === 'pending') {
    if (binding.kind === 'film' || binding.kind === 'catalog_film') {
      const kp = binding.film.kinopoisk_id
      cardId = kp != null && kp > 0 ? `kp:${kp}` : `film:${binding.film.id}`
    } else if (binding.kind === 'manual_card') {
      cardId = binding.card_id
    } else if (binding.kind === 'manual') {
      cardId = watchlistCustomCardId(binding.display_title)
    } else if (binding.kind === 'youtube_video') {
      cardId = `youtube:${binding.externalId}`
    } else if (binding.kind === 'catalog_game' || binding.kind === 'catalog_item') {
      cardId = `catalog:${binding.catalogItemId}`
    }
  }
  const year =
    preview.yearLabel !== '—' &&
    preview.yearLabel !== 'Год неизвестен' &&
    preview.yearLabel !== 'YouTube' &&
    !preview.yearLabel.startsWith('Каталог')
      ? Number.parseInt(preview.yearLabel, 10)
      : null
  return {
    entry_id: tempEntryId,
    card_id: cardId,
    planned_user_card_id: null,
    provider: payload.provider_meta != null ? 'custom' : payload.film_id != null ? 'kinopoisk' : 'no_provider',
    title: preview.title,
    poster_url: preview.posterUrl,
    year: Number.isFinite(year ?? NaN) ? year : null,
    watch_tag: payload.watch_tag ?? 'watch_later',
    watch_with_user_id: null,
    watch_with_user_ids: payload.watch_with_user_ids ?? [],
    created_at: new Date().toISOString(),
    film_id: payload.film_id ?? null,
    film_kinopoisk_id: null,
    film_genres: preview.genres,
    catalog_item_id: payload.catalog_item_id ?? null,
    external_id: null,
  }
}

export function applyOptimisticWatchlistAdd(
  queryClient: QueryClient,
  userId: string,
  entry: WatchlistEntryItem,
): void {
  prependWatchlistEntryToCache(queryClient, userId, entry)
  bumpMyProfileWatchlistCount(queryClient, 1)
}

export function reconcileWatchlistEntryAfterCreate(
  queryClient: QueryClient,
  userId: string,
  tempEntryId: number,
  serverEntry: WatchlistEntryItem,
): void {
  removeWatchlistEntryFromCache(queryClient, userId, (item) => item.entry_id === tempEntryId)
  prependWatchlistEntryToCache(queryClient, userId, serverEntry)
}

export function applyOptimisticWatchlistRemove(
  queryClient: QueryClient,
  userId: string,
  predicate: (item: WatchlistEntryItem) => boolean,
): boolean {
  const removed = removeWatchlistEntryFromCache(queryClient, userId, predicate)
  if (removed) {
    bumpMyProfileWatchlistCount(queryClient, -1)
  }
  return removed
}

export async function invalidateAfterRatingMutation(
  queryClient: QueryClient,
  bundleUserId: string | null | undefined,
): Promise<void> {
  if (bundleUserId != null && bundleUserId !== '') {
    void queryClient.invalidateQueries({ queryKey: userMovieCardTagStatsQueryKey(bundleUserId) })
  }
  void queryClient.invalidateQueries({ queryKey: myMovieCardTagStatsQueryKey() })
  await queryClient.invalidateQueries({ queryKey: globalFeedQueryRootKey, refetchType: 'active' })
  void queryClient.invalidateQueries({ queryKey: [...profileQueryRootKey, 'cards'] })
  void queryClient.invalidateQueries({ queryKey: ['profile', 'streak'] })
}

export async function invalidateAfterWatchlistMutation(queryClient: QueryClient): Promise<void> {
  await queryClient.invalidateQueries({ queryKey: watchlistListPartialQueryKey })
  void queryClient.invalidateQueries({ queryKey: ['watchlistOverlaps'] })
}

export async function removeWatchlistEntryOptimistic(
  queryClient: QueryClient,
  userId: string,
  predicate: (item: WatchlistEntryItem) => boolean,
  deleteFn: () => Promise<void>,
): Promise<{ ok: true } | { ok: false; error: string }> {
  if (userId.trim() === '') {
    return { ok: false, error: 'Не удалось убрать из списка' }
  }
  await cancelQueriesForRoots(queryClient, watchlistMutationSnapshotRoots)
  const cacheSnapshot = snapshotQueries(queryClient, watchlistMutationSnapshotRoots)
  applyOptimisticWatchlistRemove(queryClient, userId, predicate)
  try {
    await deleteFn()
    clearMyProfileBundleCache()
    await invalidateAfterWatchlistMutation(queryClient)
    return { ok: true }
  } catch (e) {
    restoreQueries(queryClient, cacheSnapshot)
    if (isLikelyNetworkError(e)) {
      return { ok: false, error: copy.states.error.network }
    }
    if (e instanceof ApiError) {
      return { ok: false, error: formatApiDetail(e.detail) }
    }
    return { ok: false, error: 'Не удалось убрать из списка' }
  }
}
