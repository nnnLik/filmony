import { describe, expect, it } from 'vitest'

import type { MonthlyRecap } from '../../api/profileTypes'
import { monthlyRecapSeed, pickCopyVariant } from '../copy/monthlyRecap'
import {
  activityDayCount,
  buildMonthlyRecapSlides,
  pickSurprise,
  weekdayActivityCounts,
} from '../monthlyRecapModules'

function baseRecap(overrides: Partial<MonthlyRecap> = {}): MonthlyRecap {
  return {
    year: 2025,
    month: 11,
    total_rated: 12,
    average_rating: 7.4,
    top_films: [{ card_id: 1, film_id: 1, title: 'A', poster_url: null, rating: 9 }],
    new_stamps: [],
    marathons_unlocked: [],
    peak_activity_date: '2025-11-16',
    peak_activity_count: 4,
    genre_of_month: 'Драма',
    activity_days: [{ date: '2025-11-16', count: 4 }],
    ...overrides,
  }
}

describe('buildMonthlyRecapSlides registry', () => {
  it('keeps core slides for a quiet month', () => {
    const slides = buildMonthlyRecapSlides(
      baseRecap({
        total_rated: 1,
        top_films: [{ card_id: 1, film_id: 1, title: 'A', poster_url: null, rating: 8 }],
        genre_of_month: null,
        activity_days: [{ date: '2025-11-02', count: 1 }],
      }),
      'user-1',
    )
    expect(slides.map((s) => s.kind)).toEqual(['cover', 'volume', 'top', 'finale'])
  })

  it('adds rhythm when four activity days exist', () => {
    const slides = buildMonthlyRecapSlides(
      baseRecap({
        activity_days: [
          { date: '2025-11-03', count: 1 },
          { date: '2025-11-04', count: 1 },
          { date: '2025-11-05', count: 1 },
          { date: '2025-11-06', count: 1 },
        ],
      }),
      'user-1',
    )
    expect(slides.some((s) => s.kind === 'rhythm')).toBe(true)
  })

  it('is stable for the same user and month', () => {
    const recap = baseRecap({
      vs_previous_total_rated: 2,
      prev_total_rated: 10,
      new_countries_count: 1,
      rating_contrast: {
        compared_count: 4,
        agreement_percent: 50,
        avg_delta: 0.4,
        higher_count: 1,
        lower_count: 1,
        source: 'kinopoisk',
      },
      activity_days: [
        { date: '2025-11-03', count: 1 },
        { date: '2025-11-04', count: 1 },
        { date: '2025-11-05', count: 1 },
        { date: '2025-11-06', count: 1 },
      ],
    })
    const first = buildMonthlyRecapSlides(recap, 'user-1').map((s) => s.kind)
    const second = buildMonthlyRecapSlides(recap, 'user-1').map((s) => s.kind)
    expect(second).toEqual(first)
    expect(first.length).toBeLessThanOrEqual(8)
  })

  it('shows at most one surprise', () => {
    const recap = baseRecap({
      new_countries_count: 2,
      top_director_name: 'Dir',
      top_director_count: 8,
      franchise_breakdown: [{ franchise_key: 'x', label: 'X', count: 3 }],
      collection_deltas: [{ collection_slug: 'c', title: 'C', films_rated_in_period: 4 }],
      is_return_month: true,
      is_record_month: true,
    })
    const slides = buildMonthlyRecapSlides(recap, 'user-1')
    expect(slides.filter((s) => s.kind === 'surprise')).toHaveLength(1)
    expect(pickSurprise(recap, monthlyRecapSeed('user-1', 2025, 11))).toBe('record')
  })
})

describe('weekdayActivityCounts', () => {
  it('buckets UTC dates into Monday-first columns', () => {
    const counts = weekdayActivityCounts(
      baseRecap({
        activity_days: [
          { date: '2025-11-03', count: 2 },
          { date: '2025-11-04', count: 1 },
        ],
      }),
    )
    expect(activityDayCount(baseRecap({ activity_days: [{ date: '2025-11-03', count: 2 }] }))).toBe(1)
    expect(counts[0]).toBe(2)
    expect(counts[1]).toBe(1)
  })
})

describe('pickCopyVariant', () => {
  it('returns the same variant for the same seed', () => {
    const variants = ['a', 'b', 'c']
    expect(pickCopyVariant('u:2025:11', 'cover', variants)).toBe(
      pickCopyVariant('u:2025:11', 'cover', variants),
    )
  })
})
