import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
  type PointerEvent as ReactPointerEvent,
} from 'react'

import type { MovieCard } from '../../../api/profileTypes'
import { copy } from '../../../lib/copy/ru'
import { readFilmPalette } from '../../../lib/filmPalette'
import { movieCardPrimaryPoster, movieCardPrimaryTitle } from '../../../lib/movieCardDisplay'
import { filmPosterViewTransitionNameIfKnown } from '../../../lib/viewTransitionNavigate'
import { PosterImage } from '../../ui/PosterImage'
import { ProfileCardCloseup } from './ProfileCardCloseup'

import './ProfileFavoritesDeck.css'

const SWIPE_PX = 50
const MAX_TILT_DEG = 14
const STAGE_OFFSETS = [0, 1, 2, -1] as const

export type ProfileFavoritesDeckProps = {
  items: readonly MovieCard[]
  loading?: boolean
  className?: string
  onActiveIndexChange?: (index: number) => void
  closeupCard?: MovieCard | null
  onCloseupChange?: (card: MovieCard | null) => void
}

function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return false
  }
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function wrapIndex(index: number, length: number): number {
  if (length <= 0) return 0
  return ((index % length) + length) % length
}

function visibleDeckSlots(
  items: readonly MovieCard[],
  activeIndex: number,
): { card: MovieCard; offset: number; index: number }[] {
  const length = items.length
  if (length === 0) return []
  const seen = new Set<number>()
  const slots: { card: MovieCard; offset: number; index: number }[] = []
  for (const offset of STAGE_OFFSETS) {
    if (offset === 2 && length < 3) continue
    if (offset === -1 && length < 2) continue
    if (offset === 1 && length < 2) continue
    const index = wrapIndex(activeIndex + offset, length)
    if (seen.has(index)) continue
    const card = items[index]
    if (card == null) continue
    seen.add(index)
    slots.push({ card, offset, index })
    if (slots.length >= 4) break
  }
  return slots
}

function cardTransform(offset: number, dragOffset: number, tiltX: number, tiltY: number): string {
  if (offset === 0) {
    return `translateX(${dragOffset * 0.28}px) rotateX(${tiltY}deg) rotateY(${tiltX}deg) scale(1)`
  }
  if (offset === 1) {
    return 'translateX(82px) rotateZ(8deg) scale(0.82)'
  }
  if (offset === -1) {
    return 'translateX(-82px) rotateZ(-8deg) scale(0.82)'
  }
  return 'translateX(118px) rotateZ(12deg) scale(0.7)'
}

