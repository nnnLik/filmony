import type { RatingDistributionItem } from '../api/profileTypes'

/** UI spectrum segment 1–10; empty string means no rating filter. */
export type RatingSpectrumBucket = 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10

export type RatingSpectrumApiRange = {
  ratingMin?: number
  ratingMax?: number
}

const SPECTRUM_BUCKET_VALUES: RatingSpectrumBucket[] = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]

export function isRatingSpectrumBucket(value: number): value is RatingSpectrumBucket {
  return Number.isInteger(value) && value >= 1 && value <= 10
}

export function parseRatingSpectrumBucketParam(value: string | null): RatingSpectrumBucket | '' {
  if (value == null || value.trim() === '') {
    return ''
  }
  const n = Number(value)
  return isRatingSpectrumBucket(n) ? n : ''
}

/** Maps a card rating to projector spectrum bucket 1–10. */
export function ratingToSpectrumBucket(rating: number): RatingSpectrumBucket {
  if (!Number.isFinite(rating)) {
    return 1
  }
  if (rating >= 10) {
    return 10
  }
  if (rating < 2) {
    return 1
  }
  return Math.floor(rating) as RatingSpectrumBucket
}

/**
 * API uses `rating_min` inclusive and `rating_max` exclusive.
 * Bucket 1: ratings below 2; buckets 2–9: [N, N+1); bucket 10: 10 and above.
 */
export function spectrumBucketToApiRange(bucket: RatingSpectrumBucket): RatingSpectrumApiRange {
  if (bucket === 1) {
    return { ratingMax: 2 }
  }
  if (bucket === 10) {
    return { ratingMin: 10 }
  }
  return { ratingMin: bucket, ratingMax: bucket + 1 }
}

/** Aggregates backend `rating_distribution` into ten bucket counts for the spectrum UI. */
export function buildSpectrumCountsFromDistribution(
  items: RatingDistributionItem[],
): number[] {
  const counts = Array.from({ length: 10 }, () => 0)
  for (const item of items) {
    const bucket = ratingToSpectrumBucket(item.rating)
    counts[bucket - 1] += item.count
  }
  return counts
}

export const RATING_SPECTRUM_BUCKET_VALUES = SPECTRUM_BUCKET_VALUES
