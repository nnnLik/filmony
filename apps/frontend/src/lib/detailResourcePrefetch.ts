import { getFilmById, getMovieCardById } from '../api/cardApi'
import { getFeedPostById } from '../api/feedPostApi'
import { getMediaNewsById } from '../api/mediaNewsApi'
import type { FeedPostInFeed } from '../api/feedInFeedTypes'
import type { MediaNewsInFeed } from '../api/feedListPageTypes'
import type { Film, MovieCard } from '../api/profileTypes'

const movieCardById = new Map<number, MovieCard>()
const filmById = new Map<number, Film>()
const inflightMovieCard = new Map<number, Promise<MovieCard>>()
const inflightFilm = new Map<number, Promise<Film>>()
const feedPostById = new Map<number, FeedPostInFeed>()
const inflightFeedPost = new Map<number, Promise<FeedPostInFeed>>()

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

export function peekPrefetchedFeedPost(postId: number): FeedPostInFeed | undefined {
  return feedPostById.get(postId)
}

export function storePrefetchedFeedPost(post: FeedPostInFeed): void {
  feedPostById.set(post.id, post)
}

export function prefetchFeedPostDetail(postId: number): void {
  if (postId < 1 || feedPostById.has(postId) || inflightFeedPost.has(postId)) {
    return
  }
  const promise = getFeedPostById(postId)
    .then((post) => {
      feedPostById.set(postId, post)
      return post
    })
    .finally(() => {
      inflightFeedPost.delete(postId)
    })
  inflightFeedPost.set(postId, promise)
  void promise.catch(() => {})
}

const mediaNewsById = new Map<number, MediaNewsInFeed>()
const inflightMediaNews = new Map<number, Promise<MediaNewsInFeed>>()

export function peekPrefetchedMediaNews(clusterId: number): MediaNewsInFeed | undefined {
  return mediaNewsById.get(clusterId)
}

export function storePrefetchedMediaNews(item: MediaNewsInFeed): void {
  mediaNewsById.set(item.id, item)
}

export function prefetchMediaNewsDetail(clusterId: number): void {
  if (clusterId < 1 || mediaNewsById.has(clusterId) || inflightMediaNews.has(clusterId)) {
    return
  }
  const promise = getMediaNewsById(clusterId)
    .then((item) => {
      mediaNewsById.set(clusterId, item)
      return item
    })
    .finally(() => {
      inflightMediaNews.delete(clusterId)
    })
  inflightMediaNews.set(clusterId, promise)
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
