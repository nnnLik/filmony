import { useCallback, useEffect, useMemo, useRef, useState } from 'react'

import type { MonthlyRecap } from '../../api/profileTypes'
import { monthlyRecapThemeVars } from '../../lib/monthlyRecapPalette'
import {
  buildMonthlyRecapSlides,
  mosaicPosterUrls,
  type MonthlyRecapSlide,
} from '../../lib/monthlyRecapSlides'
import { copyMonthlyRecapPublicLink, shareMonthlyRecapCard } from '../../lib/monthlyRecapShare'
import { safeHapticImpact } from '../../lib/safeHaptic'
import { prefersReducedMotion } from '../../lib/yearRecapTheme'

import { MonthlyRecapBackground } from './MonthlyRecapBackground'
import { MonthlyRecapSlideView } from './MonthlyRecapSlideView'

type MonthlyRecapDeckProps = {
  recap: MonthlyRecap
  shareUserId: string | null
  onExit?: () => void
  isOwner?: boolean
  isHidden?: boolean
  onVisibilityChange?: (hidden: boolean) => void
  visibilityBusy?: boolean
}

const SWIPE_THRESHOLD_PX = 48

export function MonthlyRecapDeck({
  recap,
  shareUserId,
  onExit,
  isOwner = false,
  isHidden = false,
  onVisibilityChange,
  visibilityBusy = false,
}: MonthlyRecapDeckProps) {
  const slides = useMemo(() => buildMonthlyRecapSlides(recap), [recap])
  const [index, setIndex] = useState(0)
  const [shareBusy, setShareBusy] = useState(false)
  const [shareToast, setShareToast] = useState<string | null>(null)
  const touchStartX = useRef<number | null>(null)
  const containerRef = useRef<HTMLDivElement | null>(null)

  const themeVars = useMemo(() => monthlyRecapThemeVars(recap.month), [recap.month])
  const reducedMotion = useMemo(() => prefersReducedMotion(), [])
  const deckPosters = useMemo(() => mosaicPosterUrls(recap), [recap])

  const activeIndex = Math.min(index, Math.max(0, slides.length - 1))

  const goTo = useCallback(
    (next: number) => {
      setIndex((current) => {
        const clamped = Math.max(0, Math.min(slides.length - 1, next))
        if (clamped !== current) {
          safeHapticImpact('light')
        }
        return clamped
      })
    },
    [slides.length],
  )

  const next = useCallback(() => {
    if (activeIndex >= slides.length - 1) {
      onExit?.()
      return
    }
    goTo(activeIndex + 1)
  }, [activeIndex, goTo, onExit, slides.length])

  const prev = useCallback(() => goTo(activeIndex - 1), [activeIndex, goTo])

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
    const target = event.target
    if (target instanceof Element && target.closest('button, a') != null) {
      return
    }
    const clientX = event.clientX
    const rect = containerRef.current?.getBoundingClientRect()
    if (rect == null) return
    const x = clientX - rect.left
    if (x < rect.width / 3) prev()
    else next()
  }

  const slide: MonthlyRecapSlide | undefined = slides[activeIndex]
  const isLast = activeIndex === slides.length - 1

  const handleShare = useCallback(async () => {
    if (shareUserId == null) return
    setShareBusy(true)
    try {
      const mode = await shareMonthlyRecapCard({
        userId: shareUserId,
        year: recap.year,
        month: recap.month,
        totalRated: recap.total_rated,
        averageRating: recap.average_rating,
        topFilms: recap.top_films,
      })
      const message =
        mode === 'shared' ? 'Готово' : mode === 'telegram' ? 'Открыли Telegram или скачали карточку' : 'Сохранено'
      setShareToast(message)
      window.setTimeout(() => setShareToast(null), 2400)
    } finally {
      setShareBusy(false)
    }
  }, [recap, shareUserId])

  const handleCopyLink = useCallback(async () => {
    if (shareUserId == null) return
    const ok = await copyMonthlyRecapPublicLink(shareUserId, recap.year, recap.month)
    setShareToast(ok ? 'Ссылка скопирована' : 'Не удалось скопировать')
    window.setTimeout(() => setShareToast(null), 2400)
  }, [recap.month, recap.year, shareUserId])

  if (slides.length === 0) {
    return null
  }

  return (
    <div
      className="monthly-recap-deck relative flex min-h-dvh flex-col overflow-hidden bg-(--filmony-void) text-(--filmony-text)"
      style={themeVars}
    >
      <MonthlyRecapBackground posterUrls={deckPosters} reducedMotion={reducedMotion} />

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
              className="h-0.5 flex-1 rounded-full transition-colors"
              style={{
                backgroundColor:
                  i <= activeIndex
                    ? 'var(--mr-accent)'
                    : 'color-mix(in srgb, var(--mr-accent) 18%, transparent)',
              }}
            />
          ))}
        </div>
        {isOwner && onVisibilityChange != null ? (
          <button
            type="button"
            disabled={visibilityBusy}
            className="shrink-0 rounded-lg px-2 py-1.5 text-[11px] text-(--filmony-muted) disabled:opacity-40"
            onClick={() => onVisibilityChange(!isHidden)}
          >
            {isHidden ? 'Показать в профиле' : 'Скрыть'}
          </button>
        ) : null}
      </header>

      <div
        ref={containerRef}
        className="relative z-10 flex min-h-0 flex-1 flex-col overflow-hidden"
        onTouchStart={handleTouchStart}
        onTouchEnd={handleTouchEnd}
        onClick={handleTap}
      >
        {slide != null ? (
          <MonthlyRecapSlideView
            key={`${slide.kind}-${activeIndex}`}
            slide={slide}
            recap={recap}
            reducedMotion={reducedMotion}
            shareUserId={shareUserId}
            onShare={() => void handleShare()}
            onCopyLink={() => void handleCopyLink()}
            shareBusy={shareBusy}
          />
        ) : null}
      </div>

      {shareToast != null ? (
        <p className="pointer-events-none absolute inset-x-0 bottom-20 z-20 text-center text-xs text-(--filmony-muted)">
          {shareToast}
        </p>
      ) : null}

      <footer className="relative z-10 flex items-center justify-between px-4 pt-2 pb-[max(16px,env(safe-area-inset-bottom))]">
        <button
          type="button"
          className="rounded-xl px-3 py-2 text-sm text-(--filmony-muted) disabled:opacity-30"
          disabled={activeIndex === 0}
          onClick={prev}
        >
          Назад
        </button>
        <button
          type="button"
          className="rounded-xl px-3 py-2 text-sm font-semibold"
          style={{ color: 'var(--mr-accent)' }}
          onClick={next}
        >
          {isLast ? 'Готово' : 'Далее'}
        </button>
      </footer>
    </div>
  )
}
