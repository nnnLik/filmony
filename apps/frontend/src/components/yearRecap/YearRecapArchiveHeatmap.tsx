import { useEffect, useMemo } from 'react'

import {
  buildActivityHeatmapGrid,
  formatActivityDayLabel,
  type ActivityBucket,
} from '../../lib/activityHeatmapGrid'

type YearRecapArchiveHeatmapProps = {
  activityStart: string
  activityEnd: string
  activityDays: ActivityBucket[]
  peakDay: string | null
  reducedMotion: boolean
  onReveal?: () => void
}

const LEVEL_STYLE: Record<0 | 1 | 2 | 3 | 4, string> = {
  0: 'bg-[color-mix(in_srgb,var(--yr-accent)_8%,transparent)]',
  1: 'bg-[color-mix(in_srgb,var(--yr-accent)_28%,transparent)]',
  2: 'bg-[color-mix(in_srgb,var(--yr-accent)_48%,transparent)]',
  3: 'bg-[color-mix(in_srgb,var(--yr-accent)_68%,transparent)]',
  4: 'bg-[color-mix(in_srgb,var(--yr-accent)_92%,transparent)]',
}

export function YearRecapArchiveHeatmap({
  activityStart,
  activityEnd,
  activityDays,
  peakDay,
  reducedMotion,
  onReveal,
}: YearRecapArchiveHeatmapProps) {
  const grid = useMemo(
    () => buildActivityHeatmapGrid(activityDays, activityStart, activityEnd),
    [activityDays, activityEnd, activityStart],
  )

  const weekCount = grid[0]?.length ?? 0
  const cellPx = weekCount > 48 ? 5 : weekCount > 40 ? 6 : 7
  const gapPx = 2

  useEffect(() => {
    if (onReveal == null) return
    const delay = reducedMotion ? 0 : 700
    const id = window.setTimeout(() => onReveal(), delay)
    return () => window.clearTimeout(id)
  }, [onReveal, reducedMotion])

  return (
    <div className="flex w-full max-w-md flex-col items-center">
      <div className="flex w-full justify-center overflow-x-auto px-1 pb-1">
        <div
          className="inline-grid shrink-0"
          style={{
            gridTemplateRows: `repeat(7, ${cellPx}px)`,
            gridTemplateColumns: `repeat(${weekCount}, ${cellPx}px)`,
            gap: gapPx,
          }}
          role="img"
          aria-label="Активность оценок за год"
        >
          {grid.flatMap((row, dayIndex) =>
            row.map((cell, weekIndex) => {
              if (!cell.inRange) {
                return (
                  <span
                    key={`${weekIndex}-${dayIndex}`}
                    className="rounded-[1px] bg-transparent"
                    style={{ width: cellPx, height: cellPx }}
                    aria-hidden
                  />
                )
              }
              const level = cell.level
              const isPeak = peakDay != null && cell.date === peakDay && cell.count > 0
              return (
                <span
                  key={`${weekIndex}-${dayIndex}`}
                  title={
                    cell.count > 0 ? `${cell.date}: ${cell.count}` : cell.date
                  }
                  className={`rounded-[1px] ${LEVEL_STYLE[level]} ${
                    isPeak
                      ? 'ring-1 ring-(--filmony-text) ring-offset-1 ring-offset-(--filmony-void)'
                      : ''
                  } ${reducedMotion ? '' : 'yr-heatmap-cell'}`}
                  style={{
                    width: cellPx,
                    height: cellPx,
                    animationDelay: reducedMotion
                      ? undefined
                      : `${(weekIndex * 7 + dayIndex) * 6}ms`,
                  }}
                />
              )
            }),
          )}
        </div>
      </div>
      <p className="mt-2 text-center text-[10px] text-(--filmony-muted)">
        {formatActivityDayLabel(activityStart)} — {formatActivityDayLabel(activityEnd)}
        {peakDay != null && peakDay !== '' ? ` · рекорд ${formatActivityDayLabel(peakDay)}` : ''}
      </p>
    </div>
  )
}