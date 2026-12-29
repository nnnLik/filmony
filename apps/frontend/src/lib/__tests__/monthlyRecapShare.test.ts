import { describe, expect, it } from 'vitest'

import { monthlyRecapSharePosterUrl } from '../monthlyRecapShare'

describe('monthlyRecapSharePosterUrl', () => {
  it('proxies https kinopoisk poster URLs', () => {
    const raw = 'https://kinopoiskapiunofficial.tech/images/posters/kp/6034.jpg'
    expect(monthlyRecapSharePosterUrl(raw)).toBe(
      `/api/media/poster?src=${encodeURIComponent(raw)}`,
    )
  })

  it('leaves non-https URLs unchanged', () => {
    expect(monthlyRecapSharePosterUrl('/local/poster.jpg')).toBe('/local/poster.jpg')
  })
})
