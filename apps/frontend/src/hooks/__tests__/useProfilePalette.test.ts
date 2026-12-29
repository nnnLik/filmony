import { describe, expect, it } from 'vitest'

import type { MovieCard } from '../../api/profileTypes'
import { resolveProfilePalette } from '../useProfilePalette'

function movieCard(overrides: Partial<MovieCard> = {}): MovieCard {
  return {
    id: 1,
    film_id: 1,
    film_kinopoisk_id: 1,
    film_genres: [],
    film_title: 'Test',
    film_year: 2000,
    film_poster_url: null,
    provider: 'kinopoisk',
    external_id: null,
    display_title: 'Test',
    rating: 8,
    company: 'alone',
    mood_before: 'relax',
    mood_after: 'enjoyed',
    custom_tags: [],
    ...overrides,
  }
}

describe('resolveProfilePalette', () => {
  it('returns the first readable film palette mapped to primary/accent/muted', () => {
    const movies = [
      movieCard({ id: 1 }),
      movieCard({
        id: 2,
        palette_dominant: '#112233',
        palette_accent: '#445566',
        palette_muted: '#778899',
      }),
      movieCard({
        id: 3,
        palette_dominant: '#aabbcc',
        palette_accent: '#ddeeff',
        palette_muted: '#010203',
      }),
    ]

    expect(resolveProfilePalette(movies)).toEqual({
      primary: '#112233',
      accent: '#445566',
      muted: '#778899',
    })
  })

  it('returns fallback colors when no movie has a readable palette', () => {
    expect(resolveProfilePalette([])).toEqual({
      primary: '#5eead4',
      accent: '#5eead4',
      muted: '#7f95ab',
    })
    expect(
      resolveProfilePalette([
        movieCard({ palette_dominant: null, palette_accent: '#445566', palette_muted: '#778899' }),
        movieCard({ id: 2, palette_dominant: 'not-a-hex' }),
      ]),
    ).toEqual({
      primary: '#5eead4',
      accent: '#5eead4',
      muted: '#7f95ab',
    })
  })
})
