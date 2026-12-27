/**
 * Элементы страницы ленты (`FeedPageItem` / `FeedMovieCardPage`).
 * Вынесено из `profileTypes`, чтобы тот не импортировал `feedInFeedTypes` (цикл модулей).
 */

import type { FeedPostInFeed } from './feedInFeedTypes'
import type { FeedMovieCard, MediaNewsComment, ReactionSummary } from './profileTypes'

/** Новость СМИ в глобальной ленте (`kind: 'media_news'`). */
export type MediaNewsInFeed = {
  kind: 'media_news'
  id: number
  published_at: string
  title: string
  summary: string
  image_url: string | null
  link: string
  source_slug: string
  source_label: string
  film_id?: number | null
  feed_reason_lines?: string[]
  reactions?: ReactionSummary
  comments_count: number
  comments_preview: MediaNewsComment[]
}

export type FeedPageItem = FeedMovieCard | FeedPostInFeed | MediaNewsInFeed

export type FeedMovieCardPage = {
  items: FeedPageItem[]
  next_cursor: string | null
  /** Версия головы глобальной ленты (GET /api/feed/global); для legacy-ленты может быть 0 */
  feed_head_version?: number
}
