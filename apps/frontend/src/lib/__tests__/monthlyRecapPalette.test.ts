import { describe, expect, it } from 'vitest'

import { MONTHLY_RECAP_ACCENT_BY_MONTH, monthlyRecapAccentForMonth } from '../monthlyRecapPalette'

describe('monthlyRecapPalette', () => {
  it('maps each calendar month to the v4 accent', () => {
    expect(MONTHLY_RECAP_ACCENT_BY_MONTH[11]).toBe('#d08a4c')
    expect(monthlyRecapAccentForMonth(7)).toBe('#f0a36b')
  })

  it('clamps invalid months to january accent', () => {
    expect(monthlyRecapAccentForMonth(0)).toBe(MONTHLY_RECAP_ACCENT_BY_MONTH[1])
    expect(monthlyRecapAccentForMonth(99)).toBe(MONTHLY_RECAP_ACCENT_BY_MONTH[12])
  })
})
