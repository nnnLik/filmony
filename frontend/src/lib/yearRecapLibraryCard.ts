import type { MovieCard } from '../api/profileTypes'

export function isYearRecapLibraryCard(card: MovieCard): boolean {
  return card.year_recap_year != null && card.year_recap_year >= 2000
}

export function yearRecapLibraryCardHref(
  card: MovieCard,
  options: { profileUserId: string; viewerUserId: string | null },
): string {
  const year = card.year_recap_year
  if (year == null) return `/cards/${card.id}`
  const isOwn = options.viewerUserId != null && options.viewerUserId === options.profileUserId
  if (isOwn) return `/me/year/${year}`
  return `/u/${encodeURIComponent(options.profileUserId)}/year/${year}`
}