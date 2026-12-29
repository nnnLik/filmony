import { useCallback, useMemo, useRef, useSyncExternalStore } from 'react'

import { formatRating, normalizeRating } from '../../lib/createCardBinding'
import { ratingDashOffset, ratingPalette } from '../../lib/ratingDisplay'
import { safeHapticImpact } from '../../lib/safeHaptic'

const PIXELS_PER_HALF_STEP = 12
const RING_CIRCUMFERENCE = 219.99

export type RatingSwipeControlProps = {
  rating: number
  onRatingChange: (value: number) => void
  disabled?: boolean
  ratingPulsePlay?: boolean
}

function subscribeReducedMotion(onStoreChange: () => void): () => void {
  const mq = window.matchMedia('(prefers-reduced-motion: reduce)')
  mq.addEventListener('change', onStoreChange)
  return () => {
    mq.removeEventListener('change', onStoreChange)
  }
}

function getReducedMotionSnapshot(): boolean {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function getReducedMotionServerSnapshot(): boolean {
  return false
}

export function RatingSwipeControl({
  rating,
  onRatingChange,
  disabled = false,
  ratingPulsePlay = false,
}: RatingSwipeControlProps) {
  const reduceMotion = useSyncExternalStore(
    subscribeReducedMotion,
    getReducedMotionSnapshot,
    getReducedMotionServerSnapshot,
  )
  const palette = useMemo(() => ratingPalette(rating), [rating])
  const dashOffset = ratingDashOffset(rating)

  const dragRef = useRef<{ startY: number; baseline: number } | null>(null)
  const lastEmittedRef = useRef(rating)

  const applyDragDelta = useCallback(
    (clientY: number) => {
      const drag = dragRef.current
      if (drag === null) {
        return
      }
      const deltaY = clientY - drag.startY
      const halfSteps = Math.round(-deltaY / PIXELS_PER_HALF_STEP)
      const next = normalizeRating(drag.baseline + halfSteps * 0.5)
      if (next === lastEmittedRef.current) {
        return
      }
      lastEmittedRef.current = next
      safeHapticImpact('light')
      onRatingChange(next)
    },
    [onRatingChange],
  )

  const endDrag = useCallback((target: HTMLElement, pointerId: number) => {
    if (dragRef.current === null) {
      return
    }
    dragRef.current = null
    if (target.hasPointerCapture(pointerId)) {
      target.releasePointerCapture(pointerId)
    }
  }, [])

  const onPointerDown = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      if (disabled || event.button !== 0) {
        return
      }
      event.preventDefault()
      const target = event.currentTarget
      target.setPointerCapture(event.pointerId)
      dragRef.current = { startY: event.clientY, baseline: rating }
      lastEmittedRef.current = rating
    },
    [disabled, rating],
  )

  const onPointerMove = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      if (dragRef.current === null || disabled) {
        return
      }
      applyDragDelta(event.clientY)
    },
    [applyDragDelta, disabled],
  )

  const onPointerUp = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      endDrag(event.currentTarget, event.pointerId)
    },
    [endDrag],
  )

  const onPointerCancel = useCallback(
    (event: React.PointerEvent<HTMLDivElement>) => {
      endDrag(event.currentTarget, event.pointerId)
    },
    [endDrag],
  )

  const progressTransition = reduceMotion ? undefined : 'stroke-dashoffset 0.12s ease-out'

  return (
    <div className="flex flex-col items-center">
      <div
        role="slider"
        aria-valuemin={1}
        aria-valuemax={10}
        aria-valuenow={rating}
        aria-label="Оценка"
        aria-disabled={disabled || undefined}
        tabIndex={disabled ? -1 : 0}
        className={`motion-rate-pulse relative flex size-36 shrink-0 touch-none items-center justify-center rounded-full select-none ${
          ratingPulsePlay ? 'motion-rate-pulse--play' : ''
        } ${disabled ? 'opacity-50' : 'cursor-grab active:cursor-grabbing'}`}
        style={{
          touchAction: 'none',
          backgroundColor: palette.track,
          boxShadow: `0 8px 28px rgba(0,0,0,0.28), inset 0 0 24px ${palette.glow}`,
        }}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerCancel}
      >
        <svg viewBox="0 0 80 80" className="absolute size-36 -rotate-90" aria-hidden>
          <circle cx="40" cy="40" fill="none" r="34" stroke="rgba(255,255,255,0.1)" strokeWidth="6" />
          <circle
            cx="40"
            cy="40"
            fill="none"
            r="34"
            stroke={palette.ring}
            strokeDasharray={RING_CIRCUMFERENCE}
            strokeDashoffset={dashOffset}
            strokeLinecap="round"
            strokeWidth="6"
            style={{
              filter: `drop-shadow(0 0 6px ${palette.glow})`,
              transition: progressTransition,
            }}
          />
        </svg>
        <span
          className="relative text-4xl font-extrabold tabular-nums drop-shadow-sm"
          style={{ color: palette.text }}
        >
          {formatRating(rating)}
        </span>
      </div>
      <p className="mt-2 text-xs text-(--tgui--hint_color)">Потяните вверх или вниз.</p>
    </div>
  )
}
