import { describe, expect, it } from 'vitest'

import { filmRateCardPath } from '../filmRateCardPath'

describe('filmRateCardPath', () => {
  it('prefers editing an existing rated card', () => {
    expect(filmRateCardPath(42, { myCardId: 17 })).toBe('/cards/17/edit')
  })

  it('rates from planned when my card is the same planned card', () => {
    expect(filmRateCardPath(42, { myCardId: 17, plannedCardId: 17 })).toBe(
      '/cards/new?fromCard=17&intent=rate',
    )
  })

  it('rates from planned when no separate rated card', () => {
    expect(filmRateCardPath(42, { plannedCardId: 9 })).toBe(
      '/cards/new?fromCard=9&intent=rate',
    )
  })

  it('creates new card for film when no cards', () => {
    expect(filmRateCardPath(42, { myCardId: null })).toBe('/cards/new?filmId=42')
    expect(filmRateCardPath(42, { myCardId: 0 })).toBe('/cards/new?filmId=42')
    expect(filmRateCardPath(42, { myCardId: undefined })).toBe('/cards/new?filmId=42')
    expect(filmRateCardPath(42)).toBe('/cards/new?filmId=42')
  })

  it('creates new card when both ids are invalid', () => {
    expect(filmRateCardPath(42, { myCardId: 0, plannedCardId: 0 })).toBe('/cards/new?filmId=42')
  })

  it('appends returnTo to new-card paths', () => {
    const returnTo = '/collections/director-akira-kurosawa'
    expect(filmRateCardPath(42, { returnTo })).toBe(
      `/cards/new?filmId=42&returnTo=${encodeURIComponent(returnTo)}`,
    )
    expect(filmRateCardPath(42, { plannedCardId: 9, returnTo })).toBe(
      `/cards/new?fromCard=9&intent=rate&returnTo=${encodeURIComponent(returnTo)}`,
    )
  })

  it('does not append returnTo to edit path', () => {
    expect(filmRateCardPath(42, { myCardId: 17, returnTo: '/collections/foo' })).toBe('/cards/17/edit')
  })
})
