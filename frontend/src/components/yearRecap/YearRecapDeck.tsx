import { useCallback, useEffect, useMemo, useRef, useState } from 'react'

import type { YearRecapPayload, YearRecapSlide } from '../../api/yearRecapTypes'
import { useYearRecapParallax } from '../../hooks/useYearRecapParallax'
import {
  readYearRecapDeckIndex,
  writeYearRecapDeckIndex,
} from '../../lib/yearRecapDeckStorage'
import { prefersReducedMotion, yearRecapThemeVars } from '../../lib/yearRecapTheme'
import { safeHapticImpact } from '../../lib/safeHaptic'

import { unlockYearRecapAutoplay } from '../../lib/yearRecapAutoplay'
import { personalDeckSoundtrack } from '../../lib/yearRecapMusic'

import { YearRecapAmbientBackground } from './YearRecapAmbientBackground'
import { YearRecapAudio } from './YearRecapAudio'
import { YearRecapSlideView } from './YearRecapSlideView'

type YearRecapDeckProps = {
  payload: YearRecapPayload
  deckYear: number
  /** Stable key for session slide index (user id or `me`). */
  progressUserKey: string
  /** Public deck hides share and personal actions. */
  readOnly?: boolean
  onShare?: () => void
  onExit?: () => void
}

