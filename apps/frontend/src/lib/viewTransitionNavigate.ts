import { flushSync } from 'react-dom'
import type { NavigateFunction, To } from 'react-router'

type ViewTransitionResult = {
  ready: Promise<void>
  finished: Promise<void>
}

type DocumentWithViewTransition = Document & {
  startViewTransition?: (updateCallback: () => void) => ViewTransitionResult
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

  let updateRan = false
  try {
    const transition = doc.startViewTransition(() => {
      updateRan = true
      flushSync(() => {
        void navigate(to)
      })
    })

    const recoverFromFailedTransition = () => {
      if (!updateRan) {
        runNavigate()
      }
    }

    void transition.ready.catch(recoverFromFailedTransition)
    void transition.finished.catch(() => {
      // Swallow InvalidStateError when snapshot capture fails — navigation already ran or recovered.
    })
  } catch {
    runNavigate()
  }
}
