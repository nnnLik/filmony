import { describe, expect, it } from 'vitest'

import type { FeedPostInFeed } from '../../api/feedInFeedTypes'
import type { MovieCard } from '../../api/profileTypes'
import {
  peekPrefetchedFeedPost,
  peekPrefetchedMovieCard,
  storePrefetchedFeedPost,
  storePrefetchedMovieCard,
} from '../detailResourcePrefetch'

describe('detailResourcePrefetch', () => {
  it('stores and peeks movie cards by id', () => {
    const card = { id: 42 } as MovieCard
    storePrefetchedMovieCard(card)
    expect(peekPrefetchedMovieCard(42)).toBe(card)
    expect(peekPrefetchedMovieCard(99)).toBeUndefined()
  })

  it('stores and peeks feed posts by id', () => {
    const post = { id: 7 } as FeedPostInFeed
    storePrefetchedFeedPost(post)
    expect(peekPrefetchedFeedPost(7)).toBe(post)
    expect(peekPrefetchedFeedPost(1)).toBeUndefined()
  })
})