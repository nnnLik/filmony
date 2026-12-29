import type { CSSProperties } from 'react'

/** Calendar-month accent palette (v4 spec). */
export const MONTHLY_RECAP_ACCENT_BY_MONTH: Record<number, string> = {
  1: '#9ec4e6',
  2: '#d7b7e8',
  3: '#b7d7a8',
  4: '#f0c9a0',
  5: '#f2d36b',
  6: '#7ec8c0',
  7: '#f0a36b',
  8: '#e08a6a',
  9: '#c4a46a',
  10: '#c46b4a',
  11: '#d08a4c',
  12: '#8ea4c8',
}

export function monthlyRecapAccentForMonth(month: number): string {
  const clamped = Math.min(12, Math.max(1, Math.floor(month)))
  return MONTHLY_RECAP_ACCENT_BY_MONTH[clamped] ?? MONTHLY_RECAP_ACCENT_BY_MONTH[1]
}

export type MonthlyRecapThemeVars = CSSProperties & Record<'--mr-accent' | '--mr-accent-muted', string>

export function monthlyRecapThemeVars(month: number): MonthlyRecapThemeVars {
  const accent = monthlyRecapAccentForMonth(month)
  return {
    '--mr-accent': accent,
    '--mr-accent-muted': `color-mix(in srgb, ${accent} 22%, transparent)`,
  }
}
