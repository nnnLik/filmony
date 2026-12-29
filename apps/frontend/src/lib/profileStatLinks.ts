import {
  PROFILE_MOVIES_SEGMENT_PARAM,
  type ProfileMoviesSegment,
} from './profileMoviesSegment'

export const PROFILE_RATED_CARDS_PANEL_ID = 'profile-rated-cards-panel'
export const PROFILE_FAVORITE_STRIP_ID = 'profile-favorite-strip'

export type ProfileStatLinkTarget = {
  pathname: string
  search: string
  hash?: string
}

function profileMoviesSearch(segment: ProfileMoviesSegment): string {
  const params = new URLSearchParams()
  if (segment === 'watchlist' || segment === 'all') {
    params.set(PROFILE_MOVIES_SEGMENT_PARAM, segment)
  }
  const qs = params.toString()
  return qs === '' ? '' : `?${qs}`
}

export function ownProfileRatedStatTarget(): ProfileStatLinkTarget {
  return {
    pathname: '/profile',
    search: profileMoviesSearch('rated'),
    hash: PROFILE_RATED_CARDS_PANEL_ID,
  }
}

export function ownProfileWatchlistStatTarget(): ProfileStatLinkTarget {
  return {
    pathname: '/profile',
    search: profileMoviesSearch('watchlist'),
  }
}

export function publicProfileRatedStatTarget(userId: string): ProfileStatLinkTarget {
  const id = userId.trim()
  return {
    pathname: `/u/${encodeURIComponent(id)}`,
    search: profileMoviesSearch('rated'),
    hash: PROFILE_RATED_CARDS_PANEL_ID,
  }
}

export function publicProfileWatchlistStatTarget(userId: string): ProfileStatLinkTarget {
  const id = userId.trim()
  return {
    pathname: `/u/${encodeURIComponent(id)}`,
    search: profileMoviesSearch('watchlist'),
  }
}

export function profileStatLinkTo(location: ProfileStatLinkTarget): string {
  const hash = location.hash != null && location.hash !== '' ? `#${location.hash}` : ''
  return `${location.pathname}${location.search}${hash}`
}
