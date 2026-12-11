import type { InfiniteData } from '@tanstack/react-query'

import type { FeedMovieCardPage } from '../api/feedListPageTypes'
import type { GlobalFeedKind } from '../api/profileTypes'
import { readCachedGlobalFeedPage, type GlobalFeedCacheBlob } from './globalFeedCacheStorage'
import { readMyProfileBundleCache } from './myProfileBundleCache'

type FeedCacheKey = string

function feedCacheKey(userId: string, kind: GlobalFeedKind, excludeOwn: boolean): FeedCacheKey {
  return `${userId}:${kind}:${excludeOwn ? '1' : '0'}`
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
  excludeOwn: boolean,
): GlobalFeedCacheBlob | undefined {
  return snapshotByKey.get(feedCacheKey(userId, kind, excludeOwn))
}

export function peekHydratedGlobalFeedPayload(
  userId: string,
  kind: GlobalFeedKind,
  excludeOwn: boolean,
): InfiniteData<FeedMovieCardPage, string | null> | undefined {
  return peekHydratedGlobalFeed(userId, kind, excludeOwn)?.payload
}

function viewerUserIdFromProfileCache(): string | null {
  const bundle = readMyProfileBundleCache()
  const profile = bundle?.profile
  if (profile == null || typeof profile.id !== 'number') {
    return null
  }
  return String(profile.id)
}

async function hydrateOne(userId: string, kind: GlobalFeedKind, excludeOwn: boolean) {
  const blob = await readCachedGlobalFeedPage(userId, kind, excludeOwn)
  if (blob == null) {
    return
  }
  snapshotByKey.set(feedCacheKey(userId, kind, excludeOwn), blob)
  emit()
}

/** Call once at app boot — primes in-memory feed snapshots before first paint completes. */
export function startGlobalFeedCacheHydration(): void {
  const userId = viewerUserIdFromProfileCache()
  if (userId == null) {
    return
  }
  const kinds: GlobalFeedKind[] = ['for_you', 'all', 'posts', 'cards']
  for (const kind of kinds) {
    void hydrateOne(userId, kind, false)
    void hydrateOne(userId, kind, true)
  }
}

export function rememberHydratedGlobalFeed(
  userId: string,
  kind: GlobalFeedKind,
  excludeOwn: boolean,
  payload: InfiniteData<FeedMovieCardPage, string | null>,
): void {
  snapshotByKey.set(feedCacheKey(userId, kind, excludeOwn), {
    storedAt: Date.now(),
    payload,
  })
  emit()
}