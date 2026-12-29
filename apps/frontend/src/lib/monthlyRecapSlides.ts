import type { MonthlyRecap, MonthlyRecapTopFilm } from '../api/profileTypes'
import {
  buildMonthlyRecapSlides as buildMonthlyRecapSlidesFromModules,
  type MonthlyRecapSlide,
  type MonthlyRecapSlideKind,
} from './monthlyRecapModules'


export type { MonthlyRecapSlide, MonthlyRecapSlideKind }
export { buildMonthlyRecapSlidesFromModules as buildMonthlyRecapSlides }

export type MonthCalendarCell = {
  day: number | null
  date: string | null
  count: number
  isPeak: boolean
}

const MONTH_NAMES = [
  '',
  'Январь',
  'Февраль',
  'Март',
  'Апрель',
  'Май',
  'Июнь',
  'Июль',
  'Август',
  'Сентябрь',
  'Октябрь',
  'Ноябрь',
  'Декабрь',
]

export function monthlyRecapMonthLabel(month: number): string {
  return MONTH_NAMES[month] ?? String(month)
}

function activityCountByDate(recap: MonthlyRecap): Map<string, number> {
  const map = new Map<string, number>()
  for (const row of recap.activity_days ?? []) {
    if (row.count > 0) {
      map.set(row.date, row.count)
    }
  }
  return map
}

export function peakActivityDate(recap: MonthlyRecap): string | null {
  if (recap.peak_activity_date != null && recap.peak_activity_count > 0) {
    return recap.peak_activity_date
  }
  let bestDate: string | null = null
  let bestCount = 0
  for (const row of recap.activity_days ?? []) {
    if (row.count > bestCount) {
      bestCount = row.count
      bestDate = row.date
    }
  }
  return bestCount > 0 ? bestDate : null
}

/** Monday-first calendar grid for a single month. */
export function buildMonthCalendarGrid(year: number, month: number, recap: MonthlyRecap): MonthCalendarCell[] {
  const counts = activityCountByDate(recap)
  const peak = peakActivityDate(recap)
  const first = new Date(Date.UTC(year, month - 1, 1))
  const daysInMonth = new Date(Date.UTC(year, month, 0)).getUTCDate()
  const mondayIndex = (first.getUTCDay() + 6) % 7
  const cells: MonthCalendarCell[] = []

  for (let i = 0; i < mondayIndex; i += 1) {
    cells.push({ day: null, date: null, count: 0, isPeak: false })
  }
  for (let day = 1; day <= daysInMonth; day += 1) {
    const date = `${year}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`
    const count = counts.get(date) ?? 0
    cells.push({
      day,
      date,
      count,
      isPeak: peak != null && date === peak,
    })
  }
  return cells
}


export function mosaicPosterUrls(recap: MonthlyRecap, limit = 9): string[] {
  const urls: string[] = []
  const push = (url: string | null | undefined) => {
    if (url == null || url === '') return
    if (urls.includes(url)) return
    urls.push(url)
  }
  for (const url of recap.cover_posters ?? []) {
    push(url)
    if (urls.length >= limit) break
  }
  if (urls.length < limit) {
    for (const film of recap.top_films) {
      push(film.poster_url)
      if (urls.length >= limit) break
    }
  }
  return urls.slice(0, limit)
}

export function topFilmsForFinale(recap: MonthlyRecap, limit = 3): MonthlyRecapTopFilm[] {
  return recap.top_films.slice(0, limit)
}

export function tastePosterFan(recap: MonthlyRecap, limit = 5): string[] {
  const urls: string[] = []
  for (const film of recap.top_films) {
    if (film.poster_url != null && film.poster_url !== '' && !urls.includes(film.poster_url)) {
      urls.push(film.poster_url)
    }
    if (urls.length >= limit) break
  }
  return urls
}

export function topDecadeLabel(recap: MonthlyRecap): string | null {
  const rows = [...(recap.decade_breakdown ?? [])].sort((a, b) => b.count - a.count)
  const top = rows.find((row) => row.count > 0)
  return top?.label ?? null
}

export function filmsWord(count: number): string {
  if (count % 10 === 1 && count % 100 !== 11) return 'фильм'
  if (count % 10 >= 2 && count % 10 <= 4 && !(count % 100 >= 12 && count % 100 <= 14)) {
    return 'фильма'
  }
  return 'фильмов'
}

export function formatSignedDelta(value: number, fractionDigits = 0): string {
  const sign = value > 0 ? '+' : ''
  return `${sign}${value.toFixed(fractionDigits)}`
}

export function finalePostcardLines(recap: MonthlyRecap): string[] {
  const lines: string[] = []
  const month = recap.month_label ?? monthlyRecapMonthLabel(recap.month)
  lines.push(`${month}: ${recap.total_rated} ${filmsWord(recap.total_rated)}`)
  const top = recap.top_films[0]
  if (top != null) {
    lines.push(`Топ: ${top.title}`)
  } else if (recap.genre_of_month != null && recap.genre_of_month.trim() !== '') {
    lines.push(recap.genre_of_month)
  }
  if (lines.length < 3) {
    lines.push(`Средняя ${recap.average_rating.toFixed(1)}`)
  }
  return lines.slice(0, 3)
}
