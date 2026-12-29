import type { MonthlyRecap } from '../api/profileTypes'
import { hashSeed, monthlyRecapSeed } from './copy/monthlyRecap'

export type MonthlyRecapSlideKind =
  | 'cover'
  | 'volume'
  | 'top'
  | 'taste'
  | 'people'
  | 'rhythm'
  | 'compare'
  | 'against_crowd'
  | 'surprise'
  | 'finale'

export type MonthlyRecapSlide = {
  kind: MonthlyRecapSlideKind
  surpriseId?: MonthlyRecapSurpriseId
}

export type MonthlyRecapSurpriseId =
  | 'country'
  | 'director'
  | 'franchise'
  | 'collection'
  | 'return'
  | 'record'

export type MonthlyRecapFamily = 'core' | 'highlight' | 'taste' | 'people' | 'rhythm' | 'compare' | 'surprise'

type ModuleDef = {
  id: MonthlyRecapSlideKind
  family: MonthlyRecapFamily
  core?: boolean
  eligible: (recap: MonthlyRecap) => boolean
  score: (recap: MonthlyRecap) => number
}

const MAX_SLIDES = 8
const MAX_PER_FAMILY = 2

const NARRATIVE_ORDER: MonthlyRecapSlideKind[] = [
  'cover',
  'volume',
  'rhythm',
  'compare',
  'top',
  'taste',
  'people',
  'against_crowd',
  'surprise',
  'finale',
]

export function activityDayCount(recap: MonthlyRecap): number {
  return (recap.activity_days ?? []).filter((row) => row.count > 0).length
}

export function weekdayActivityCounts(recap: MonthlyRecap): number[] {
  const counts = [0, 0, 0, 0, 0, 0, 0]
  for (const row of recap.activity_days ?? []) {
    if (row.count <= 0) continue
    const date = new Date(`${row.date}T00:00:00Z`)
    if (Number.isNaN(date.getTime())) continue
    const mondayIndex = (date.getUTCDay() + 6) % 7
    counts[mondayIndex] = (counts[mondayIndex] ?? 0) + row.count
  }
  return counts
}

export function peakWeekdayIndex(recap: MonthlyRecap): number {
  const counts = weekdayActivityCounts(recap)
  let best = 0
  for (let i = 1; i < counts.length; i += 1) {
    if ((counts[i] ?? 0) > (counts[best] ?? 0)) best = i
  }
  return best
}

function hasTasteSlide(recap: MonthlyRecap): boolean {
  if (recap.genre_of_month != null && recap.genre_of_month.trim() !== '') return true
  if (recap.top_country != null && recap.top_country.trim() !== '') return true
  return (recap.decade_breakdown ?? []).some((row) => row.count > 0)
}

function hasPeopleSlide(recap: MonthlyRecap): boolean {
  const director =
    recap.top_director_name != null &&
    recap.top_director_name.trim() !== '' &&
    (recap.top_director_count ?? 0) > 0
  const actor =
    recap.top_actor_name != null &&
    recap.top_actor_name.trim() !== '' &&
    (recap.top_actor_count ?? 0) > 0
  return director || actor
}

export function eligibleSurprises(recap: MonthlyRecap): MonthlyRecapSurpriseId[] {
  const ids: MonthlyRecapSurpriseId[] = []
  if ((recap.new_countries_count ?? 0) >= 1 && recap.total_rated >= 3) ids.push('country')
  const directorCount = recap.top_director_count ?? recap.director_breakdown?.[0]?.count ?? 0
  if (directorCount >= 3 && recap.total_rated >= 4 && directorCount / recap.total_rated >= 0.5) {
    ids.push('director')
  }
  if ((recap.franchise_breakdown ?? []).some((row) => row.count >= 2) && recap.total_rated >= 3) {
    ids.push('franchise')
  }
  if ((recap.collection_deltas ?? []).some((row) => row.films_rated_in_period >= 3)) {
    ids.push('collection')
  }
  if (recap.is_return_month === true) ids.push('return')
  if (recap.is_record_month === true) ids.push('record')
  return ids
}

const SURPRISE_SCORE: Record<MonthlyRecapSurpriseId, number> = {
  record: 60,
  return: 58,
  country: 55,
  director: 52,
  franchise: 50,
  collection: 48,
}

export function pickSurprise(recap: MonthlyRecap, seed: string): MonthlyRecapSurpriseId | null {
  const eligible = eligibleSurprises(recap)
  if (eligible.length === 0) return null
  const ranked = [...eligible].sort((a, b) => {
    const scoreDiff = SURPRISE_SCORE[b] - SURPRISE_SCORE[a]
    if (scoreDiff !== 0) return scoreDiff
    return hashSeed(`${seed}:${a}`) - hashSeed(`${seed}:${b}`)
  })
  return ranked[0] ?? null
}

const MODULES: ModuleDef[] = [
  { id: 'cover', family: 'core', core: true, eligible: (recap) => recap.total_rated > 0, score: () => 100 },
  { id: 'volume', family: 'core', core: true, eligible: (recap) => recap.total_rated > 0, score: () => 99 },
  { id: 'top', family: 'highlight', eligible: (recap) => recap.top_films.length > 0, score: () => 90 },
  { id: 'taste', family: 'taste', eligible: hasTasteSlide, score: () => 80 },
  { id: 'people', family: 'people', eligible: hasPeopleSlide, score: () => 70 },
  { id: 'rhythm', family: 'rhythm', eligible: (recap) => activityDayCount(recap) >= 4, score: () => 75 },
  {
    id: 'compare',
    family: 'compare',
    eligible: (recap) => recap.vs_previous_total_rated != null,
    score: () => 85,
  },
  {
    id: 'against_crowd',
    family: 'compare',
    eligible: (recap) => (recap.rating_contrast?.compared_count ?? 0) >= 3,
    score: () => 65,
  },
  {
    id: 'surprise',
    family: 'surprise',
    eligible: (recap) => eligibleSurprises(recap).length > 0,
    score: () => 50,
  },
  { id: 'finale', family: 'core', core: true, eligible: (recap) => recap.total_rated > 0, score: () => 1 },
]

export function buildMonthlyRecapSlides(
  recap: MonthlyRecap,
  userId?: string | null,
): MonthlyRecapSlide[] {
  if (recap.total_rated <= 0) return []
  const seed = monthlyRecapSeed(userId, recap.year, recap.month)
  const surpriseId = pickSurprise(recap, seed)

  const core = MODULES.filter((mod) => mod.core && mod.eligible(recap))
  const optional = MODULES.filter((mod) => !mod.core && mod.eligible(recap)).sort((a, b) => {
    const scoreDiff = b.score(recap) - a.score(recap)
    if (scoreDiff !== 0) return scoreDiff
    return hashSeed(`${seed}:${a.id}`) - hashSeed(`${seed}:${b.id}`)
  })

  const selected = new Set<MonthlyRecapSlideKind>(core.map((mod) => mod.id))
  const familyCount = new Map<MonthlyRecapFamily, number>()

  for (const mod of optional) {
    if (selected.size >= MAX_SLIDES) break
    const used = familyCount.get(mod.family) ?? 0
    if (used >= MAX_PER_FAMILY) continue
    selected.add(mod.id)
    familyCount.set(mod.family, used + 1)
  }

  return NARRATIVE_ORDER.filter((kind) => selected.has(kind)).map((kind) =>
    kind === 'surprise' ? { kind, surpriseId: surpriseId ?? undefined } : { kind },
  )
}
