import type { MovieCardCommentAuthor } from '../api/profileTypes'

/** Минимальный набор полей для человекочитаемой подписи автора (карточки, комментарии, посты ленты). */
export type AuthorDisplayNameFields = {
  display_name: string | null
  username: string | null
  first_name: string | null
  last_name: string | null
}

export function fallbackCommentAuthor(userId: string): MovieCardCommentAuthor {
  const id = userId.trim()
  return {
    id: id !== '' ? id : 'unknown',
    profile_slug: '',
    username: null,
    first_name: null,
    last_name: null,
    photo_url: null,
    display_name: null,
  }
}

/** Лента/кэш иногда отдают элементы без вложенного `author` / `card_author`. */
export function resolveCommentAuthor(
  author: MovieCardCommentAuthor | null | undefined,
  fallbackUserId: string,
): MovieCardCommentAuthor {
  if (author == null || typeof author !== 'object') {
    return fallbackCommentAuthor(fallbackUserId)
  }
  const id = typeof author.id === 'string' ? author.id.trim() : ''
  if (id === '') {
    return fallbackCommentAuthor(fallbackUserId)
  }
  return author
}

export function displayNameFromAuthorFields(a: AuthorDisplayNameFields | null | undefined): string {
  if (a == null) {
    return 'Автор'
  }
  if (a.display_name && a.display_name.trim() !== '') {
    return a.display_name
  }
  if (a.username && a.username.trim() !== '') {
    return `@${a.username}`
  }
  const full = [a.first_name, a.last_name].filter(Boolean).join(' ').trim()
  return full === '' ? 'Автор' : full
}
