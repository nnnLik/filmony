import { afterEach, describe, expect, it, vi } from 'vitest'

import { resolveYearRecapAudioUrl } from './yearRecapMusic'

describe('resolveYearRecapAudioUrl', () => {
  afterEach(() => {
    vi.unstubAllEnvs()
  })

  it('keeps archetype theme paths on the frontend origin', () => {
    vi.stubEnv('VITE_API_ORIGIN', 'https://api.example.test')
    expect(resolveYearRecapAudioUrl('/audio/year-recap/horror.mp3')).toBe(
      '/audio/year-recap/horror.mp3',
    )
  })

  it('prefixes film loop proxy paths with the API origin', () => {
    vi.stubEnv('VITE_API_ORIGIN', 'https://api.example.test')
    expect(resolveYearRecapAudioUrl('/api/year-recap/music/999001.mp3')).toBe(
      'https://api.example.test/api/year-recap/music/999001.mp3',
    )
  })
})