import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { useCollapsedHeader } from '../useCollapsedHeader'

function setWindowScrollY(y: number) {
  Object.defineProperty(window, 'scrollY', { configurable: true, value: y, writable: true })
  Object.defineProperty(document.documentElement, 'scrollTop', {
    configurable: true,
    value: y,
    writable: true,
  })
}

describe('useCollapsedHeader', () => {
  afterEach(() => {
    setWindowScrollY(0)
  })

  it('returns false when scrollY is 0', () => {
    setWindowScrollY(0)
    const { result } = renderHook(() => useCollapsedHeader())
    expect(result.current).toBe(false)
  })

  it('returns false when scrollY is 160 (threshold is > 160)', () => {
    setWindowScrollY(160)
    const { result } = renderHook(() => useCollapsedHeader())
    expect(result.current).toBe(false)
  })

  it('returns true when scrollY is 161 (threshold is > 160)', () => {
    setWindowScrollY(161)
    const { result } = renderHook(() => useCollapsedHeader())
    expect(result.current).toBe(true)
  })

  it('becomes true after scrolling past 160px', () => {
    setWindowScrollY(0)
    const { result } = renderHook(() => useCollapsedHeader())
    expect(result.current).toBe(false)

    act(() => {
      setWindowScrollY(161)
      window.dispatchEvent(new Event('scroll'))
    })

    expect(result.current).toBe(true)
  })

  it('becomes false after scrolling back to 160px or less', () => {
    setWindowScrollY(161)
    const { result } = renderHook(() => useCollapsedHeader())
    expect(result.current).toBe(true)

    act(() => {
      setWindowScrollY(160)
      window.dispatchEvent(new Event('scroll'))
    })

    expect(result.current).toBe(false)
  })

  it('reads documentElement.scrollTop when scrollY is 0', () => {
    Object.defineProperty(window, 'scrollY', { configurable: true, value: 0, writable: true })
    Object.defineProperty(document.documentElement, 'scrollTop', {
      configurable: true,
      value: 161,
      writable: true,
    })
    const { result } = renderHook(() => useCollapsedHeader())
    expect(result.current).toBe(true)
  })
})
