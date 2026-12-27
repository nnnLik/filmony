import { describe, expect, it } from 'vitest'

import {
  buildFollowingRatingDisplayRows,
  followingRowDisplayName,
  formatRatingDelta,
  friendsAverageRating,
  ratingDelta,
} from '../followingRatingsDisplay'

const viewerRow = {
  user_id: 'viewer-uuid',
  movie_card_id: 1,
  profile_slug: 'u1',
  username: 'viewer',
  first_name: 'A',
  last_name: null,
  photo_url: null,
  display_name: null,
  rating: 8,
  is_planned: false,
}

const friendRow = {
  user_id: 'friend-uuid',
  movie_card_id: 2,
  profile_slug: 'u2',
  username: 'friend',
  first_name: 'B',
  last_name: null,
  photo_url: null,
  display_name: null,
  rating: 9,
  is_planned: false,
}

describe('buildFollowingRatingDisplayRows', () => {
  it('includes viewer by default', () => {
    const rows = buildFollowingRatingDisplayRows(viewerRow, [friendRow])
    expect(rows).toHaveLength(2)
    expect(followingRowDisplayName(rows[0])).toBe('Вы')
  })

  it('omits viewer on own card when includeViewerInList is false', () => {
    const rows = buildFollowingRatingDisplayRows(viewerRow, [friendRow], {
      includeViewerInList: false,
    })
    expect(rows).toHaveLength(1)
    expect(followingRowDisplayName(rows[0])).toBe('B')
  })
})

describe('friendsAverageRating and ratingDelta', () => {
  it('averages friend ratings and computes delta to viewer', () => {
    const rows = buildFollowingRatingDisplayRows(viewerRow, [
      friendRow,
      { ...friendRow, user_id: 'f2', rating: 7, first_name: 'C' },
    ])
    expect(friendsAverageRating(rows)).toBe(8)
    expect(ratingDelta(8, 8)).toBe(0)
    expect(formatRatingDelta(0)).toBe('0')
    expect(formatRatingDelta(1.2)).toBe('+1.2')
    expect(formatRatingDelta(-0.5)).toBe('-0.5')
  })

  it('returns null when no friend ratings', () => {
    expect(friendsAverageRating([])).toBeNull()
    expect(ratingDelta(null, 8)).toBeNull()
  })
})
