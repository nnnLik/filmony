import { apiJson } from './client'
import type {
  CollectionFilmsPage,
  CollectionListResponse,
  CollectionNextFilm,
  CollectionNextFilmsResponse,
  CollectionSummary,
} from './collectionsTypes'

export async function listCollections(
  params: { kind?: 'evergreen' | 'seasonal' | 'director'; includePreviews?: boolean } = {},
): Promise<CollectionListResponse> {
  const q = new URLSearchParams()
  if (params.kind != null) {
    q.set('kind', params.kind)
  }
  if (params.includePreviews === true) {
    q.set('include_previews', '1')
  }
  const suffix = q.toString() ? `?${q.toString()}` : ''
  return apiJson<CollectionListResponse>(`/api/collections${suffix}`)
}

/** Active collections that include this film (`GET /api/films/{filmId}/collections`). */
export async function getFilmCollections(filmId: number): Promise<CollectionListResponse> {
  return apiJson<CollectionListResponse>(`/api/films/${encodeURIComponent(String(filmId))}/collections`)
}

export async function getCollectionBySlug(slug: string): Promise<CollectionSummary> {
  return apiJson<CollectionSummary>(`/api/collections/${encodeURIComponent(slug.trim())}`)
}

export async function getCollectionFilmsPage(
  slug: string,
  params: { cursor?: string | null; limit?: number } = {},
): Promise<CollectionFilmsPage> {
  const q = new URLSearchParams()
  if (params.cursor != null && params.cursor !== '') {
    q.set('cursor', params.cursor)
  }
  if (params.limit != null) {
    q.set('limit', String(params.limit))
  }
  const suffix = q.toString() ? `?${q.toString()}` : ''
  return apiJson<CollectionFilmsPage>(
    `/api/collections/${encodeURIComponent(slug.trim())}/films${suffix}`,
  )
}

/** @deprecated Prefer getCollectionFilmsPage */
export const listCollectionFilmsPage = getCollectionFilmsPage

export async function getCollectionNextFilm(slug: string): Promise<CollectionNextFilm> {
  return apiJson<CollectionNextFilm>(
    `/api/collections/${encodeURIComponent(slug.trim())}/next-film`,
  )
}

export async function getCollectionNextFilms(
  slug: string,
  params: { limit?: number } = {},
): Promise<CollectionNextFilmsResponse> {
  const q = new URLSearchParams()
  if (params.limit != null) {
    q.set('limit', String(params.limit))
  }
  const suffix = q.toString() ? `?${q.toString()}` : ''
  return apiJson<CollectionNextFilmsResponse>(
    `/api/collections/${encodeURIComponent(slug.trim())}/next-films${suffix}`,
  )
}
