import { resolveApiUrl } from '../api/client'

const MEDIA_PROXY_PREFIX = '/api/cards/media/'

function stripQueryAndHash(value: string): string {
  const query = value.indexOf('?')
  const hash = value.indexOf('#')
  let end = value.length
  if (query >= 0) end = Math.min(end, query)
  if (hash >= 0) end = Math.min(end, hash)
  return value.slice(0, end)
}

function objectKeyFromCardAudioUrl(url: string): string | null {
  const bare = stripQueryAndHash(url)

  const userMediaMarker = 'user_media/movie_card_audio/'
  const userIdx = bare.indexOf(userMediaMarker)
  if (userIdx >= 0) {
    const key = bare.slice(userIdx)
    if (!key || key.includes('..')) return null
    return key
  }

  const legacySlashMarker = '/card-audio/'
  const legacyIdx = bare.indexOf(legacySlashMarker)
  if (legacyIdx >= 0) {
    const key = bare.slice(legacyIdx + 1)
    if (!key || key.includes('..')) return null
    return key
  }

  const legacyPrefix = 'card-audio/'
  if (bare.startsWith(legacyPrefix)) {
    const key = bare
    if (!key || key.includes('..')) return null
    return key
  }

  return null
}

/** Absolute URL for card vibe audio (API proxy path or absolute). */
export function movieCardAudioSrc(url: string): string {
  const u = url.trim()

  if (u.startsWith(MEDIA_PROXY_PREFIX)) {
    return resolveApiUrl(u)
  }

  const key = objectKeyFromCardAudioUrl(u)
  if (key !== null) {
    return resolveApiUrl(`${MEDIA_PROXY_PREFIX}${key}`)
  }

  if (u.startsWith('http://') || u.startsWith('https://')) {
    return u
  }

  return resolveApiUrl(u.startsWith('/') ? u : `/${u}`)
}
