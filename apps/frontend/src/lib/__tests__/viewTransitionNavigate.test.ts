import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  filmPosterViewTransitionName,
  filmPosterViewTransitionNameIfKnown,
  navigateWithViewTransition,
} from '../viewTransitionNavigate'

describe('filmPosterViewTransitionNameIfKnown', () => {
  it('returns a stable name for positive integer film ids', () => {
    expect(filmPosterViewTransitionNameIfKnown(42)).toBe('film-poster-42')
    expect(filmPosterViewTransitionName(42)).toBe('film-poster-42')
  })

  it('returns undefined for missing or invalid ids', () => {
    expect(filmPosterViewTransitionNameIfKnown(null)).toBeUndefined()
    expect(filmPosterViewTransitionNameIfKnown(0)).toBeUndefined()
    expect(filmPosterViewTransitionNameIfKnown(1.5)).toBeUndefined()
  })
})

type DocumentMaybeVt = Document & {
  startViewTransition?: typeof document.startViewTransition
}

function deleteStartViewTransition(doc: DocumentMaybeVt) {
  Reflect.deleteProperty(doc, 'startViewTransition')
}

describe('navigateWithViewTransition', () => {
  const doc = document as DocumentMaybeVt
  const originalStart = doc.startViewTransition?.bind(document)

  afterEach(() => {
    if (originalStart != null) {
      doc.startViewTransition = originalStart
    } else {
      deleteStartViewTransition(doc)
    }
    vi.restoreAllMocks()
  })

  it('navigates immediately when startViewTransition is missing', () => {
    deleteStartViewTransition(doc)
    const navigate = vi.fn()
    navigateWithViewTransition(navigate, '/cards/1')
    expect(navigate).toHaveBeenCalledWith('/cards/1')
  })

  it('catches rejected transition promises and still navigates', async () => {
    const navigate = vi.fn()
    const rejectReady = Promise.reject(
      new DOMException('Snapshot capture failed', 'InvalidStateError'),
    )
    rejectReady.catch(() => {
      /* absorb for test */
    })

    document.startViewTransition = vi.fn((update: () => void) => {
      update()
      return {
        ready: rejectReady,
        finished: Promise.reject(new DOMException('aborted', 'InvalidStateError')).catch(() => {}),
      } as unknown as ViewTransition
    }) as typeof document.startViewTransition

    navigateWithViewTransition(navigate, '/me/recap/2026/11')
    expect(navigate).toHaveBeenCalledWith('/me/recap/2026/11')

    await new Promise((r) => setTimeout(r, 0))
    expect(navigate).toHaveBeenCalledTimes(1)
  })

  it('falls back to navigate when startViewTransition throws', () => {
    const navigate = vi.fn()
    document.startViewTransition = vi.fn(() => {
      throw new DOMException('invalid state', 'InvalidStateError')
    })

    navigateWithViewTransition(navigate, '/profile')
    expect(navigate).toHaveBeenCalledWith('/profile')
  })
})
