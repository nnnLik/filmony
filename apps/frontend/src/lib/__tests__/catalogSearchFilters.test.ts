import { describe, expect, it } from 'vitest'

import {
  applyCatalogSearchFiltersToSearchParams,
  DEFAULT_CATALOG_SEARCH_FILTERS,
  parseCatalogSearchFilters,
  serializeCatalogSearchFilters,
} from '../catalogSearchFilters'

describe('catalogSearchFilters', () => {
  it('parses defaults from empty search params', () => {
    expect(parseCatalogSearchFilters(new URLSearchParams())).toEqual(DEFAULT_CATALOG_SEARCH_FILTERS)
  })

  it('round-trips chip state to query string', () => {
    const state = {
      tab: 'cards' as const,
      sort: 'avg_rating' as const,
      period: 'month' as const,
      q: 'matrix',
      minFollowingRating: 8,
      inViewerCollections: true,
    }
    const serialized = serializeCatalogSearchFilters(state)
    expect(serialized).toBe(
      'sort=avg_rating&period=month&q=matrix&min_following_rating=8&in_viewer_collections=1',
    )
    const parsed = parseCatalogSearchFilters(new URLSearchParams(serialized))
    expect(parsed).toEqual(state)
  })

  it('clears default keys when applying to existing params', () => {
    const next = applyCatalogSearchFiltersToSearchParams(
      new URLSearchParams('tab=people&sort=popularity&foo=1'),
      DEFAULT_CATALOG_SEARCH_FILTERS,
    )
    expect(next.get('foo')).toBe('1')
    expect(next.get('tab')).toBeNull()
    expect(next.get('sort')).toBeNull()
  })
})
