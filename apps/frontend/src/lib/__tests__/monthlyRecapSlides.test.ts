import { describe, expect, it } from 'vitest'

import type { MonthlyRecap } from '../../api/profileTypes'
import { buildMonthlyRecapSlides, filmsWord, mosaicPosterUrls } from '../monthlyRecapSlides'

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

describe('buildMonthlyRecapSlides', () => {
  it('returns empty list when no ratings', () => {
    expect(buildMonthlyRecapSlides(baseRecap({ total_rated: 0 }))).toEqual([])
  })

  it('skips top slide without films', () => {
    const slides = buildMonthlyRecapSlides(baseRecap({ top_films: [] }))
    expect(slides.map((s) => s.kind)).toEqual(['cover', 'volume', 'taste', 'finale'])
  })

  it('skips people slide when director and actor missing', () => {
    const slides = buildMonthlyRecapSlides(
      baseRecap({ top_director_name: null, top_actor_name: null }),
    )
    expect(slides.some((s) => s.kind === 'people')).toBe(false)
  })

  it('includes people slide when actor present', () => {
    const slides = buildMonthlyRecapSlides(
      baseRecap({
        top_actor_name: 'Actor',
        top_actor_count: 3,
      }),
    )
    expect(slides.some((s) => s.kind === 'people')).toBe(true)
  })
})

describe('mosaicPosterUrls', () => {
  it('prefers cover_posters then top_films', () => {
    const urls = mosaicPosterUrls(
      baseRecap({
        cover_posters: ['https://a/1.jpg', 'https://a/2.jpg'],
        top_films: [
          { card_id: 1, film_id: 1, title: 'A', poster_url: 'https://b/1.jpg', rating: 9 },
        ],
      }),
    )
    expect(urls).toEqual(['https://a/1.jpg', 'https://a/2.jpg', 'https://b/1.jpg'])
  })
})

describe('filmsWord', () => {
  it('inflects russian film nouns', () => {
    expect(filmsWord(1)).toBe('фильм')
    expect(filmsWord(3)).toBe('фильма')
    expect(filmsWord(5)).toBe('фильмов')
  })
})
