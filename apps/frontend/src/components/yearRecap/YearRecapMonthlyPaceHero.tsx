import type { YearRecapSlide } from '../../api/yearRecapTypes'
import { yearRecapMonthShort } from '../../lib/yearRecapMonthLabels'

export function YearRecapMonthlyPaceHero({
  slide,
  reducedMotion,
}: {
  slide: YearRecapSlide
  reducedMotion: boolean
}) {
  const data = slide.data
  const bars =
    (data.monthly_bars as Array<{ month: number; count: number }> | undefined) ?? []
  const avg =
    typeof data.avg_per_month === 'number'
      ? data.avg_per_month
      : Number(String(slide.big_value).replace(',', '.'))
  const activeMonths = typeof data.active_months === 'number' ? data.active_months : 0
  const max = Math.max(...bars.map((bar) => bar.count), avg, 1)
  const sorted = [...bars].sort((a, b) => a.month - b.month)
  const avgHeightPct = Math.max(8, (avg / max) * 100)

  return (
    <div className="flex w-full max-w-md flex-col gap-3 px-1">
      <p
        className="yr-display text-center text-5xl font-black leading-none tracking-tight"
        style={{ color: 'var(--yr-accent)' }}
      >
        {slide.big_value}
      </p>
      <p className="text-center text-[11px] uppercase tracking-wider text-(--filmony-muted)">
        в среднем за активный месяц · {activeMonths} мес.
      </p>
      <MonthlyPaceBars
        sorted={sorted}
        max={max}
        avgHeightPct={avgHeightPct}
        reducedMotion={reducedMotion}
      />
    </div>
  )
}

function MonthlyPaceBars({
  sorted,
  max,
  avgHeightPct,
  reducedMotion,
}: {
  sorted: Array<{ month: number; count: number }>
  max: number
  avgHeightPct: number
  reducedMotion: boolean
}) {
  return (
    <div className="relative flex h-36 w-full items-end gap-1">
      <MonthlyPaceAvgLine avgHeightPct={avgHeightPct} />
      {sorted.map((bar, index) => {
        const heightPct = Math.max(bar.count > 0 ? 10 : 4, (bar.count / max) * 100)
        const active = bar.count > 0
        return (
          <MonthlyPaceBar
            key={bar.month}
            heightPct={heightPct}
            active={active}
            monthLabel={yearRecapMonthShort(bar.month)}
            index={index}
            reducedMotion={reducedMotion}
          />
        )
      })}
    </div>
  )
}

function MonthlyPaceAvgLine({ avgHeightPct }: { avgHeightPct: number }) {
  return (
    <div
      className="pointer-events-none absolute left-0 right-0 z-10 border-t border-dashed"
      style={{
        bottom: `${avgHeightPct}%`,
        borderColor: 'color-mix(in srgb, var(--yr-accent) 70%, transparent)',
      }}
      aria-hidden
    />
  )
}

function MonthlyPaceBar({
  heightPct,
  active,
  monthLabel,
  index,
  reducedMotion,
}: {
  heightPct: number
  active: boolean
  monthLabel: string
  index: number
  reducedMotion: boolean
}) {
  return (
    <div className="flex h-full min-w-0 flex-1 flex-col items-center justify-end">
      <MonthlyPaceBarFill
        heightPct={heightPct}
        active={active}
        index={index}
        reducedMotion={reducedMotion}
      />
      <span className="mt-1 text-[9px] text-(--filmony-muted)">{monthLabel}</span>
    </div>
  )
}

function MonthlyPaceBarFill({
  heightPct,
  active,
  index,
  reducedMotion,
}: {
  heightPct: number
  active: boolean
  index: number
  reducedMotion: boolean
}) {
  return (
    <div
      className={`w-full rounded-t-md ${reducedMotion ? '' : 'yr-bar-grow'}`}
      style={{
        height: `${heightPct}%`,
        animationDelay: reducedMotion ? undefined : `${index * 40}ms`,
        backgroundColor: active
          ? 'color-mix(in srgb, var(--yr-accent) 78%, transparent)'
          : 'color-mix(in srgb, var(--yr-accent) 10%, transparent)',
      }}
    />
  )
}