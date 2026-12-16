import { describe, expect, it } from 'vitest'

import type { WatchlistEntryItem } from '../../api/profileTypes'
import { watchlistEntryOpenPath } from '../watchlistEntryOpenPath'

function item(partial: Partial<WatchlistEntryItem>): WatchlistEntryItem {
  return {
    entry_id: 1,
    card_id: 'kp:1',
    provider: 'kinopoisk',
    title: 'T',
    watch_tag: 'watch_later',
    created_at: '2026-01-01T00:00:00Z',
    film_genres: [],
    ...partial,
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