import { describe, expect, it } from 'vitest'

import { sanitizeReturnTo } from '../sanitizeReturnTo'

describe('sanitizeReturnTo', () => {
  it('keeps a same-origin relative path', () => {
    expect(sanitizeReturnTo('/feed?x=1#top')).toBe('/feed?x=1#top')
  })

  it('rejects absolute and protocol-relative URLs', () => {
    expect(sanitizeReturnTo('https://evil.example')).toBe('/')
    expect(sanitizeReturnTo('//evil.example')).toBe('/')
  })

  it('rejects backslash tricks that resolve cross-origin', () => {
    expect(sanitizeReturnTo('/\\evil.example')).toBe('/')
  })

  it('keeps percent-encoded backslash as a same-origin path', () => {
    // Browsers do not decode %5C into a path separator for navigation.
    expect(sanitizeReturnTo('/%5Cevil.example')).toBe('/%5Cevil.example')
  })

  it('rejects control characters', () => {
    expect(sanitizeReturnTo('/foo\u0000bar')).toBe('/')
  })

  it('falls back to root for empty input', () => {
    expect(sanitizeReturnTo(null)).toBe('/')
    expect(sanitizeReturnTo('')).toBe('/')
  })
})