import { describe, expect, it } from 'vitest'

import { displayNameFromAuthorFields, resolveCommentAuthor } from '../authorDisplayName'

describe('displayNameFromAuthorFields', () => {
  it('returns fallback when author is missing', () => {
    expect(displayNameFromAuthorFields(undefined)).toBe('Автор')
    expect(displayNameFromAuthorFields(null)).toBe('Автор')
  })
})

describe('resolveCommentAuthor', () => {
  it('fills stub when card_author is absent in feed payload', () => {
    const author = resolveCommentAuthor(undefined, 'user-42')
    expect(author.id).toBe('user-42')
    expect(displayNameFromAuthorFields(author)).toBe('Автор')
  })
})
