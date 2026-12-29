import { IconButton } from '@telegram-apps/telegram-ui'
import { X } from 'lucide-react'
import {
  useCallback,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
  type PointerEvent as ReactPointerEvent,
} from 'react'
import { Link } from 'react-router'

import type { MovieCard } from '../../../api/profileTypes'
import { useFilmonyDeviceTilt } from '../../../hooks/useFilmonyDeviceTilt'
import { useProfilePalette } from '../../../hooks/useProfilePalette'
import { copy } from '../../../lib/copy/ru'
import { readFilmPalette } from '../../../lib/filmPalette'
import { movieCardPrimaryPoster, movieCardPrimaryTitle } from '../../../lib/movieCardDisplay'
import { filmPosterViewTransitionNameIfKnown } from '../../../lib/viewTransitionNavigate'
import { PosterImage } from '../../ui/PosterImage'

import './ProfileFavoritesDeck.css'

const SWIPE_PX = 14

export type ProfileFavoritesDeckProps = {
  items: readonly MovieCard[]
  loading?: boolean
  className?: string
}

export function ProfileFavoritesDeck({
  items,
  loading = false,
  className = '',
}: ProfileFavoritesDeckProps) {
  const favorites = useMemo(() => [...items], [items])
  const palette = useProfilePalette(favorites)
  const { tiltRef, onTiltPointerDown } = useFilmonyDeviceTilt<HTMLDivElement>()
  const [activeIndex, setActiveIndex] = useState(0)
  const [dragOffset, setDragOffset] = useState(0)
  const [overlayCard, setOverlayCard] = useState<MovieCard | null>(null)
  const dragRef = useRef<{ pointerId: number; startX: number; swiped: boolean } | null>(null)

  const clampedIndex = favorites.length === 0 ? 0 : Math.min(activeIndex, favorites.length - 1)

  const goNext = useCallback(() => {
    if (favorites.length <= 1) return
    setActiveIndex((i) => (i + 1) % favorites.length)
  }, [favorites.length])

  const goPrev = useCallback(() => {
    if (favorites.length <= 1) return
    setActiveIndex((i) => (i - 1 + favorites.length) % favorites.length)
  }, [favorites.length])

  const onPointerDown = (event: ReactPointerEvent<HTMLDivElement>) => {
    onTiltPointerDown()
    if (favorites.length <= 1) return
    dragRef.current = { pointerId: event.pointerId, startX: event.clientX, swiped: false }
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
  }

  const finishDrag = (event: ReactPointerEvent<HTMLDivElement>) => {
    if (favorites.length === 1) {
      const only = favorites[0]
      if (only != null) setOverlayCard(only)
      return
    }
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
    if (wasSwipe) {
      if (delta < -SWIPE_PX) {
        goNext()
      } else if (delta > SWIPE_PX) {
        goPrev()
      }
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
        <p className="profile-favorites-deck__hint text-sm text-(--tgui--hint_color)">
          {copy.profile.projector.favoritesLoading}
        </p>
      </div>
    )
  }

  if (favorites.length === 0) {
    return (
      <div className={`profile-favorites-deck ${className}`.trim()}>
        <p className="profile-favorites-deck__empty text-sm text-(--tgui--hint_color)">
          {copy.profile.projector.favoritesEmpty}
        </p>
      </div>
    )
  }

  const stageStyle: CSSProperties = {
    '--deck-glow': palette.primary,
    '--deck-beam': palette.accent,
  } as CSSProperties

  return (
    <div className={`profile-favorites-deck ${className}`.trim()}>
      <div
        ref={tiltRef}
        className="profile-favorites-deck__stage"
        style={stageStyle}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={finishDrag}
        onPointerCancel={finishDrag}
      >
        <div className="profile-favorites-deck__beam" aria-hidden />
        <div className="profile-favorites-deck__stack">
          {favorites.map((card, index) => {
            let offset = index - clampedIndex
            if (favorites.length > 2) {
              if (offset > favorites.length / 2) offset -= favorites.length
              if (offset < -favorites.length / 2) offset += favorites.length
            }
            const isCenter = index === clampedIndex
            const title = movieCardPrimaryTitle(card)
            const poster = movieCardPrimaryPoster(card)
            const filmPalette = readFilmPalette(card)
            const posterPalette =
              filmPalette != null
                ? { dominant: filmPalette.dominant, muted: filmPalette.muted, primary: filmPalette.dominant }
                : null
            const posterTransitionName = filmPosterViewTransitionNameIfKnown(card.film_id)
            const translateX = offset * 36 + (isCenter ? dragOffset * 0.35 : 0)
            const rotateY = offset * -12
            const scale = isCenter ? 1 : Math.max(0.72, 0.88 - Math.abs(offset) * 0.04)
            const zIndex = 20 - Math.abs(offset)
            return (
              <div
                key={card.id}
                className={`profile-favorites-deck__card${isCenter ? ' profile-favorites-deck__card--center' : ''}`}
                style={{
                  transform: `translateX(${translateX}px) rotateY(${rotateY}deg) scale(${scale})`,
                  zIndex,
                }}
                aria-hidden={!isCenter}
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
                  <span className="profile-favorites-deck__placeholder">{title}</span>
                )}
              </div>
            )
          })}
        </div>
      </div>
      {favorites.length > 1 ? (
        <p className="profile-favorites-deck__hint">{copy.profile.projector.favoritesSwipeHint}</p>
      ) : (
        <p className="profile-favorites-deck__hint">{copy.profile.projector.favoritesTapHint}</p>
      )}
      {overlayCard != null ? (
        <div className="profile-favorites-deck__overlay" role="dialog" aria-modal="true">
          <button
            type="button"
            className="profile-favorites-deck__overlay-backdrop"
            aria-label={copy.common.close}
            onClick={() => setOverlayCard(null)}
          />
          <div className="profile-favorites-deck__overlay-panel">
            <div className="profile-favorites-deck__overlay-toolbar">
              <IconButton
                size="s"
                mode="gray"
                aria-label={copy.common.close}
                onClick={() => setOverlayCard(null)}
              >
                <X className="block size-[18px]" aria-hidden />
              </IconButton>
            </div>
            <Link
              to={`/cards/${overlayCard.id}`}
              className="profile-favorites-deck__overlay-link"
              onClick={() => setOverlayCard(null)}
            >
              {movieCardPrimaryTitle(overlayCard)}
            </Link>
          </div>
        </div>
      ) : null}
    </div>
  )
}
