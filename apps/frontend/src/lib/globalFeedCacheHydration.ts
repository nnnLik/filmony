import type { InfiniteData } from '@tanstack/react-query'

import type { FeedMovieCardPage } from '../api/feedListPageTypes'
import type { GlobalFeedKind } from '../api/profileTypes'
import { readCachedGlobalFeedPage, type GlobalFeedCacheBlob } from './globalFeedCacheStorage'
import { readMyProfileBundleCache } from './myProfileBundleCache'

type FeedCacheKey = string

function feedCacheKey(userId: string, kind: GlobalFeedKind): FeedCacheKey {
  return `${userId}:${kind}`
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
): GlobalFeedCacheBlob | undefined {
  return snapshotByKey.get(feedCacheKey(userId, kind))
}

export function peekHydratedGlobalFeedPayload(
  userId: string,
  kind: GlobalFeedKind,
): InfiniteData<FeedMovieCardPage, string | null> | undefined {
  return peekHydratedGlobalFeed(userId, kind)?.payload
}

function viewerUserIdFromProfileCache(): string | null {
  const bundle = readMyProfileBundleCache()
  const profile = bundle?.profile
  if (profile == null || typeof profile.id !== 'number') {
    return null
  }
  return String(profile.id)
}

async function hydrateOne(userId: string, kind: GlobalFeedKind) {
  const blob = await readCachedGlobalFeedPage(userId, kind)
  if (blob == null) {
    return
  }
  snapshotByKey.set(feedCacheKey(userId, kind), blob)
  emit()
}

/** Call once at app boot — primes in-memory feed snapshots before first paint completes. */
export function startGlobalFeedCacheHydration(): void {
  const userId = viewerUserIdFromProfileCache()
  if (userId == null) {
    return
  }
  const kinds: GlobalFeedKind[] = ['all', 'not_seen', 'news']
  for (const kind of kinds) {
    void hydrateOne(userId, kind)
  }
}

export function rememberHydratedGlobalFeed(
  userId: string,
  kind: GlobalFeedKind,
  payload: InfiniteData<FeedMovieCardPage, string | null>,
): void {
  snapshotByKey.set(feedCacheKey(userId, kind), {
    storedAt: Date.now(),
    payload,
  })
  emit()
}
