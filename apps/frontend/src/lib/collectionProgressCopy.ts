import type { UserCollectionProgress } from '../api/collectionsTypes'

/** v1 constant for collection ETA copy (films per month). */
export const COLLECTION_ETA_FILMS_PER_MONTH = 7

function ruPlural(count: number, one: string, few: string, many: string): string {
  const abs = Math.abs(count) % 100
  const rem = abs % 10
  if (abs > 10 && abs < 20) {
    return many
  }
  if (rem === 1) {
    return one
  }
  if (rem >= 2 && rem <= 4) {
    return few
  }
  return many
}

export function collectionRemainingCount(
  progress: UserCollectionProgress | null | undefined,
): number | null {
  if (progress == null || progress.total_count <= 0) {
    return null
  }
  return Math.max(0, progress.total_count - progress.rated_count)
}

export function formatCollectionRemainingLabel(
  progress: UserCollectionProgress | null | undefined,
): string | null {
  const remaining = collectionRemainingCount(progress)
  if (remaining == null) {
    return null
  }
  const noun = ruPlural(remaining, 'фильм', 'фильма', 'фильмов')
  return `Осталось ${remaining} ${noun}`
}

export function collectionEtaMonths(remaining: number): number {
  if (remaining <= 0) {
    return 0
  }
  return Math.ceil(remaining / COLLECTION_ETA_FILMS_PER_MONTH)
}

export function formatCollectionEtaLabel(remaining: number): string | null {
  if (remaining <= 0) {
    return null
  }
  const months = collectionEtaMonths(remaining)
  const noun = ruPlural(months, 'месяц', 'месяца', 'месяцев')
  return `≈ ${months} ${noun}`
}
