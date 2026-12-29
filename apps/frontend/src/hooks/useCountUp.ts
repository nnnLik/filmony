import { useEffect, useState } from 'react'

export const COUNT_UP_DURATION_MS = 600

export type UseCountUpOptions = {
  durationMs?: number
  /** When false, the hook stays at 0 until enabled. Default true. */
  enabled?: boolean
}

type EaseFn = (t: number) => number

function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return false
  }
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function cubicEaseOut(t: number): number {
  return 1 - (1 - t) ** 3
}

function parseCubicBezier(value: string): [number, number, number, number] | null {
  const match = value
    .trim()
    .match(
      /^cubic-bezier\(\s*([+-]?(?:\d+\.?\d*|\.\d+))\s*,\s*([+-]?(?:\d+\.?\d*|\.\d+))\s*,\s*([+-]?(?:\d+\.?\d*|\.\d+))\s*,\s*([+-]?(?:\d+\.?\d*|\.\d+))\s*\)$/,
    )
  if (match == null) {
    return null
  }
  const x1 = Number(match[1])
  const y1 = Number(match[2])
  const x2 = Number(match[3])
  const y2 = Number(match[4])
  if (![x1, y1, x2, y2].every((n) => Number.isFinite(n))) {
    return null
  }
  return [x1, y1, x2, y2]
}

function sampleCubic(t: number, p1: number, p2: number): number {
  const u = 1 - t
  return 3 * u * u * t * p1 + 3 * u * t * t * p2 + t * t * t
}

function cubicBezierEase(x1: number, y1: number, x2: number, y2: number): EaseFn {
  return (x: number) => {
    if (x <= 0) {
      return 0
    }
    if (x >= 1) {
      return 1
    }
    let t = x
    for (let i = 0; i < 8; i += 1) {
      const currentX = sampleCubic(t, x1, x2) - x
      const dx =
        3 * (1 - t) * (1 - t) * x1 + 6 * (1 - t) * t * (x2 - x1) + 3 * t * t * (1 - x2)
      if (Math.abs(dx) < 1e-6) {
        break
      }
      t = Math.min(1, Math.max(0, t - currentX / dx))
    }
    return sampleCubic(t, y1, y2)
  }
}

function readFilmonyEase(): EaseFn {
  if (typeof window === 'undefined' || typeof getComputedStyle !== 'function') {
    return cubicEaseOut
  }
  const raw = getComputedStyle(document.documentElement).getPropertyValue('--filmony-ease')
  const points = parseCubicBezier(raw)
  if (points == null) {
    return cubicEaseOut
  }
  return cubicBezierEase(points[0], points[1], points[2], points[3])
}

/**
 * Counts from 0 to `target` over 600ms with requestAnimationFrame.
 * Uses `--filmony-ease` when it is a cubic-bezier, otherwise cubic ease-out.
 * Reduced motion returns `target` immediately.
 */
export function useCountUp(target: number, options?: UseCountUpOptions): number {
  const durationMs = options?.durationMs ?? COUNT_UP_DURATION_MS
  const enabled = options?.enabled ?? true
  const reducedMotion = prefersReducedMotion()
  const [value, setValue] = useState(0)

  useEffect(() => {
    if (reducedMotion || !enabled) {
      return
    }
    if (!Number.isFinite(target) || durationMs <= 0) {
      const frame = requestAnimationFrame(() => {
        setValue(Number.isFinite(target) ? target : 0)
      })
      return () => {
        cancelAnimationFrame(frame)
      }
    }

    const ease = readFilmonyEase()
    let frame = 0
    let start: number | null = null

    const tick = (now: number) => {
      if (start == null) {
        start = now
      }
      const progress = Math.min(1, (now - start) / durationMs)
      const next = target * ease(progress)
      setValue(progress >= 1 ? target : next)
      if (progress < 1) {
        frame = requestAnimationFrame(tick)
      }
    }

    frame = requestAnimationFrame(tick)
    return () => {
      cancelAnimationFrame(frame)
    }
  }, [durationMs, enabled, reducedMotion, target])

  if (reducedMotion) {
    return Number.isFinite(target) ? target : 0
  }
  if (!enabled) {
    return 0
  }
  return value
}
