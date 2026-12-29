import type { InfiniteData, QueryClient } from '@tanstack/react-query'

import type { MyProfile, WatchlistEntryItem, WatchlistEntryPage } from '../api/profileTypes'
import { myProfileQueryKey, profileQueryRootKey, userWatchlistQueryKey } from './profileQueryKeys'

/** Partial key — invalidates every user's watchlist infinite query. */
export const watchlistListPartialQueryKey = [...profileQueryRootKey, 'watchlist'] as const

export function myProfileUserId(queryClient: QueryClient): string {
  return queryClient.getQueryData<MyProfile>(myProfileQueryKey())?.id ?? ''
}

export async function invalidateUserWatchlistQueries(queryClient: QueryClient): Promise<void> {
  await queryClient.invalidateQueries({ queryKey: watchlistListPartialQueryKey })
}

export function prependWatchlistEntryToCache(
  queryClient: QueryClient,
  userId: string,
  entry: WatchlistEntryItem,
): void {
  if (userId.trim() === '') {
    return
  }
  const key = userWatchlistQueryKey(userId)
  queryClient.setQueryData<InfiniteData<WatchlistEntryPage, string | null>>(key, (old) => {
    const dedupe = (items: WatchlistEntryItem[]) =>
      items.some((it) => it.entry_id === entry.entry_id || it.card_id === entry.card_id)

    if (old == null) {
      return {
        pages: [{ items: [entry], next_cursor: null }],
        pageParams: [null],
      }
    }
    if (old.pages.some((p) => dedupe(p.items))) {
      return old
    }
    const [first, ...rest] = old.pages
    if (first == null) {
      return {
        ...old,
        pages: [{ items: [entry], next_cursor: null }],
      }
    }
    return {
      ...old,
      pages: [{ ...first, items: [entry, ...first.items] }, ...rest],
    }
  })
}

export function removeWatchlistEntryFromCache(
  queryClient: QueryClient,
  userId: string,
  predicate: (item: WatchlistEntryItem) => boolean,
): boolean {
  if (userId.trim() === '') {
    return false
  }
  let removed = false
  const key = userWatchlistQueryKey(userId)
  queryClient.setQueryData<InfiniteData<WatchlistEntryPage, string | null>>(key, (old) => {
    if (old == null) {
      return old
    }
    return {
      ...old,
      pages: old.pages.map((page) => {
        const nextItems = page.items.filter((item) => !predicate(item))
        if (nextItems.length !== page.items.length) {
          removed = true
        }
        return { ...page, items: nextItems }
      }),
    }
  })
  return removed
}

export function bumpMyProfileWatchlistCount(queryClient: QueryClient, delta: number): void {
  if (delta === 0) {
    return
  }
  queryClient.setQueryData<MyProfile>(myProfileQueryKey(), (prev) => {
    if (prev == null) {
      return prev
    }
    const next = Math.max(0, (prev.watchlist_count ?? 0) + delta)
    return { ...prev, watchlist_count: next }
  })
}
