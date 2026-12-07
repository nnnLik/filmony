import { afterEach, describe, expect, it, vi } from 'vitest'

import { openExternalUrl } from '../openExternalUrl'

describe('openExternalUrl', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('opens http(s) URLs', () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    openExternalUrl('https://www.kinopoisk.ru/film/1/')
    expect(open).toHaveBeenCalledWith('https://www.kinopoisk.ru/film/1/', '_blank', 'noopener,noreferrer')
  })

  it('refuses non-http(s) schemes', () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    openExternalUrl('javascript:alert(1)')
    openExternalUrl('data:text/html,<script>alert(1)</script>')
    openExternalUrl('file:///etc/passwd')
    expect(open).not.toHaveBeenCalled()
  })

  it('ignores unparseable input', () => {
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    openExternalUrl('not a url')
    expect(open).not.toHaveBeenCalled()
  })
})