import type { InfiniteData } from '@tanstack/react-query'

import type { FeedMovieCardPage } from '../api/feedListPageTypes'
import type { GlobalFeedKind } from '../api/profileTypes'
import { readCachedGlobalFeedPage, type GlobalFeedCacheBlob } from './globalFeedCacheStorage'
import { readMyProfileBundleCache } from './myProfileBundleCache'

type FeedCacheKey = string

function feedCacheKey(userId: string, kind: GlobalFeedKind, excludeNews: boolean): FeedCacheKey {
  return `${userId}:${kind}:${excludeNews ? '1' : '0'}`
}

const snapshotByKey = new Map<FeedCacheKey, GlobalFeedCacheBlob>()
const listeners = new Set<() => void>()

function emit() {
  for (const listener of listeners) {
    listener()
  }
}

export function subscribeGlobalFeedCacheHydration(listener: () => void): () => void {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

export function peekHydratedGlobalFeed(
  userId: string,
  kind: GlobalFeedKind,
  excludeNews = false,
): GlobalFeedCacheBlob | undefined {
  return snapshotByKey.get(feedCacheKey(userId, kind, excludeNews))
}

export function peekHydratedGlobalFeedPayload(
  userId: string,
  kind: GlobalFeedKind,
  excludeNews = false,
): InfiniteData<FeedMovieCardPage, string | null> | undefined {
  return peekHydratedGlobalFeed(userId, kind, excludeNews)?.payload
}

function viewerUserIdFromProfileCache(): string | null {
  const bundle = readMyProfileBundleCache()
  const profile = bundle?.profile
  if (profile == null || typeof profile.id !== 'string') {
    return null
  }
  return profile.id
}

async function hydrateOne(userId: string, kind: GlobalFeedKind, excludeNews: boolean) {
  const blob = await readCachedGlobalFeedPage(userId, kind, excludeNews)
  if (blob == null) {
    return
  }
  snapshotByKey.set(feedCacheKey(userId, kind, excludeNews), blob)
  emit()
}

/** Call once at app boot — primes in-memory feed snapshots before first paint completes. */
export function startGlobalFeedCacheHydration(): void {
  const userId = viewerUserIdFromProfileCache()
  if (userId == null) {
    return
  }
  const kindsWithExclude: GlobalFeedKind[] = ['all', 'not_seen']
  for (const kind of kindsWithExclude) {
    void hydrateOne(userId, kind, false)
    void hydrateOne(userId, kind, true)
  }
  void hydrateOne(userId, 'news', false)
}

export function rememberHydratedGlobalFeed(
  userId: string,
  kind: GlobalFeedKind,
  payload: InfiniteData<FeedMovieCardPage, string | null>,
  excludeNews = false,
): void {
  snapshotByKey.set(feedCacheKey(userId, kind, excludeNews), {
    storedAt: Date.now(),
    payload,
  })
  emit()
}
