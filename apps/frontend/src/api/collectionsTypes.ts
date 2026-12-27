import type { FilmAwardBadge } from './profileTypes'

export type CollectionKind = 'evergreen' | 'seasonal' | 'director'

export type UserCollectionProgress = {
  rated_count: number
  total_count: number
  completed_at: string | null
}

export type CollectionFilmRef = {
  film_id: number
  title: string
  year: number | null
  poster_url: string | null
}

export type CollectionNextFilm = CollectionFilmRef & {
  collection_slug: string
  position: number
}

export type CollectionNextFilmsResponse = {
  items: CollectionFilmRef[]
}

export type CollectionSummary = {
  slug: string
  kind: CollectionKind
  director_kinopoisk_id?: number | null
  title: string
  description: string | null
  season_year: number | null
  film_count: number
  content_updated_at: string
  cover_url: string | null
  viewer_progress: UserCollectionProgress | null
  next_films_preview?: CollectionFilmRef[]
}

export type CollectionListResponse = {
  items: CollectionSummary[]
}

export type CollectionFilmItem = {
  film_id: number
  title: string
  year: number | null
  poster_url: string | null
  viewer_has_rated: boolean | null
  viewer_card_id: number | null
  viewer_rating?: number | null
  community_avg_rating?: number | null
  ratings_count?: number
  award_badges?: FilmAwardBadge[]
}

export type CollectionFilmsPage = {
  items: CollectionFilmItem[]
  next_cursor: string | null
  total_count: number
}
