import { IconButton } from '@telegram-apps/telegram-ui'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'

import type { ActivityDistributionItem } from '../../../api/profileTypes'
import { copy } from '../../../lib/copy/ru'
import { monthlyRecapMonthLabel } from '../../../lib/monthlyRecapSlides'
import { FilmonyBottomSheet } from '../../ui/FilmonyBottomSheet'

import './ProfileDiarySheet.css'

export type ProfileDiarySheetProps = {
  open: boolean
  onClose: () => void
  activity: ActivityDistributionItem[]
  activityStart: string
  activityEnd: string
  loading?: boolean
  onDaySelect?: (isoDate: string) => void
}

const ISO_DATE_RE = /^\d{4}-\d{2}-\d{2}$/
const WEEKDAYS = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'] as const

function isIsoDate(value: string): boolean {
  return ISO_DATE_RE.test(value.trim())
}

function utcYmNow(): { year: number; month: number } {
  const now = new Date()
  return { year: now.getUTCFullYear(), month: now.getUTCMonth() + 1 }
}

function parseYm(isoDate: string): { year: number; month: number } {
  const trimmed = isoDate.trim()
  if (!isIsoDate(trimmed)) {
    return utcYmNow()
  }
  const [year, month] = trimmed.split('-').map(Number)
  if (!Number.isInteger(year) || !Number.isInteger(month) || month < 1 || month > 12) {
    return utcYmNow()
  }
  return { year, month }
}

function shiftMonth(year: number, month: number, delta: number): { year: number; month: number } {
  const d = new Date(Date.UTC(year, month - 1 + delta, 1))
  return { year: d.getUTCFullYear(), month: d.getUTCMonth() + 1 }
}

function isoDateUtc(year: number, month: number, day: number): string {
  return new Date(Date.UTC(year, month - 1, day)).toISOString().slice(0, 10)
}

function mondayIndex(year: number, month: number): number {
  const weekday = new Date(Date.UTC(year, month - 1, 1)).getUTCDay()
  return weekday === 0 ? 6 : weekday - 1
}

function daysInMonth(year: number, month: number): number {
  return new Date(Date.UTC(year, month, 0)).getUTCDate()
}

function intensityLevel(count: number, max: number): 0 | 1 | 2 | 3 | 4 {
  if (count <= 0 || max <= 0) return 0
  const t = count / max
  if (t > 0.75) return 4
  if (t > 0.5) return 3
  if (t > 0.25) return 2
  return 1
}

export function ProfileDiarySheet({
  open,
  onClose,
  activity,
  activityStart,
  activityEnd,
  loading = false,
  onDaySelect,
}: ProfileDiarySheetProps) {
  const rangeReady = isIsoDate(activityStart) && isIsoDate(activityEnd)
  const endYm = parseYm(activityEnd)
  const [viewYm, setViewYm] = useState(endYm)

  useEffect(() => {
    if (!open) {
      return
    }
    const ym = parseYm(activityEnd)
    queueMicrotask(() => {
      setViewYm(ym)
    })
  }, [open, activityEnd])

  const globalStartYm = parseYm(activityStart)
  const globalEndYm = parseYm(activityEnd)

  const canPrev =
    viewYm.year > globalStartYm.year ||
    (viewYm.year === globalStartYm.year && viewYm.month > globalStartYm.month)
  const canNext =
    viewYm.year < globalEndYm.year ||
    (viewYm.year === globalEndYm.year && viewYm.month < globalEndYm.month)

  const counts = useMemo(() => {
    const map = new Map<string, number>()
    for (const item of activity) {
      map.set(item.date, item.count)
    }
    return map
  }, [activity])

  const monthMax = useMemo(() => {
    let max = 0
    const dim = daysInMonth(viewYm.year, viewYm.month)
    for (let day = 1; day <= dim; day += 1) {
      const iso = isoDateUtc(viewYm.year, viewYm.month, day)
      max = Math.max(max, counts.get(iso) ?? 0)
    }
    return max
  }, [counts, viewYm.month, viewYm.year])

  const cells = useMemo(() => {
    const pad = mondayIndex(viewYm.year, viewYm.month)
    const dim = daysInMonth(viewYm.year, viewYm.month)
    const next: Array<{ iso: string | null; day: number | null }> = []
    for (let i = 0; i < pad; i += 1) {
      next.push({ iso: null, day: null })
    }
    for (let day = 1; day <= dim; day += 1) {
      next.push({ iso: isoDateUtc(viewYm.year, viewYm.month, day), day })
    }
    return next
  }, [viewYm.month, viewYm.year])

  const monthTitle = `${monthlyRecapMonthLabel(viewYm.month)} ${viewYm.year}`

  return (
    <FilmonyBottomSheet
      open={open}
      onClose={onClose}
      title={copy.profile.projector.diaryTitle}
      titleId="profile-diary-sheet-title"
      panelClassName="max-h-[min(82dvh,36rem)] overflow-y-auto"
    >
      <div className="flex items-center justify-between gap-2 pb-2">
        <IconButton
          size="s"
          mode="gray"
          disabled={!canPrev}
          aria-label={copy.profile.projector.diaryPrevMonth}
          onClick={() => setViewYm((prev) => shiftMonth(prev.year, prev.month, -1))}
        >
          <ChevronLeft className="block size-5" aria-hidden />
        </IconButton>
        <p className="text-sm font-semibold text-(--tgui--text_color)">{monthTitle}</p>
        <IconButton
          size="s"
          mode="gray"
          disabled={!canNext}
          aria-label={copy.profile.projector.diaryNextMonth}
          onClick={() => setViewYm((prev) => shiftMonth(prev.year, prev.month, 1))}
        >
          <ChevronRight className="block size-5" aria-hidden />
        </IconButton>
      </div>
      {loading || !rangeReady ? (
        <p className="text-sm text-(--tgui--hint_color)">{copy.profile.projector.diaryLoading}</p>
      ) : (
        <div className="profile-diary-calendar">
          {WEEKDAYS.map((label) => (
            <span key={label} className="profile-diary-calendar__dow">
              {label}
            </span>
          ))}
          {cells.map((cell, index) => {
            if (cell.iso == null || cell.day == null) {
              return <span key={`pad-${index}`} className="profile-diary-calendar__pad" />
            }
            const inRange = cell.iso >= activityStart && cell.iso <= activityEnd
            const count = counts.get(cell.iso) ?? 0
            const level = intensityLevel(count, monthMax)
            return (
              <button
                key={cell.iso}
                type="button"
                className={`profile-diary-calendar__day profile-diary-calendar__day--${level}`}
                disabled={!inRange}
                aria-label={cell.iso}
                onClick={() => {
                  if (inRange) onDaySelect?.(cell.iso as string)
                }}
              >
                {cell.day}
              </button>
            )
          })}
        </div>
      )}
    </FilmonyBottomSheet>
  )
}
