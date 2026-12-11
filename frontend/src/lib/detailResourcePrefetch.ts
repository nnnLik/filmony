import { getFilmById, getMovieCardById } from '../api/cardApi'
import type { Film, MovieCard } from '../api/profileTypes'

const movieCardById = new Map<number, MovieCard>()
const filmById = new Map<number, Film>()
const inflightMovieCard = new Map<number, Promise<MovieCard>>()
const inflightFilm = new Map<number, Promise<Film>>()

export function peekPrefetchedMovieCard(cardId: number): MovieCard | undefined {
  return movieCardById.get(cardId)
}

export function peekPrefetchedFilm(filmId: number): Film | undefined {
  return filmById.get(filmId)
}

export function storePrefetchedMovieCard(card: MovieCard): void {
  movieCardById.set(card.id, card)
}

export function storePrefetchedFilm(film: Film): void {
  filmById.set(film.id, film)
}

export function prefetchMovieCardDetail(cardId: number): void {
  if (cardId < 1 || movieCardById.has(cardId) || inflightMovieCard.has(cardId)) {
    return
  }
  const promise = getMovieCardById(cardId)
    .then((card) => {
      movieCardById.set(cardId, card)
      return card
    })
    .finally(() => {
      inflightMovieCard.delete(cardId)
    })
  inflightMovieCard.set(cardId, promise)
  void promise.catch(() => {})
}

export function prefetchFilmDetail(filmId: number): void {
  if (filmId < 1 || filmById.has(filmId) || inflightFilm.has(filmId)) {
    return
  }
  const promise = getFilmById(filmId)
    .then((film) => {
      filmById.set(filmId, film)
      return film
    })
    .finally(() => {
      inflightFilm.delete(filmId)
    })
  inflightFilm.set(filmId, promise)
  void promise.catch(() => {})
}