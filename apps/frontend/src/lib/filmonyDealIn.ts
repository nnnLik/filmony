import type { CSSProperties } from 'react'

/** Global class — see `index.css` `.filmony-deal-in` (opacity + transform entrance). */
export const filmonyDealInClassName = 'filmony-deal-in'

const DEFAULT_STAGGER_MS = 42

/** Staggered deal-in delay for list tiles (CSS var `--filmony-deal-in-delay`). */
export function filmonyDealInDelayStyle(index: number, staggerMs = DEFAULT_STAGGER_MS): CSSProperties {
  const safeIndex = Number.isFinite(index) && index > 0 ? Math.floor(index) : 0
  return {
    '--filmony-deal-in-delay': `${safeIndex * staggerMs}ms`,
  } as CSSProperties
}

/** Convenience: class + stagger style for one indexed child. */
export function filmonyDealInAt(index: number, staggerMs?: number): { className: string; style: CSSProperties } {
  return {
    className: filmonyDealInClassName,
    style: filmonyDealInDelayStyle(index, staggerMs),
  }
}
