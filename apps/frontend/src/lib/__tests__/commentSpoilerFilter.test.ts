import { describe, expect, it } from 'vitest'

import { PIPE_SPOILER_MARK } from '../spoilerTokens'
import {
  commentTextHasSpoilerTokens,
  filterCommentsWithoutSpoilerTokens,
} from '../commentSpoilerFilter'

describe('commentSpoilerFilter', () => {
  it('detects pipe spoiler markers', () => {
    const withSpoiler = `text ${PIPE_SPOILER_MARK}end${PIPE_SPOILER_MARK}`
    const without = 'plain comment'

    expect(commentTextHasSpoilerTokens(withSpoiler)).toBe(true)
    expect(commentTextHasSpoilerTokens(without)).toBe(false)
  })

  it('filters comments that contain spoiler tokens', () => {
    const comments = [
      { id: 1, text: 'ok' },
      { id: 2, text: `bad ${PIPE_SPOILER_MARK}x${PIPE_SPOILER_MARK}` },
    ]
    expect(filterCommentsWithoutSpoilerTokens(comments)).toEqual([{ id: 1, text: 'ok' }])
  })
})
