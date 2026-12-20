import { afterEach, describe, expect, it } from 'vitest'

import {
  normalizeViewerIdForRecentCards,
  readRecentCardViews,
  recordRecentCardView,
} from '../recentCardViews'

const VIEWER = 'u83128ffb7116'

afterEach(() => {
  localStorage.clear()
})

describe('recentCardViews', () => {
  it('records and reads by string viewer id', () => {
    recordRecentCardView(VIEWER, {
      id: 42,
      film_title: 'Test Film',
      film_poster_url: null,
    })
    const rows = readRecentCardViews(VIEWER)
    expect(rows).toHaveLength(1)
    expect(rows[0]?.id).toBe(42)
    expect(rows[0]?.film_title).toBe('Test Film')
  })

  it('normalizes numeric viewer id for storage key', () => {
    recordRecentCardView(99, {
      id: 1,
      film_title: 'A',
      film_poster_url: null,
    })
    expect(readRecentCardViews('99')).toHaveLength(1)
  })

  it('rejects empty viewer id', () => {
    recordRecentCardView('', {
      id: 1,
      film_title: 'A',
      film_poster_url: null,
    })
    expect(readRecentCardViews('')).toEqual([])
    expect(normalizeViewerIdForRecentCards(null)).toBe('')
  })
})
