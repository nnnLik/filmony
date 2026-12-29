import { useMemo, useState } from 'react'

import type { ActivityDistributionItem } from '../../api/profileTypes'
import { clipHeatmapWindow, formatActivityDayLabel } from '../../lib/activityHeatmapGrid'

import './ProfileFilmstrip.css'

const DAY_MS = 86_400_000

type ProfileFilmstripProps = {
  activity: ActivityDistributionItem[]
  activityStart: string
  activityEnd: string
  loading?: boolean
  onDaySelect?: (isoDate: string) => void
}

type FilmstripDay = {
  date: string
  count: number
}

function isoDaysInclusive(start: string, end: string): string[] {
  const days: string[] = []
  let cursor = Date.parse(`${start}T00:00:00.000Z`)
  const endMs = Date.parse(`${end}T00:00:00.000Z`)
  while (cursor <= endMs) {
    days.push(new Date(cursor).toISOString().slice(0, 10))
    cursor += DAY_MS
  }
  return days
}

function formatCompletedCount(count: number): string {
  const mod10 = count % 10
  const mod100 = count % 100
  if (mod100 >= 11 && mod100 <= 14) {
    return `${count} просмотров`
  }
  if (mod10 === 1) {
    return `${count} просмотр`
  }
  if (mod10 >= 2 && mod10 <= 4) {
    return `${count} просмотра`
  }
  return `${count} просмотров`
}

function formatDayHint(isoDate: string, count: number): string {
  return `${formatActivityDayLabel(isoDate)} · ${formatCompletedCount(count)}`
}

function viewOpacity(count: number, maxCount: number): number {
  if (count <= 0) return 1
  if (maxCount <= 1) return 1
  return 0.3 + 0.7 * (count / maxCount)
}

export function ProfileFilmstrip({
  activity,
  activityStart,
  activityEnd,
  loading = false,
  onDaySelect,
}: ProfileFilmstripProps) {
  const [hintDate, setHintDate] = useState<string | null>(null)

  const clippedWindow = useMemo(
    () => clipHeatmapWindow(activityStart, activityEnd),
    [activityStart, activityEnd],
  )

  const days = useMemo((): FilmstripDay[] => {
    const countByDate = new Map(activity.map((bucket) => [bucket.date, bucket.count]))
    return isoDaysInclusive(clippedWindow.start, clippedWindow.end).map((date) => ({
      date,
      count: countByDate.get(date) ?? 0,
    }))
  }, [activity, clippedWindow])

  const maxCount = useMemo(
    () => Math.max(1, ...days.map((day) => day.count), 0),
    [days],
  )

  const hintedDay = useMemo(
    () => days.find((day) => day.date === hintDate) ?? null,
    [days, hintDate],
  )

  const handleDayActivate = (isoDate: string, count: number) => {
    setHintDate(isoDate)
    if (count <= 0) return
    onDaySelect?.(isoDate)
  }

  return (
    <section className="profile-filmstrip-wrap">
      <div
        className="profile-filmstrip"
        role="list"
        aria-label="Лента активности просмотров за последний месяц"
      >
        <div className="profile-filmstrip__track">
          {days.map((day) => {
            const dayHint = formatDayHint(day.date, day.count)
            const filled = day.count > 0
            return (
              <button
                key={day.date}
                type="button"
                role="listitem"
                title={dayHint}
                aria-label={dayHint}
                className={`profile-filmstrip__frame${
                  filled ? ' profile-filmstrip__frame--filled' : ''
                }${hintDate === day.date ? ' profile-filmstrip__frame--active' : ''}`}
                style={
                  filled
                    ? { opacity: viewOpacity(day.count, maxCount) }
                    : undefined
                }
                onMouseEnter={() => setHintDate(day.date)}
                onMouseLeave={() => setHintDate(null)}
                onFocus={() => setHintDate(day.date)}
                onBlur={() => setHintDate(null)}
                onClick={() => handleDayActivate(day.date, day.count)}
              />
            )
          })}
        </div>
      </div>
      <p className="profile-filmstrip__hint">
        {hintedDay ? formatDayHint(hintedDay.date, hintedDay.count) : '\u00a0'}
        {loading ? <span className="profile-filmstrip__loading">Обновление…</span> : null}
      </p>
    </section>
  )
}
