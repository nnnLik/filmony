import type { CollectionKind, CollectionSummary } from '../api/collectionsTypes'
import { copy } from './copy/ru'

export type CollectionsCatalogSource = 'letterboxd' | 'oscars' | 'directors'

export const COLLECTIONS_CATALOG_SOURCES: CollectionsCatalogSource[] = [
  'letterboxd',
  'oscars',
  'directors',
]

export const COLLECTIONS_CATALOG_SOURCE_PARAM = 'source'

export function collectionsCatalogSourceLabel(source: CollectionsCatalogSource): string {
  if (source === 'letterboxd') {
    return 'Letterboxd'
  }
  if (source === 'oscars') {
    return 'Оскары'
  }
  return 'Режиссёры'
}

export function collectionKindForCatalogSource(
  source: CollectionsCatalogSource,
): CollectionKind {
  if (source === 'letterboxd') {
    return 'evergreen'
  }
  if (source === 'oscars') {
    return 'seasonal'
  }
  return 'director'
}

export function collectionsCatalogEmptyMessage(source: CollectionsCatalogSource): string {
  if (source === 'letterboxd') {
    return copy.collections.emptyLetterboxd
  }
  if (source === 'oscars') {
    return copy.collections.emptyOscars
  }
  return copy.collections.emptyDirectors
}

export function collectionsCatalogSubtitle(source: CollectionsCatalogSource): string {
  if (source === 'letterboxd') {
    return 'Списки с Letterboxd — оценивай и закрывай.'
  }
  if (source === 'oscars') {
    return '«Оскар» за лучший фильм по годам — оценивай и закрывай.'
  }
  return 'Краткая биография и фильмы режиссёра — отмечай, что уже посмотрел и оценил.'
}

function isCollectionsCatalogSource(value: string): value is CollectionsCatalogSource {
  return (
    value === 'letterboxd' || value === 'oscars' || value === 'directors'
  )
}

export function collectionsCatalogSourceFromSearchParams(
  searchParams: URLSearchParams,
): CollectionsCatalogSource {
  const raw = searchParams.get(COLLECTIONS_CATALOG_SOURCE_PARAM)
  if (raw != null && isCollectionsCatalogSource(raw)) {
    return raw
  }
  return 'letterboxd'
}

export function applyCollectionsCatalogSourceToSearchParams(
  searchParams: URLSearchParams,
  source: CollectionsCatalogSource,
): URLSearchParams {
  const next = new URLSearchParams(searchParams)
  if (source === 'letterboxd') {
    next.delete(COLLECTIONS_CATALOG_SOURCE_PARAM)
  } else {
    next.set(COLLECTIONS_CATALOG_SOURCE_PARAM, source)
  }
  return next
}

export function collectionsIndexBackHref(collection: CollectionSummary): string {
  const directorId = collection.director_kinopoisk_id
  if (
    collection.kind === 'director' ||
    (directorId != null && directorId > 0) ||
    collection.slug.startsWith('director-')
  ) {
    return '/collections?source=directors'
  }
  if (collection.kind === 'seasonal') {
    return '/collections?source=oscars'
  }
  return '/collections?source=letterboxd'
}
