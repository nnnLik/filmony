import { describe, expect, it } from 'vitest'

import type { MovieCard } from '../../api/profileTypes'
import { peekPrefetchedMovieCard, storePrefetchedMovieCard } from '../detailResourcePrefetch'

describe('detailResourcePrefetch', () => {
  it('stores and peeks movie cards by id', () => {
    const card = { id: 42 } as MovieCard
    storePrefetchedMovieCard(card)
    expect(peekPrefetchedMovieCard(42)).toBe(card)
    expect(peekPrefetchedMovieCard(99)).toBeUndefined()
  })
})