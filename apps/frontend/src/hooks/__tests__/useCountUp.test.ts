import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { COUNT_UP_DURATION_MS, useCountUp } from '../useCountUp'

type RafCallback = (time: number) => void

function stubMatchMedia(reduced: boolean) {
  Object.defineProperty(window, 'matchMedia', {
    configurable: true,
    writable: true,
    value: (query: string) => ({
      matches: reduced && query.includes('prefers-reduced-motion'),
      media: query,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      addListener: () => undefined,
      removeListener: () => undefined,
      dispatchEvent: () => false,
      onchange: null,
    }),
  })
}

describe('useCountUp', () => {
  let now = 0
  let nextId = 1
  const frames = new Map<number, RafCallback>()

  beforeEach(() => {
    now = 0
    nextId = 1
    frames.clear()
    stubMatchMedia(false)
    vi.stubGlobal('requestAnimationFrame', (cb: RafCallback) => {
      const id = nextId
      nextId += 1
      frames.set(id, cb)
      return id
    })
    vi.stubGlobal('cancelAnimationFrame', (id: number) => {
      frames.delete(id)
    })
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  function flushFrame(advanceMs: number) {
    now += advanceMs
    const pending = [...frames.entries()]
    frames.clear()
    act(() => {
      for (const [, cb] of pending) {
        cb(now)
      }
    })
  }

  it('returns the target immediately when reduced motion is on', () => {
    stubMatchMedia(true)
    const { result } = renderHook(() => useCountUp(42))
    expect(result.current).toBe(42)
    expect(frames.size).toBe(0)
  })

  it('stays at 0 while disabled', () => {
    const { result } = renderHook(() => useCountUp(10, { enabled: false }))
    expect(result.current).toBe(0)
    expect(frames.size).toBe(0)
  })

  it('counts up to the target over 600ms', () => {
    const { result } = renderHook(() => useCountUp(100))
    expect(result.current).toBe(0)

    flushFrame(0)
    expect(result.current).toBe(0)

    flushFrame(COUNT_UP_DURATION_MS / 2)
    expect(result.current).toBeGreaterThan(0)
    expect(result.current).toBeLessThan(100)

    flushFrame(COUNT_UP_DURATION_MS / 2)
    expect(result.current).toBe(100)
  })
})
