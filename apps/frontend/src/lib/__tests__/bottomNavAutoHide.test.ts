import { describe, expect, it } from 'vitest'

import {
  applyBottomNavScrollDelta,
  BOTTOM_NAV_NEAR_TOP_PX,
  BOTTOM_NAV_SCROLL_DELTA_PX,
  initialBottomNavScrollState,
} from '../bottomNavAutoHide'

describe('applyBottomNavScrollDelta', () => {
  it('keeps nav visible near top', () => {
    const state = initialBottomNavScrollState()
    const next = applyBottomNavScrollDelta(state, BOTTOM_NAV_NEAR_TOP_PX)
    expect(next.visible).toBe(true)
  })

  it('hides on scroll down past threshold', () => {
    let state = { lastY: 100, visible: true }
    state = applyBottomNavScrollDelta(state, 100 + BOTTOM_NAV_SCROLL_DELTA_PX + 1)
    expect(state.visible).toBe(false)
  })

  it('shows on scroll up past threshold', () => {
    let state = { lastY: 400, visible: false }
    state = applyBottomNavScrollDelta(state, 400 - BOTTOM_NAV_SCROLL_DELTA_PX - 1)
    expect(state.visible).toBe(true)
  })

  it('ignores tiny deltas', () => {
    const state = { lastY: 200, visible: true }
    const next = applyBottomNavScrollDelta(state, 200 + BOTTOM_NAV_SCROLL_DELTA_PX - 1)
    expect(next).toBe(state)
  })

  it('always visible when returning to top', () => {
    const state = { lastY: 500, visible: false }
    const next = applyBottomNavScrollDelta(state, 0)
    expect(next.visible).toBe(true)
  })
})
