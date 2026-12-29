import { describe, expect, it } from 'vitest'

import {
  buildSpectrumCountsFromDistribution,
  parseRatingSpectrumBucketParam,
  ratingToSpectrumBucket,
  spectrumBucketToApiRange,
} from '../ratingSpectrumBuckets'

describe('ratingSpectrumBuckets', () => {
  it('maps ratings to spectrum buckets', () => {
    expect(ratingToSpectrumBucket(0.5)).toBe(1)
    expect(ratingToSpectrumBucket(1.9)).toBe(1)
    expect(ratingToSpectrumBucket(2)).toBe(2)
    expect(ratingToSpectrumBucket(2.7)).toBe(2)
    expect(ratingToSpectrumBucket(9.5)).toBe(9)
    expect(ratingToSpectrumBucket(10)).toBe(10)
    expect(ratingToSpectrumBucket(10.5)).toBe(10)
  })

  it('maps buckets to exclusive-max API ranges', () => {
    expect(spectrumBucketToApiRange(1)).toEqual({ ratingMax: 2 })
    expect(spectrumBucketToApiRange(5)).toEqual({ ratingMin: 5, ratingMax: 6 })
    expect(spectrumBucketToApiRange(9)).toEqual({ ratingMin: 9, ratingMax: 10 })
    expect(spectrumBucketToApiRange(10)).toEqual({ ratingMin: 10 })
  })

  it('parses ratingBucket URL param values', () => {
    expect(parseRatingSpectrumBucketParam(null)).toBe('')
    expect(parseRatingSpectrumBucketParam('')).toBe('')
    expect(parseRatingSpectrumBucketParam('7')).toBe(7)
    expect(parseRatingSpectrumBucketParam('11')).toBe('')
    expect(parseRatingSpectrumBucketParam('bad')).toBe('')
  })

  it('aggregates rating_distribution into ten bucket counts', () => {
    const counts = buildSpectrumCountsFromDistribution([
      { rating: 0.5, count: 2 },
      { rating: 1.5, count: 1 },
      { rating: 2, count: 3 },
      { rating: 5.5, count: 4 },
      { rating: 10, count: 5 },
    ])

    expect(counts).toHaveLength(10)
    expect(counts[0]).toBe(3)
    expect(counts[1]).toBe(3)
    expect(counts[4]).toBe(4)
    expect(counts[9]).toBe(5)
    expect(counts[2]).toBe(0)
  })
})
