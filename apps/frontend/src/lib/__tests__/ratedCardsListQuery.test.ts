import { describe, expect, it } from 'vitest'

import {
  DEFAULT_RATED_CARDS_QUERY,
  mergeRatedCardsFilterSearchParams,
  ratedCardsQueryFromSearchParams,
  ratedCardsQueryKey,
  ratedCardsQueryToSearchParams,
  ratedCardsToListParams,
} from '../ratedCardsListQuery'

describe('ratedCardsListQuery url helpers', () => {
  it('serializes only non-default filter values', () => {
    const query = {
      ...DEFAULT_RATED_CARDS_QUERY,
      sort: 'rating_desc' as const,
      filmTitle: 'thriller',
      tags: ['noir', 'neo-noir'],
      favoritesOnly: true,
    }

    const params = ratedCardsQueryToSearchParams(query)

    expect(params.get('sort')).toBe('rating_desc')
    expect(params.get('filmTitle')).toBe('thriller')
    expect(params.get('tags')).toBe('noir,neo-noir')
    expect(params.get('favoritesOnly')).toBe('1')
    expect(params.get('yearMin')).toBeNull()
  })

  it('restores a non-default filter query from search params', () => {
    const params = new URLSearchParams(
      'sort=rating_desc&filmTitle=thriller&tags=noir,neo-noir&favoritesOnly=1&company=friends&moodBefore=thrill&categoryId=3',
    )

    const query = ratedCardsQueryFromSearchParams(params)

    expect(query).toEqual({
      ...DEFAULT_RATED_CARDS_QUERY,
      sort: 'rating_desc',
      filmTitle: 'thriller',
      tags: ['noir', 'neo-noir'],
      favoritesOnly: true,
      company: 'friends',
      moodBefore: 'thrill',
      categoryId: '3',
    })
  })

  it('falls back to defaults for invalid search params', () => {
    const params = new URLSearchParams(
      'sort=invalid&company=unknown&moodBefore=bad&moodAfter=bad&favoritesOnly=maybe',
    )

    expect(ratedCardsQueryFromSearchParams(params)).toEqual(DEFAULT_RATED_CARDS_QUERY)
  })

  it('round-trips through url helpers', () => {
    const query = {
      ...DEFAULT_RATED_CARDS_QUERY,
      sort: 'rating_asc' as const,
      filmTitle: 'matrix',
      yearMin: '1990',
      yearMax: '2000',
      moodAfter: 'enjoyed' as const,
      categoryId: '12',
    }

    const restored = ratedCardsQueryFromSearchParams(ratedCardsQueryToSearchParams(query))

    expect(ratedCardsQueryKey(restored)).toBe(ratedCardsQueryKey(query))
  })

  it('replaces only filter keys when merging search params', () => {
    const existing = new URLSearchParams('filmTitle=old&tab=posts&sort=recent')
    const filters = ratedCardsQueryToSearchParams({
      ...DEFAULT_RATED_CARDS_QUERY,
      filmTitle: 'new',
      sort: 'rating_desc',
    })

    const merged = mergeRatedCardsFilterSearchParams(existing, filters)

    expect(merged.get('tab')).toBe('posts')
    expect(merged.get('filmTitle')).toBe('new')
    expect(merged.get('sort')).toBe('rating_desc')
  })

  it('serializes ratingBucket and maps to API rating_min/rating_max', () => {
    const params = ratedCardsQueryToSearchParams({
      ...DEFAULT_RATED_CARDS_QUERY,
      ratingBucket: 5,
    })
    expect(params.get('ratingBucket')).toBe('5')

    const restored = ratedCardsQueryFromSearchParams(params)
    expect(restored.ratingBucket).toBe(5)

    expect(ratedCardsToListParams(restored)).toMatchObject({
      ratingMin: 5,
      ratingMax: 6,
    })

    const bucketOne = ratedCardsToListParams({
      ...DEFAULT_RATED_CARDS_QUERY,
      ratingBucket: 1,
    })
    expect(bucketOne).toEqual(expect.objectContaining({ ratingMax: 2 }))
    expect(bucketOne).not.toHaveProperty('ratingMin')

    const bucketTen = ratedCardsToListParams({
      ...DEFAULT_RATED_CARDS_QUERY,
      ratingBucket: 10,
    })
    expect(bucketTen).toEqual(expect.objectContaining({ ratingMin: 10 }))
    expect(bucketTen).not.toHaveProperty('ratingMax')
  })

  it('round-trips ratingBucket through URL helpers', () => {
    const query = {
      ...DEFAULT_RATED_CARDS_QUERY,
      ratingBucket: 3 as const,
    }
    const restored = ratedCardsQueryFromSearchParams(ratedCardsQueryToSearchParams(query))
    expect(restored.ratingBucket).toBe(3)
    expect(ratedCardsQueryKey(restored)).toBe(ratedCardsQueryKey(query))
  })

  it('serializes completedOn for heatmap drill-down', () => {
    const params = ratedCardsQueryToSearchParams({
      ...DEFAULT_RATED_CARDS_QUERY,
      completedOn: '2026-06-01',
      categoryId: '4',
    })
    expect(params.get('completedOn')).toBe('2026-06-01')
    expect(params.get('categoryId')).toBe('4')

    const restored = ratedCardsQueryFromSearchParams(params)
    expect(restored.completedOn).toBe('2026-06-01')

    const listParams = ratedCardsToListParams(restored)
    expect(listParams.completedOn).toBe('2026-06-01')
    expect(listParams.categoryId).toBe(4)
  })
})
