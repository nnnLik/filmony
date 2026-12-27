import { describe, expect, it } from 'vitest'

import {
  ownProfileRatedStatTarget,
  ownProfileWatchlistStatTarget,
  profileStatLinkTo,
  publicProfileRatedStatTarget,
  publicProfileWatchlistStatTarget,
} from '../profileStatLinks'

describe('profileStatLinks', () => {
  it('builds own profile drill targets', () => {
    expect(profileStatLinkTo(ownProfileRatedStatTarget())).toBe(
      '/profile#profile-rated-cards-panel',
    )
    expect(profileStatLinkTo(ownProfileWatchlistStatTarget())).toBe('/profile?movies=watchlist')
  })

  it('builds public profile drill targets', () => {
    expect(profileStatLinkTo(publicProfileRatedStatTarget('abc'))).toBe(
      '/u/abc#profile-rated-cards-panel',
    )
    expect(profileStatLinkTo(publicProfileWatchlistStatTarget('abc'))).toBe('/u/abc?movies=watchlist')
  })
})
