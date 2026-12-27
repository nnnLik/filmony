import type { CollectionFilmRef, CollectionSummary, UserCollectionProgress } from '../../api/collectionsTypes'
import {
  collectionRemainingCount,
  formatCollectionEtaLabel,
  formatCollectionRemainingLabel,
} from '../../lib/collectionProgressCopy'
import { collectionProgressPercent } from '../../lib/collectionProgress'
import { resolveApiMediaUrl } from '../../lib/resolveApiMediaUrl'

export function collectionPercent(progress: UserCollectionProgress | null | undefined): number | null {
  return collectionProgressPercent(progress)
}

export function collectionNextFilm(previews: CollectionFilmRef[] | undefined): CollectionFilmRef | null {
  if (previews == null || previews.length === 0) {
    return null
  }
  return previews[0] ?? null
}

export function posterThumbSrc(url: string | null | undefined): string | undefined {
  if (url == null || url.trim() === '') {
    return undefined
  }
  const trimmed = url.trim()
  if (trimmed.startsWith('http://') || trimmed.startsWith('https://')) {
    return trimmed
  }
  return resolveApiMediaUrl(trimmed)
}

export function collectionProgressCopy(collection: CollectionSummary): {
  remainingLabel: string | null
  etaLabel: string | null
} {
  const progress = collection.viewer_progress
  const remaining = collectionRemainingCount(progress)
  return {
    remainingLabel: formatCollectionRemainingLabel(progress),
    etaLabel: remaining != null ? formatCollectionEtaLabel(remaining) : null,
  }
}
