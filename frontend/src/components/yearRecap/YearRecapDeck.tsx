import { useCallback, useEffect, useMemo, useRef, useState } from 'react'

import type { YearRecapPayload, YearRecapSlide } from '../../api/yearRecapTypes'
import { prefersReducedMotion, yearRecapThemeVars } from '../../lib/yearRecapTheme'

import { YearRecapAudio } from './YearRecapAudio'
import { YearRecapSlideView } from './YearRecapSlideView'

type YearRecapDeckProps = {
  payload: YearRecapPayload
  /** Public deck hides share and personal actions. */
  readOnly?: boolean
  onShare?: () => void
  onExit?: () => void
}

const SWIPE_THRESHOLD_PX = 48

export function YearRecapDeck({ payload, readOnly = false, onShare, onExit }: YearRecapDeckProps) {
  const slides = payload.slides
  const [index, setIndex] = useState(0)
  const [soundOn, setSoundOn] = useState(false)
  const touchStartX = useRef<number | null>(null)
  const containerRef = useRef<HTMLDivElement | null>(null)

  const themeVars = useMemo(() => yearRecapThemeVars(payload.theme), [payload.theme])
  const reducedMotion = useMemo(() => prefersReducedMotion(), [])

  const goTo = useCallback(
    (next: number) => {
      setIndex((current) => {
        const clamped = Math.max(0, Math.min(slides.length - 1, next))
        if (clamped !== current) {
          void import('@telegram-apps/sdk').then((sdk) => {
            try {
              sdk.hapticFeedback.impactOccurred('light')
            } catch {
              // haptics are best-effort
            }
          })
        }
        return clamped
      })
    },
    [slides.length],
  )

  const next = useCallback(() => goTo(index + 1), [goTo, index])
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

  const slide: YearRecapSlide | undefined = slides[index]
  const isLast = index === slides.length - 1

  return (
    <div
      className="relative flex min-h-dvh flex-col overflow-hidden bg-(--filmony-void) text-(--filmony-text)"
      style={themeVars}
    >
      <div
        className="pointer-events-none absolute inset-0 opacity-40"
        style={{ backgroundImage: 'var(--yr-texture)', backgroundSize: 'var(--yr-texture-size)' }}
        aria-hidden
      />
      <div
        className="pointer-events-none absolute inset-0"
        style={{
          background:
            'radial-gradient(120% 80% at 50% -10%, color-mix(in srgb, var(--yr-accent) 22%, transparent) 0%, transparent 55%)',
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
          soundtrack={payload.soundtrack}
          enabled={soundOn}
          onToggle={() => setSoundOn((prev) => !prev)}
        />
      </header>

      <div
        ref={containerRef}
        className="relative z-10 flex flex-1 flex-col"
        onTouchStart={handleTouchStart}
        onTouchEnd={handleTouchEnd}
        onClick={handleTap}
      >
        {slide != null ? (
          <YearRecapSlideView
            key={`${slide.kind}-${index}`}
            slide={slide}
            payload={payload}
            isLast={isLast}
            reducedMotion={reducedMotion}
            readOnly={readOnly}
            onShare={onShare}
            onExit={onExit}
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
          className="rounded-xl px-3 py-2 text-sm font-semibold text-(--yr-accent) disabled:opacity-30"
          disabled={isLast}
          onClick={next}
        >
          Далее
        </button>
      </footer>
    </div>
  )
}
