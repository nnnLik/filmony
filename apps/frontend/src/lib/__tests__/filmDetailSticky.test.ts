import { describe, expect, it } from 'vitest'

import { shouldShowStickyBar } from '../filmDetailSticky'

describe('shouldShowStickyBar', () => {
  it('is hidden until scroll passes poster height', () => {
    expect(shouldShowStickyBar(0, 240)).toBe(false)
    expect(shouldShowStickyBar(240, 240)).toBe(false)
    expect(shouldShowStickyBar(241, 240)).toBe(true)
  })

  it('shows after any scroll when poster height is zero', () => {
    expect(shouldShowStickyBar(0, 0)).toBe(false)
    expect(shouldShowStickyBar(1, 0)).toBe(true)
  })
})
