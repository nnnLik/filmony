import { IconButton } from '@telegram-apps/telegram-ui'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'

import type { ActivityDistributionItem } from '../../../api/profileTypes'
import { copy } from '../../../lib/copy/ru'
import { monthlyRecapMonthLabel } from '../../../lib/monthlyRecapSlides'
import { FilmonyBottomSheet } from '../../ui/FilmonyBottomSheet'
import { ProfileActivityHeatmap } from '../ProfileActivityHeatmap'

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

function monthRangeYm(year: number, month: number): { start: string; end: string } {
  if (!Number.isInteger(year) || !Number.isInteger(month) || month < 1 || month > 12) {
    return monthRangeYm(utcYmNow().year, utcYmNow().month)
  }
  const start = new Date(Date.UTC(year, month - 1, 1))
  const end = new Date(Date.UTC(year, month, 0))
  if (Number.isNaN(start.getTime()) || Number.isNaN(end.getTime())) {
    return monthRangeYm(utcYmNow().year, utcYmNow().month)
  }
  const fmt = (d: Date) => d.toISOString().slice(0, 10)
  return { start: fmt(start), end: fmt(end) }
}

function clampDate(value: string, min: string, max: string): string {
  if (value < min) return min
  if (value > max) return max
  return value
}

function shiftMonth(year: number, month: number, delta: number): { year: number; month: number } {
  const d = new Date(Date.UTC(year, month - 1 + delta, 1))
  return { year: d.getUTCFullYear(), month: d.getUTCMonth() + 1 }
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

  const windowRange = useMemo(() => {
    if (!rangeReady) {
      return null
    }
    const month = monthRangeYm(viewYm.year, viewYm.month)
    return {
      start: clampDate(month.start, activityStart, activityEnd),
      end: clampDate(month.end, activityStart, activityEnd),
    }
  }, [activityEnd, activityStart, rangeReady, viewYm.month, viewYm.year])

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
      {loading || !rangeReady || windowRange == null ? (
        <p className="text-sm text-(--tgui--hint_color)">{copy.profile.projector.diaryLoading}</p>
      ) : (
        <ProfileActivityHeatmap
          activity={activity}
          activityStart={windowRange.start}
          activityEnd={windowRange.end}
          loading={loading}
          onDaySelect={onDaySelect}
        />
      )}
    </FilmonyBottomSheet>
  )
}
