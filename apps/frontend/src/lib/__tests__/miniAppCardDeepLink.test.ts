import { describe, expect, it } from 'vitest'

import { resolveStartParamToPath } from '../miniAppCardDeepLink'

describe('resolveStartParamToPath', () => {
  it('opens the feed for empty or unknown start_param', () => {
    expect(resolveStartParamToPath('')).toEqual({ path: '/' })
    expect(resolveStartParamToPath('   ')).toEqual({ path: '/' })
    expect(resolveStartParamToPath('unknown')).toEqual({ path: '/' })
  })

  it('resolves card deeplinks', () => {
    expect(resolveStartParamToPath('c42')).toEqual({
      path: '/cards/42',
      state: { cardEntry: 'telegram_start_param' },
    })
    expect(resolveStartParamToPath('C7')).toEqual({
      path: '/cards/7',
      state: { cardEntry: 'telegram_start_param' },
    })
    expect(resolveStartParamToPath('c0')).toEqual({ path: '/' })
  })

  it('resolves feed post deeplinks', () => {
    expect(resolveStartParamToPath('p99')).toEqual({
      path: '/feed-posts/99',
      state: { fromFeed: true },
    })
    expect(resolveStartParamToPath('p0')).toEqual({ path: '/' })
  })

  it('resolves film deeplinks', () => {
    expect(resolveStartParamToPath('f301')).toEqual({ path: '/films/301' })
    expect(resolveStartParamToPath('film_301')).toEqual({ path: '/films/301' })
    expect(resolveStartParamToPath('fabc')).toEqual({ path: '/' })
    expect(resolveStartParamToPath('film_0')).toEqual({ path: '/' })
  })

  it('resolves watchlist deeplinks', () => {
    const cardId = 'invite-card'
    const encoded = btoa(String.fromCharCode(...new TextEncoder().encode(cardId)))
      .replace(/\+/g, '-')
      .replace(/\//g, '_')
      .replace(/=+$/, '')

    expect(resolveStartParamToPath(`w${encoded}`)).toEqual({
      path: '/profile?movies=watchlist',
      state: { watchlistInviteCardId: cardId },
    })
  })

  it('does not resolve legacy taste quiz start params', () => {
    expect(resolveStartParamToPath('tqabc-token_1')).toEqual({ path: '/' })
  })

  it('resolves recap deeplinks', () => {
    expect(resolveStartParamToPath('mr2024-3')).toEqual({
      path: '/me/recap/2024/3',
    })
    expect(resolveStartParamToPath('r202312')).toEqual({
      path: '/me/recap/2023/12',
    })
    expect(resolveStartParamToPath('mr2024-13')).toEqual({ path: '/' })
  })

  it('resolves legacy weekly digest deeplinks to latest monthly recap', () => {
    expect(resolveStartParamToPath('wd2026-W19')).toEqual({
      path: '/me/recap/latest',
    })
    expect(resolveStartParamToPath('wd2026-w19')).toEqual({
      path: '/me/recap/latest',
    })
    expect(resolveStartParamToPath('wd2026-W99')).toEqual({ path: '/' })
  })
})
