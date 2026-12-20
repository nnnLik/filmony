import { QueryClient, type InfiniteData } from '@tanstack/react-query'
import { describe, expect, it } from 'vitest'

import type { WatchlistEntryItem, WatchlistEntryPage } from '../../api/profileTypes'
import { userWatchlistQueryKey } from '../profileQueryKeys'
import { prependWatchlistEntryToCache } from '../watchlistQueryCache'

function readWatchlistCache(
  qc: QueryClient,
  userId: string,
): InfiniteData<WatchlistEntryPage, string | null> | undefined {
  return qc.getQueryData<InfiniteData<WatchlistEntryPage, string | null>>(userWatchlistQueryKey(userId))
}

function entry(id: number, cardId: string): WatchlistEntryItem {
  return {
    entry_id: id,
    card_id: cardId,
    provider: 'kinopoisk',
    title: `Film ${id}`,
    poster_url: null,
    year: null,
    watch_tag: 'watch_later',
    watch_with_user_id: null,
    watch_with_user_ids: [],
    created_at: '2026-12-20T12:00:00Z',
    film_id: id,
    film_kinopoisk_id: id,
    film_genres: [],
    catalog_item_id: null,
    external_id: String(id),
    planned_user_card_id: id + 1000,
  }
}

describe('prependWatchlistEntryToCache', () => {
  it('seeds cache when watchlist was never loaded', () => {
    const qc = new QueryClient()
    const userId = 'user-a'
    prependWatchlistEntryToCache(qc, userId, entry(1, 'kp:1'))
    const data = readWatchlistCache(qc, userId)
    expect(data?.pages[0]?.items).toHaveLength(1)
    expect(data?.pages[0]?.items[0]?.card_id).toBe('kp:1')
  })

  it('prepends to first page and dedupes by card_id', () => {
    const qc = new QueryClient()
    const userId = 'user-b'
    const key = userWatchlistQueryKey(userId)
    qc.setQueryData<InfiniteData<WatchlistEntryPage, string | null>>(key, {
      pages: [{ items: [entry(2, 'kp:2')], next_cursor: null }],
      pageParams: [null],
    })
    prependWatchlistEntryToCache(qc, userId, entry(1, 'kp:1'))
    let data = readWatchlistCache(qc, userId)
    expect(data?.pages[0]?.items.map((i) => i.card_id)).toEqual(['kp:1', 'kp:2'])

    prependWatchlistEntryToCache(qc, userId, entry(99, 'kp:1'))
    data = readWatchlistCache(qc, userId)
    expect(data?.pages[0]?.items).toHaveLength(2)
  })
})