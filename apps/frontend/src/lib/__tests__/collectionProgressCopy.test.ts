import { describe, expect, it } from 'vitest'

import {
  COLLECTION_ETA_FILMS_PER_MONTH,
  collectionEtaMonths,
  collectionRemainingCount,
  formatCollectionEtaLabel,
  formatCollectionRemainingLabel,
} from '../collectionProgressCopy'

describe('collectionProgressCopy', () => {
  it('formats remaining count in Russian', () => {
    expect(
      formatCollectionRemainingLabel({ rated_count: 41, total_count: 50, completed_at: null }),
    ).toBe('Осталось 9 фильмов')
    expect(collectionRemainingCount(null)).toBeNull()
  })

  it('computes ETA months from constant films-per-month rate', () => {
    expect(COLLECTION_ETA_FILMS_PER_MONTH).toBe(7)
    expect(collectionEtaMonths(1)).toBe(1)
    expect(collectionEtaMonths(8)).toBe(2)
    expect(formatCollectionEtaLabel(15)).toBe('≈ 3 месяца')
    expect(formatCollectionEtaLabel(0)).toBeNull()
  })
})
