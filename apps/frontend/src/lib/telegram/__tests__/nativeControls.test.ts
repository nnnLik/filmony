import { describe, expect, it } from 'vitest'

import { getWebApp } from '../nativeControls'

describe('getWebApp', () => {
  it('returns null when Telegram WebApp is not on window (jsdom)', () => {
    expect(getWebApp()).toBeNull()
  })
})
