import { describe, expect, it } from 'vitest'

import { cardsNewPathPreserveReturnTo } from '../createCardBinding'

describe('cardsNewPathPreserveReturnTo', () => {
  it('returns bare path when returnTo is absent or unsafe', () => {
    expect(cardsNewPathPreserveReturnTo(null)).toBe('/cards/new')
    expect(cardsNewPathPreserveReturnTo('https://evil.example')).toBe('/cards/new')
  })

  it('preserves feed shortcut', () => {
    expect(cardsNewPathPreserveReturnTo('feed')).toBe('/cards/new?returnTo=feed')
  })

  it('encodes sanitized in-app paths', () => {
    expect(cardsNewPathPreserveReturnTo('/profile?segment=rated')).toBe(
      '/cards/new?returnTo=%2Fprofile%3Fsegment%3Drated',
    )
    expect(cardsNewPathPreserveReturnTo('/u/u123/cards')).toBe(
      '/cards/new?returnTo=%2Fu%2Fu123%2Fcards',
    )
  })
})