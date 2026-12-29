import { describe, expect, it } from 'vitest'

import { generateTasteprintSvg, type TasteprintInput } from './generate'

const baseInput: TasteprintInput = {
  seed: 'user-42',
  palette: ['#112233', '#5eead4', '#0b0f14'],
  genreWeights: { драма: 2, комедия: 1 },
  watchCount: 80,
}

describe('generateTasteprintSvg', () => {
  it('returns the same SVG for the same seed', () => {
    const first = generateTasteprintSvg(baseInput)
    const second = generateTasteprintSvg({ ...baseInput })
    expect(first).toBe(second)
    expect(first).toContain('viewBox="0 0 400 400"')
  })

  it('returns a different SVG for a different seed', () => {
    const first = generateTasteprintSvg(baseInput)
    const second = generateTasteprintSvg({ ...baseInput, seed: 'user-99' })
    expect(first).not.toBe(second)
  })

  it('uses fallback colors and does not throw when palette is empty', () => {
    expect(() =>
      generateTasteprintSvg({
        ...baseInput,
        palette: [],
      }),
    ).not.toThrow()

    const svg = generateTasteprintSvg({
      ...baseInput,
      palette: [],
    })
    expect(svg).toContain('#0b0f14')
    expect(svg).toContain('#5eead4')
  })

  it('treats drama and comedy keys as case-insensitive', () => {
    const lower = generateTasteprintSvg({
      ...baseInput,
      genreWeights: { драма: 4, комедия: 1 },
    })
    const mixed = generateTasteprintSvg({
      ...baseInput,
      genreWeights: { ' Драма ': 4, КОМЕДИЯ: 1 },
    })
    expect(lower).toBe(mixed)
  })
})
