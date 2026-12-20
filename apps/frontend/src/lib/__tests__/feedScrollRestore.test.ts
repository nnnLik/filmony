import { beforeEach, describe, expect, it } from 'vitest'

import type { GlobalFeedKind } from '../../api/profileTypes'
import {
  FEED_SCROLL_STORAGE_KEY,
  clearFeedScrollSnapshot,
  consumeFeedScrollSnapshot,
  readFeedScrollSnapshot,
  saveFeedScrollSnapshot,
} from '../feedScrollRestore'

describe('feedScrollRestore', () => {
  const kind = 'news' as GlobalFeedKind

  beforeEach(() => {
    sessionStorage.clear()
    localStorage.clear()
  })

  it('round-trips snapshot in sessionStorage', () => {
    saveFeedScrollSnapshot(kind, 420)

    expect(readFeedScrollSnapshot()).toEqual({ kind: 'news', y: 420 })
  })

  it('consume removes snapshot', () => {
    saveFeedScrollSnapshot(kind, 120)

    expect(consumeFeedScrollSnapshot()).toEqual({ kind: 'news', y: 120 })
    expect(readFeedScrollSnapshot()).toBeNull()
  })

  it('clears legacy localStorage key on save', () => {
    localStorage.setItem(
      FEED_SCROLL_STORAGE_KEY,
      JSON.stringify({ kind: 'all', y: 120 }),
    )

    saveFeedScrollSnapshot('all', 80)

    expect(localStorage.getItem(FEED_SCROLL_STORAGE_KEY)).toBeNull()
    expect(sessionStorage.getItem(FEED_SCROLL_STORAGE_KEY)).not.toBeNull()
  })

  it('clearFeedScrollSnapshot removes session entry', () => {
    saveFeedScrollSnapshot('all', 10)
    clearFeedScrollSnapshot()
    expect(sessionStorage.getItem(FEED_SCROLL_STORAGE_KEY)).toBeNull()
  })
})
