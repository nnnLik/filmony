import type { CatalogFilmsPeriod, CatalogFilmsSort } from '../api/catalogApi'

export type CatalogSearchTab = 'cards' | 'people'

export type CatalogSearchFiltersState = {
  tab: CatalogSearchTab
  sort: CatalogFilmsSort
  period: CatalogFilmsPeriod
  q: string
  minFollowingRating: number | null
  inViewerCollections: boolean
}

export const DEFAULT_CATALOG_SEARCH_FILTERS: CatalogSearchFiltersState = {
  tab: 'cards',
  sort: 'popularity',
  period: 'all_time',
  q: '',
  minFollowingRating: null,
  inViewerCollections: false,
}

const SORT_VALUES: CatalogFilmsSort[] = ['popularity', 'avg_rating']
const PERIOD_VALUES: CatalogFilmsPeriod[] = ['all_time', 'month']

function parseSort(raw: string | null): CatalogFilmsSort {
  if (raw != null && SORT_VALUES.includes(raw as CatalogFilmsSort)) {
    return raw as CatalogFilmsSort
  }
  return DEFAULT_CATALOG_SEARCH_FILTERS.sort
}

function parsePeriod(raw: string | null): CatalogFilmsPeriod {
  if (raw != null && PERIOD_VALUES.includes(raw as CatalogFilmsPeriod)) {
    return raw as CatalogFilmsPeriod
  }
  return DEFAULT_CATALOG_SEARCH_FILTERS.period
}

function parseMinFollowingRating(raw: string | null): number | null {
  if (raw == null || raw === '') {
    return null
  }
  const n = Number.parseInt(raw, 10)
  return Number.isFinite(n) && n > 0 ? n : null
}

export function parseCatalogSearchFilters(searchParams: URLSearchParams): CatalogSearchFiltersState {
  const tabRaw = searchParams.get('tab')
  const tab: CatalogSearchTab = tabRaw === 'people' ? 'people' : 'cards'
  return {
    tab,
    sort: parseSort(searchParams.get('sort')),
    period: parsePeriod(searchParams.get('period')),
    q: searchParams.get('q')?.trim() ?? '',
    minFollowingRating: parseMinFollowingRating(searchParams.get('min_following_rating')),
    inViewerCollections: searchParams.get('in_viewer_collections') === '1',
  }
}

export function applyCatalogSearchFiltersToSearchParams(
  searchParams: URLSearchParams,
  state: CatalogSearchFiltersState,
): URLSearchParams {
  const next = new URLSearchParams(searchParams)

  if (state.tab === 'people') {
    next.set('tab', 'people')
  } else {
    next.delete('tab')
  }

  if (state.sort !== DEFAULT_CATALOG_SEARCH_FILTERS.sort) {
    next.set('sort', state.sort)
  } else {
    next.delete('sort')
  }

  if (state.period !== DEFAULT_CATALOG_SEARCH_FILTERS.period) {
    next.set('period', state.period)
  } else {
    next.delete('period')
  }

  const q = state.q.trim()
  if (q !== '') {
    next.set('q', q)
  } else {
    next.delete('q')
  }

  if (state.minFollowingRating != null && state.minFollowingRating > 0) {
    next.set('min_following_rating', String(state.minFollowingRating))
  } else {
    next.delete('min_following_rating')
  }

  if (state.inViewerCollections) {
    next.set('in_viewer_collections', '1')
  } else {
    next.delete('in_viewer_collections')
  }

  return next
}

export function serializeCatalogSearchFilters(state: CatalogSearchFiltersState): string {
  const params = applyCatalogSearchFiltersToSearchParams(new URLSearchParams(), state)
  return params.toString()
}