export function ProfileFavoritesDeck({
  items,
  loading = false,
  className = '',
  onActiveIndexChange,
  closeupCard: closeupCardProp,
  onCloseupChange,
}: ProfileFavoritesDeckProps) {
  const favorites = useMemo(() => [...items], [items])
  const [activeIndex, setActiveIndex] = useState(0)
  const [dragOffset, setDragOffset] = useState(0)
  const [internalCloseup, setInternalCloseup] = useState<MovieCard | null>(null)
  const [tilt, setTilt] = useState({ x: 0, y: 0 })
  const dragRef = useRef<{
    pointerId: number
    startX: number
    swiped: boolean
    hitOffset: number | null
  } | null>(null)

  const closeupControlled = onCloseupChange != null
  const overlayCard = closeupControlled ? (closeupCardProp ?? null) : internalCloseup
  const setOverlayCard = (card: MovieCard | null) => {
    if (closeupControlled) {
      onCloseupChange?.(card)
      return
    }
    setInternalCloseup(card)
  }

  const clampedIndex = favorites.length === 0 ? 0 : Math.min(activeIndex, favorites.length - 1)
  const slots = useMemo(
    () => visibleDeckSlots(favorites, clampedIndex),
    [clampedIndex, favorites],
  )

  useEffect(() => {
    onActiveIndexChange?.(clampedIndex)
  }, [clampedIndex, onActiveIndexChange])

  const goTo = useCallback(
    (next: number) => {
      if (favorites.length <= 1) return
      setActiveIndex(wrapIndex(next, favorites.length))
    },
    [favorites.length],
  )

  const onPointerDown = (event: ReactPointerEvent<HTMLDivElement>) => {
    const target = event.target
    let hitOffset: number | null = null
    if (target instanceof Element) {
      const cardEl = target.closest('[data-deck-offset]')
      if (cardEl instanceof HTMLElement) {
        const parsed = Number(cardEl.dataset.deckOffset)
        hitOffset = Number.isFinite(parsed) ? parsed : null
      }
    }
    dragRef.current = {
      pointerId: event.pointerId,
      startX: event.clientX,
      swiped: false,
      hitOffset,
    }
    event.currentTarget.setPointerCapture(event.pointerId)
  }

  const onPointerMove = (event: ReactPointerEvent<HTMLDivElement>) => {
    const drag = dragRef.current
    if (drag == null || drag.pointerId !== event.pointerId) return
    const delta = event.clientX - drag.startX
    if (!drag.swiped && Math.abs(delta) >= SWIPE_PX) {
      drag.swiped = true
    }
    setDragOffset(delta)

    if (prefersReducedMotion()) return
    const rect = event.currentTarget.getBoundingClientRect()
    if (rect.width <= 0 || rect.height <= 0) return
    const nx = (event.clientX - rect.left) / rect.width - 0.5
    const ny = (event.clientY - rect.top) / rect.height - 0.5
    setTilt({
      x: Math.max(-MAX_TILT_DEG, Math.min(MAX_TILT_DEG, nx * 2 * MAX_TILT_DEG)),
      y: Math.max(-MAX_TILT_DEG, Math.min(MAX_TILT_DEG, -ny * 2 * MAX_TILT_DEG)),
    })
  }

  const finishDrag = (event: ReactPointerEvent<HTMLDivElement>) => {
    const drag = dragRef.current
    if (drag == null || drag.pointerId !== event.pointerId) {
      return
    }
    dragRef.current = null
    if (event.currentTarget.hasPointerCapture(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId)
    }
    const delta = event.clientX - drag.startX
    const wasSwipe = drag.swiped || Math.abs(delta) >= SWIPE_PX
    setDragOffset(0)
    setTilt({ x: 0, y: 0 })
    if (wasSwipe) {
      if (delta < -SWIPE_PX) {
        goTo(clampedIndex + 1)
      } else if (delta > SWIPE_PX) {
        goTo(clampedIndex - 1)
      }
      return
    }
    if (drag.hitOffset != null && drag.hitOffset !== 0) {
      goTo(clampedIndex + drag.hitOffset)
      return
    }
    const center = favorites[clampedIndex]
    if (center != null) {
      setOverlayCard(center)
    }
  }

  if (loading) {
    return (
      <div className={`profile-favorites-deck ${className}`.trim()}>
        <p className="profile-favorites-deck__hint">{copy.profile.projector.favoritesLoading}</p>
      </div>
    )
  }

  if (favorites.length === 0) {
    return (
      <div className={`profile-favorites-deck ${className}`.trim()}>
        <p className="profile-favorites-deck__empty">{copy.profile.projector.favoritesEmpty}</p>
      </div>
    )
  }

  const centerCard = favorites[clampedIndex]
  const centerPalette = centerCard != null ? readFilmPalette(centerCard) : null
  const stageStyle: CSSProperties = {
    '--deck-glow': centerPalette?.dominant ?? '#5eead4',
    '--deck-beam': centerPalette?.accent ?? '#ffc56b',
  } as CSSProperties

  return (
    <div className={`profile-favorites-deck ${className}`.trim()}>
      <div
        className="profile-favorites-deck__stage"
        style={stageStyle}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={finishDrag}
        onPointerCancel={finishDrag}
      >
        <div className="profile-favorites-deck__beam" aria-hidden />
        <div className="profile-favorites-deck__stack">
          {slots.map(({ card, offset }) => {
            const isCenter = offset === 0
            const title = movieCardPrimaryTitle(card)
            const poster = movieCardPrimaryPoster(card)
            const filmPalette = readFilmPalette(card)
            const posterPalette =
              filmPalette != null
                ? { dominant: filmPalette.dominant, muted: filmPalette.muted, primary: filmPalette.dominant }
                : null
            const posterTransitionName = filmPosterViewTransitionNameIfKnown(card.film_id)
            const zIndex = offset === 0 ? 4 : offset === 1 || offset === -1 ? 3 : 1
            return (
              <div
                key={card.id}
                data-deck-offset={offset}
                data-testid="profile-favorites-deck-card"
                className={`profile-favorites-deck__card${isCenter ? ' profile-favorites-deck__card--center' : ''}${offset === 2 ? ' profile-favorites-deck__card--far' : ''}`}
                style={{
                  transform: cardTransform(
                    offset,
                    isCenter ? dragOffset : 0,
                    isCenter ? tilt.x : 0,
                    isCenter ? tilt.y : 0,
                  ),
                  zIndex,
                }}
              >
                {poster != null ? (
                  <PosterImage
                    src={poster}
                    alt=""
                    palette={posterPalette}
                    className="profile-favorites-deck__poster"
                    style={
                      posterTransitionName != null
                        ? { viewTransitionName: posterTransitionName }
                        : undefined
                    }
                  />
                ) : (
                  <span
                    className="profile-favorites-deck__placeholder"
                    style={{
                      background:
                        filmPalette != null
                          ? `linear-gradient(160deg, ${filmPalette.dominant}, ${filmPalette.muted})`
                          : 'linear-gradient(160deg, #3d6f99, #1b3348)',
                    }}
                  >
                    {title}
                  </span>
                )}
                {isCenter ? <span className="profile-favorites-deck__title">{title}</span> : null}
              </div>
            )
          })}
        </div>
      </div>
      <p className="profile-favorites-deck__hint">{copy.profile.projector.favoritesHint}</p>
      {overlayCard != null && !closeupControlled ? (
        <ProfileCardCloseup card={overlayCard} onClose={() => setOverlayCard(null)} />
      ) : null}
    </div>
  )
}
