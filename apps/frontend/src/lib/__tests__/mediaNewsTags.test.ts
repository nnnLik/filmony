import { describe, expect, it } from 'vitest'

import { mediaNewsDisplayTags, mediaNewsSourceTag } from '../mediaNewsTags'

describe('mediaNewsSourceTag', () => {
  it('formats kg portal', () => {
    expect(mediaNewsSourceTag('kg_portal')).toBe('kg-portal')
  })
})

describe('mediaNewsDisplayTags', () => {
  it('adds topic from title', () => {
    expect(
      mediaNewsDisplayTags(
        'kg_portal',
        'Детская передача становится кошмаром в трейлере ужастика "Дом шоу"',
      ),
    ).toEqual(['новость', 'kg-portal', 'трейлер'])
  })
})
