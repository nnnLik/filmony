import { describe, expect, it } from 'vitest'

import {
  COLLECTION_MILESTONE_THRESHOLDS,
  getNewlyCrossedMilestones,
  ticketSeatCode,
} from '../collectionMilestones'

describe('getNewlyCrossedMilestones', () => {
  it('returns thresholds newly crossed and records them in the set', () => {
    const crossed = new Set<number>()
    expect(getNewlyCrossedMilestones(10, 30, crossed)).toEqual([25])
    expect(crossed.has(25)).toBe(true)
    expect(getNewlyCrossedMilestones(30, 55, crossed)).toEqual([50])
    expect(getNewlyCrossedMilestones(55, 55, crossed)).toEqual([])
    expect(getNewlyCrossedMilestones(55, 100, crossed)).toEqual([75, 100])
  })

  it('does not repeat thresholds already in crossed set', () => {
    const crossed = new Set<number>([25])
    expect(getNewlyCrossedMilestones(0, 100, crossed)).toEqual([50, 75, 100])
    expect(COLLECTION_MILESTONE_THRESHOLDS.every((t) => crossed.has(t))).toBe(true)
  })
})

describe('ticketSeatCode', () => {
  it('maps position to row and seat within row of 12', () => {
    expect(ticketSeatCode(1)).toBe('Ряд 1, место 1')
    expect(ticketSeatCode(12)).toBe('Ряд 1, место 12')
    expect(ticketSeatCode(13)).toBe('Ряд 2, место 1')
    expect(ticketSeatCode(25)).toBe('Ряд 3, место 1')
  })
})
