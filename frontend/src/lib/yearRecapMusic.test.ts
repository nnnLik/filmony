import { afterEach, describe, expect, it, vi } from 'vitest'

import type { YearRecapSlide } from '../api/yearRecapTypes'

import {
  isPersonalFilmSoundtrackUrl,
  personalDeckSoundtrack,
  resolveYearRecapAudioUrl,
  slideSoundtrack,
} from './yearRecapMusic'

const filmSlide: YearRecapSlide = {
  kind: 'cover',
  eyebrow: '',
  big_value: '1',
  headline: '',
  twist: '',
  data: {
    soundtrack: {
      url: '/api/year-recap/music/358.mp3',
      title: 'Taxi Driver',
      kinopoisk_id: 358,
    },
  },
}

describe('personal film soundtracks', () => {
  it('rejects archetype ambience urls', () => {
    expect(isPersonalFilmSoundtrackUrl('/audio/year-recap/horror.mp3')).toBe(false)
    expect(isPersonalFilmSoundtrackUrl('/api/year-recap/music/358.mp3')).toBe(true)
  })

  it('uses deck personal loop only when slide has no OST', () => {
    expect(slideSoundtrack(undefined, null)).toBe(null)
    expect(slideSoundtrack(filmSlide, null)?.url).toContain('/music/358')
    expect(personalDeckSoundtrack([filmSlide])?.title).toBe('Taxi Driver')
  })
})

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