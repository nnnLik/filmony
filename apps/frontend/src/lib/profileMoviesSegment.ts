export type ProfileMoviesSegment = 'all' | 'rated' | 'watchlist'

export const PROFILE_MOVIES_SEGMENT_PARAM = 'movies'

export function profileMoviesSegmentFromSearchParams(
  searchParams: URLSearchParams,
): ProfileMoviesSegment {
  const raw = searchParams.get(PROFILE_MOVIES_SEGMENT_PARAM)
  if (raw === 'watchlist') {
    return 'watchlist'
  }
  if (raw === 'all') {
    return 'all'
  }
  return 'rated'
}

export function applyProfileMoviesSegmentToSearchParams(
  searchParams: URLSearchParams,
  segment: ProfileMoviesSegment,
): URLSearchParams {
  const next = new URLSearchParams(searchParams)
  if (segment === 'watchlist' || segment === 'all') {
    next.set(PROFILE_MOVIES_SEGMENT_PARAM, segment)
  } else {
    next.delete(PROFILE_MOVIES_SEGMENT_PARAM)
  }
  return next
}

export function profileMoviesSegmentLoadsRated(segment: ProfileMoviesSegment): boolean {
  return segment === 'rated' || segment === 'all'
}

export function profileMoviesSegmentLoadsWatchlist(segment: ProfileMoviesSegment): boolean {
  return segment === 'watchlist' || segment === 'all'
}
