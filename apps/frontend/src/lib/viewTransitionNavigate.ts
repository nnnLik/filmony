import { flushSync } from 'react-dom'
import type { NavigateFunction, To } from 'react-router'

type DocumentWithViewTransition = Document & {
  startViewTransition?: (updateCallback: () => void) => unknown
}

export function filmPosterViewTransitionName(filmId: number): string {
  return `film-poster-${filmId}`
}

export function filmPosterViewTransitionNameIfKnown(
  filmId: number | null | undefined,
): string | undefined {
  if (filmId == null || !Number.isInteger(filmId) || filmId < 1) {
    return undefined
  }
  return filmPosterViewTransitionName(filmId)
}

function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return false
  }
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

export function navigateWithViewTransition(navigate: NavigateFunction, to: To): void {
  const runNavigate = () => {
    void navigate(to)
  }

  if (typeof document === 'undefined') {
    runNavigate()
    return
  }

  const doc = document as DocumentWithViewTransition
  if (typeof doc.startViewTransition !== 'function' || prefersReducedMotion()) {
    runNavigate()
    return
  }

  doc.startViewTransition(() => {
    flushSync(() => {
      void navigate(to)
    })
  })
}
