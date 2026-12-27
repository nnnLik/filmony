import { describe, expect, it } from 'vitest'

import { resolveFeedReasonLines, visibleFeedNewsActionChips } from '../feedNewsActions'

describe('feedNewsActions', () => {
  it('uses client fallback when feed_reason_lines is absent', () => {
    expect(resolveFeedReasonLines(undefined)).toEqual(['Источник не скрыт'])
    expect(resolveFeedReasonLines(['Трейлер из kg-portal'])).toEqual(['Трейлер из kg-portal'])
    expect(resolveFeedReasonLines([])).toEqual([])
  })

  it('omits watch later without film_id', () => {
    const chips = visibleFeedNewsActionChips({
      authenticated: true,
      filmId: null,
      hasExternalLink: true,
    })
    expect(chips.map((c) => c.id)).toEqual([
      'not_interested',
      'open_source',
      'hide_source',
    ])
  })

  it('includes watch later when film_id is present', () => {
    const chips = visibleFeedNewsActionChips({
      authenticated: true,
      filmId: 42,
      hasExternalLink: false,
    })
    expect(chips.map((c) => c.id)).toContain('watch_later')
  })

  it('shows only source chip for guests', () => {
    const chips = visibleFeedNewsActionChips({
      authenticated: false,
      hasExternalLink: true,
    })
    expect(chips).toEqual([{ id: 'open_source', label: 'Источник' }])
  })
})
