import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from 'react'

import type { MovieCard } from '../../api/profileTypes'
import { movieCardPrimaryPoster, movieCardPrimaryTitle } from '../../lib/movieCardDisplay'
import { readFilmPalette } from '../../lib/filmPalette'
import { formatRating } from '../../lib/ratingDisplay'
import { filmPosterViewTransitionNameIfKnown } from '../../lib/viewTransitionNavigate'
import { PosterImage } from '../ui/PosterImage'

import './FavoritesCoverflow.css'

const MAX_ROTATE_Y_DEG = 42

export type FavoritesCoverflowProps = {
  items: MovieCard[]
}

function subscribeReducedMotion(onStoreChange: () => void): () => void {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return () => undefined
  }
  const mq = window.matchMedia('(prefers-reduced-motion: reduce)')
  mq.addEventListener('change', onStoreChange)
  return () => {
    mq.removeEventListener('change', onStoreChange)
  }
}

function getReducedMotionSnapshot(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return false
  }
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function getReducedMotionServerSnapshot(): boolean {
  return false
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value))
}

function shortWatchNote(note: string | undefined): string | null {
  if (typeof note !== 'string') {
    return null
  }
  const trimmed = note.trim()
  if (trimmed === '') {
    return null
  }
  return trimmed
}

export function FavoritesCoverflow({ items }: FavoritesCoverflowProps) {
  const scrollerRef = useRef<HTMLDivElement | null>(null)
  const rafRef = useRef<number | null>(null)
  const [flippedIds, setFlippedIds] = useState<ReadonlySet<number>>(() => new Set())
  const reducedMotion = useSyncExternalStore(
    subscribeReducedMotion,
    getReducedMotionSnapshot,
    getReducedMotionServerSnapshot,
  )

  const applyCoverflow = useCallback(() => {
    const scroller = scrollerRef.current
    if (scroller == null) {
      return
    }
    const itemEls = scroller.querySelectorAll<HTMLElement>('[data-favorites-coverflow-item]')
    const scrollerRect = scroller.getBoundingClientRect()
    const containerCenter = scrollerRect.left + scrollerRect.width / 2
    const halfWidth = Math.max(scrollerRect.width / 2, 1)

    let closestEl: HTMLElement | null = null
    let closestDist = Number.POSITIVE_INFINITY

    itemEls.forEach((el) => {
      const itemRect = el.getBoundingClientRect()
      const itemCenter = itemRect.left + itemRect.width / 2
      const delta = itemCenter - containerCenter
      const absDelta = Math.abs(delta)
      if (absDelta < closestDist) {
        closestDist = absDelta
        closestEl = el
      }
      if (reducedMotion) {
        el.style.transform = ''
        return
      }
      const t = clamp(delta / halfWidth, -1, 1)
      const rotateY = -t * MAX_ROTATE_Y_DEG
      el.style.transform = `perspective(600px) rotateY(${rotateY}deg)`
    })

    itemEls.forEach((el) => {
      el.classList.toggle('favorites-coverflow__item--center', el === closestEl)
    })
  }, [reducedMotion])

  const scheduleCoverflow = useCallback(() => {
    if (rafRef.current != null) {
      return
    }
    rafRef.current = window.requestAnimationFrame(() => {
      rafRef.current = null
      applyCoverflow()
    })
  }, [applyCoverflow])

  useEffect(() => {
    applyCoverflow()
    const scroller = scrollerRef.current
    if (scroller == null) {
      return
    }
    const onScrollOrResize = () => {
      scheduleCoverflow()
    }
    scroller.addEventListener('scroll', onScrollOrResize, { passive: true })
    window.addEventListener('resize', onScrollOrResize)
    return () => {
      scroller.removeEventListener('scroll', onScrollOrResize)
      window.removeEventListener('resize', onScrollOrResize)
      if (rafRef.current != null) {
        window.cancelAnimationFrame(rafRef.current)
        rafRef.current = null
      }
    }
  }, [applyCoverflow, items, scheduleCoverflow])

  const toggleFlip = (cardId: number) => {
    setFlippedIds((prev) => {
      const next = new Set(prev)
      if (next.has(cardId)) {
        next.delete(cardId)
      } else {
        next.add(cardId)
      }
      return next
    })
  }

  if (items.length === 0) {
    return null
  }

  return (
    <div className="favorites-coverflow mb-5">
      <p className="mb-2 px-1 text-sm font-semibold text-(--tgui--text_color)">Любимое</p>
      <div ref={scrollerRef} className="favorites-coverflow__scroller">
        {items.map((card) => {
          const title = movieCardPrimaryTitle(card)
          const poster = movieCardPrimaryPoster(card)
          const flipped = flippedIds.has(card.id)
          const note = shortWatchNote(card.watch_note)
          const posterTransitionName = filmPosterViewTransitionNameIfKnown(card.film_id)
          const filmPalette = readFilmPalette(card)
          const posterPalette =
            filmPalette != null
              ? { dominant: filmPalette.dominant, muted: filmPalette.muted, primary: filmPalette.dominant }
              : null
          return (
            <div
              key={card.id}
              className="favorites-coverflow__item"
              data-favorites-coverflow-item=""
            >
              <button
                type="button"
                className={`favorites-coverflow__card${flipped ? ' favorites-coverflow__card--flipped' : ''}`}
                aria-label={`Перевернуть, ${title}`}
                aria-pressed={flipped}
                onClick={() => {
                  toggleFlip(card.id)
                }}
              >
                <span className="favorites-coverflow__face favorites-coverflow__face--front">
                  {poster != null ? (
                    <PosterImage
                      src={poster}
                      alt=""
                      palette={posterPalette}
                      className="favorites-coverflow__poster"
                      style={
                        posterTransitionName != null
                          ? { viewTransitionName: posterTransitionName }
                          : undefined
                      }
                    />
                  ) : (
                    <span className="favorites-coverflow__placeholder">Нет постера</span>
                  )}
                </span>
                <span className="favorites-coverflow__face favorites-coverflow__face--back">
                  <span className="favorites-coverflow__rating">{formatRating(card.rating)}</span>
                  {note != null ? <span className="favorites-coverflow__note">{note}</span> : null}
                </span>
              </button>
            </div>
          )
        })}
      </div>
    </div>
  )
}
