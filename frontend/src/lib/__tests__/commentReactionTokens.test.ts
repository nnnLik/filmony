import { describe, expect, it } from 'vitest'

import {
  reactionTokenForInsert,
  reactionTokenFromShortcode,
  splitCommentTextIntoSegments,
} from '../commentReactionTokens'

describe('reactionTokenForInsert', () => {
  it('inserts shortcode form when name is present', () => {
    expect(reactionTokenForInsert(12, 'gasp')).toBe(':gasp:')
  })

  it('requires shortcode', () => {
    expect(() => reactionTokenForInsert(12, undefined)).toThrow(/shortcode/)
  })
})

describe('splitCommentTextIntoSegments', () => {
  const shortcodeToId = new Map<string, number>([['gasp', 12]])

  it('parses known :shortcode: as reaction', () => {
    expect(splitCommentTextIntoSegments('вау :gasp: класс', shortcodeToId)).toEqual([
      { type: 'text', value: 'вау ' },
      { type: 'reaction', reactionTypeId: 12 },
      { type: 'text', value: ' класс' },
    ])
  })

  it('leaves unknown :foo: as plain text segments', () => {
    expect(splitCommentTextIntoSegments(':foo: bar', shortcodeToId)).toEqual([
      { type: 'text', value: ':foo: bar' },
    ])
  })

  it('does not parse legacy ⟦r⟧ markers', () => {
    expect(splitCommentTextIntoSegments('вау ⟦r12⟧ класс', shortcodeToId)).toEqual([
      { type: 'text', value: 'вау ⟦r12⟧ класс' },
    ])
  })

  it('exposes shortcode token helper', () => {
    expect(reactionTokenFromShortcode('gasp')).toBe(':gasp:')
  })
})