const SWIPE_THRESHOLD_PX = 48
export function YearRecapDeck({
  payload,
  deckYear,
  progressUserKey,
  readOnly = false,
  onShare,
  onExit,
}: YearRecapDeckProps) {
  const slides = payload.slides
  const [index, setIndex] = useState(() =>
    readYearRecapDeckIndex(progressUserKey, deckYear, slides.length),
  )
  const [playGeneration, setPlayGeneration] = useState(0)
  const touchStartX = useRef<number | null>(null)
  const containerRef = useRef<HTMLDivElement | null>(null)
  const rootRef = useRef<HTMLDivElement | null>(null)
  const revealGuard = useRef<number | null>(null)

  const themeVars = useMemo(() => yearRecapThemeVars(payload.theme), [payload.theme])
  const reducedMotion = useMemo(() => prefersReducedMotion(), [])
  const deckPosters = useMemo(() => {
    const cover = slides.find((item) => item.kind === 'cover')
    const raw = cover?.data.mosaic_posters
    if (!Array.isArray(raw)) return []
    return raw.filter((url): url is string => typeof url === 'string' && url.length > 0)
  }, [slides])
  useYearRecapParallax(rootRef, !reducedMotion)

  const armAudio = useCallback(() => {
    setPlayGeneration((value) => value + 1)
  }, [])

  const goTo = useCallback(
    (next: number) => {
      armAudio()
      setIndex((current) => {
        const clamped = Math.max(0, Math.min(slides.length - 1, next))
        if (clamped !== current) {
          safeHapticImpact('light')
        }
        writeYearRecapDeckIndex(progressUserKey, deckYear, clamped)
        return clamped
      })
    },
    [armAudio, deckYear, progressUserKey, slides.length],
  )

  useEffect(() => {
    writeYearRecapDeckIndex(progressUserKey, deckYear, index)
  }, [deckYear, index, progressUserKey])

  const next = useCallback(() => {
    if (index >= slides.length - 1) {
      onExit?.()
      return
    }
    goTo(index + 1)
  }, [goTo, index, onExit, slides.length])
  const prev = useCallback(() => goTo(index - 1), [goTo, index])

  useEffect(() => {
    const handler = (event: KeyboardEvent) => {
      if (event.key === 'ArrowRight') next()
      else if (event.key === 'ArrowLeft') prev()
      else if (event.key === 'Escape') onExit?.()
    }
    window.addEventListener('keydown', handler)
    return () => window.removeEventListener('keydown', handler)
  }, [next, prev, onExit])

  const slide: YearRecapSlide | undefined = slides[index]
  const deckPersonalSoundtrack = useMemo(() => personalDeckSoundtrack(slides), [slides])

  const audioArmed = deckPersonalSoundtrack != null

  useEffect(() => {
    const root = rootRef.current
    if (root == null) return
    const armFromGesture = () => {
      unlockYearRecapAutoplay()
      setPlayGeneration((value) => value + 1)
    }
    root.addEventListener('pointerdown', armFromGesture, { passive: true })
    return () => root.removeEventListener('pointerdown', armFromGesture)
  }, [])

  const onChartReveal = useCallback(() => {
    if (revealGuard.current === index) return
    revealGuard.current = index
    safeHapticImpact('medium')
  }, [index])

  const handleTouchStart = (event: React.TouchEvent) => {
    touchStartX.current = event.touches[0]?.clientX ?? null
  }

  const handleTouchEnd = (event: React.TouchEvent) => {
    if (touchStartX.current == null) return
    const endX = event.changedTouches[0]?.clientX ?? touchStartX.current
    const delta = endX - touchStartX.current
    touchStartX.current = null
    if (Math.abs(delta) < SWIPE_THRESHOLD_PX) return
    if (delta < 0) next()
    else prev()
  }

  const handleTap = (event: React.MouseEvent<HTMLDivElement>) => {
    const rect = containerRef.current?.getBoundingClientRect()
    if (rect == null) return
    const x = event.clientX - rect.left
    if (x < rect.width / 3) prev()
    else next()
  }

  const isLast = index === slides.length - 1

  return (
    <div
      ref={rootRef}
      className="year-recap-deck relative flex min-h-dvh flex-col overflow-hidden bg-(--filmony-void) text-(--filmony-text)"
      style={themeVars}
    >
      {slide != null ? (
        <YearRecapAmbientBackground
          slide={slide}
          deckPosters={deckPosters}
          reducedMotion={reducedMotion}
        />
      ) : null}
      <div
        className="pointer-events-none absolute inset-0 opacity-35"
        style={{ backgroundImage: 'var(--yr-texture)', backgroundSize: 'var(--yr-texture-size)' }}
        aria-hidden
      />
      <div
        className="pointer-events-none absolute inset-0"
        style={{
          background:
            'radial-gradient(130% 90% at 50% 0%, color-mix(in srgb, var(--yr-accent) 18%, transparent) 0%, transparent 50%)',
        }}
        aria-hidden
      />

      <header className="relative z-10 flex items-center gap-2 px-3 pt-3">
        <button
          type="button"
          className="flex min-h-10 min-w-10 items-center justify-center rounded-xl text-lg text-(--filmony-mint)"
          aria-label="Закрыть"
          onClick={onExit}
        >
          ←
        </button>
        <div className="flex flex-1 gap-1" aria-hidden>
          {slides.map((item, i) => (
            <span
              key={`${item.kind}-${i}`}
              className="h-1 flex-1 rounded-full transition-colors"
              style={{
                backgroundColor:
                  i <= index
                    ? 'var(--yr-accent)'
                    : 'color-mix(in srgb, var(--yr-accent) 18%, transparent)',
              }}
            />
          ))}
        </div>
        <YearRecapAudio
          soundtrack={deckPersonalSoundtrack}
          armed={audioArmed}
          playGeneration={playGeneration}
        />
      </header>

      <div
        ref={containerRef}
        className="relative z-10 flex min-h-0 flex-1 flex-col overflow-visible"
        onTouchStart={handleTouchStart}
        onTouchEnd={handleTouchEnd}
        onClick={handleTap}
      >
        {slide != null ? (
          <YearRecapSlideView
            key={`${slide.kind}-${index}`}
            slide={slide}
            isLast={isLast}
            reducedMotion={reducedMotion}
            readOnly={readOnly}
            onShare={onShare}
            onExit={onExit}
            onChartReveal={onChartReveal}
          />
        ) : null}
      </div>

      <footer className="relative z-10 flex items-center justify-between px-4 pb-[max(16px,env(safe-area-inset-bottom))] pt-2">
        <button
          type="button"
          className="rounded-xl px-3 py-2 text-sm text-(--filmony-muted) disabled:opacity-30"
          disabled={index === 0}
          onClick={prev}
        >
          Назад
        </button>
        <span className="text-xs tabular-nums text-(--filmony-muted)">
          {index + 1} / {slides.length}
        </span>
        <button
          type="button"
          className="rounded-xl px-3 py-2 text-sm font-semibold text-(--yr-accent)"
          onClick={next}
        >
          {isLast ? 'Готово' : 'Далее'}
        </button>
      </footer>
    </div>
  )
}
