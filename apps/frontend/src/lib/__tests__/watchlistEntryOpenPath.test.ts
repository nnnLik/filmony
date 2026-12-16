import { describe, expect, it } from 'vitest'

import type { WatchlistEntryItem } from '../../api/profileTypes'
import { watchlistEntryOpenPath } from '../watchlistEntryOpenPath'

function item(partial: Partial<WatchlistEntryItem> = {}): WatchlistEntryItem {
  return {
    ...partial,
    entry_id: partial.entry_id ?? 1,
    card_id: partial.card_id ?? 'kp:1',
    provider: partial.provider ?? 'kinopoisk',
    title: partial.title ?? 'T',
    poster_url: partial.poster_url ?? null,
    year: partial.year ?? null,
    watch_tag: partial.watch_tag ?? 'watch_later',
    watch_with_user_id: partial.watch_with_user_id ?? null,
    created_at: partial.created_at ?? '2026-01-01T00:00:00Z',
    film_id: partial.film_id ?? null,
    film_kinopoisk_id: partial.film_kinopoisk_id ?? null,
    film_genres: partial.film_genres ?? [],
    catalog_item_id: partial.catalog_item_id ?? null,
    external_id: partial.external_id ?? null,
  }
}

describe('watchlistEntryOpenPath', () => {
  it('opens planned card detail when planned_user_card_id is set', () => {
    expect(watchlistEntryOpenPath(item({ planned_user_card_id: 9 }))).toBe('/cards/9')
  })

  it('opens rate flow for film when planned card is missing', () => {
    expect(watchlistEntryOpenPath(item({ film_id: 42, planned_user_card_id: null }))).toBe(
      '/cards/new?filmId=42',
    )
  })

  it('does not link to watchlist/new for kinopoisk film', () => {
    const href = watchlistEntryOpenPath(item({ film_id: 5, card_id: 'kp:99' }))
    expect(href).not.toContain('/watchlist/new')
    expect(href).toBe('/cards/new?filmId=5')
  })
})