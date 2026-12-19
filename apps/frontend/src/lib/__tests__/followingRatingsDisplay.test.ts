import { describe, expect, it } from 'vitest'

import {
  buildFollowingRatingDisplayRows,
  followingRowDisplayName,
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