import type { FollowingRatingEntry } from '../api/profileTypes'
import { displayNameFromProfile, profileInitials } from './profileDisplay'

export type FollowingRatingRow = FollowingRatingEntry & {
  is_viewer?: boolean
}

export function followingRowShowsPlannedLabel(row: FollowingRatingRow): boolean {
  return row.is_planned === true || row.rating == null || row.rating < 1
}

export type BuildFollowingRatingDisplayRowsOptions = {
  /** When false, omit viewer row from the friends list (e.g. on your own card). Default true. */
  includeViewerInList?: boolean
}

export function buildFollowingRatingDisplayRows(
  viewerRating: FollowingRatingRow | null | undefined,
  items: FollowingRatingRow[],
  options?: BuildFollowingRatingDisplayRowsOptions,
): FollowingRatingRow[] {
  const includeViewer = options?.includeViewerInList !== false
  const rows: FollowingRatingRow[] = []
  if (includeViewer && viewerRating != null) {
    rows.push({ ...viewerRating, is_viewer: true })
  }
  for (const row of items) {
    rows.push({ ...row, is_viewer: false })
  }
  return rows
}

function followingRowToProfileFields(row: FollowingRatingRow) {
  return {
    display_name: row.display_name,
    first_name: row.first_name,
    last_name: row.last_name,
    username: row.username,
  }
}

export function followingRowDisplayName(row: FollowingRatingRow): string {
  if (row.is_viewer) return 'Вы'
  return displayNameFromProfile(followingRowToProfileFields(row))
}

export function followingRowInitials(row: FollowingRatingRow): string {
  if (row.is_viewer) return 'В'
  const profile = followingRowToProfileFields(row)
  return profileInitials({
    display_name: profile.display_name,
    first_name: profile.first_name,
    username: profile.username,
  })
}

function followingRowNumericRating(row: FollowingRatingRow): number | null {
  if (followingRowShowsPlannedLabel(row) || row.rating == null || row.rating < 1) {
    return null
  }
  return row.rating
}

/** Arithmetic mean of friends' ratings (excludes viewer and planned rows). */
export function friendsAverageRating(rows: FollowingRatingRow[]): number | null {
  const values = rows
    .filter((row) => !row.is_viewer)
    .map((row) => followingRowNumericRating(row))
    .filter((rating): rating is number => rating != null)
  if (values.length === 0) {
    return null
  }
  const sum = values.reduce((acc, rating) => acc + rating, 0)
  return sum / values.length
}

export function ratingDelta(
  viewerRating: number | null | undefined,
  friendsAvg: number | null,
): number | null {
  if (viewerRating == null || viewerRating < 1 || friendsAvg == null) {
    return null
  }
  return viewerRating - friendsAvg
}

export function formatFriendsAverageRating(avg: number): string {
  return Number.isInteger(avg) ? String(avg) : avg.toFixed(1)
}

export function formatRatingDelta(delta: number): string {
  const rounded = Math.round(delta * 10) / 10
  const sign = rounded > 0 ? '+' : ''
  return `${sign}${Number.isInteger(rounded) ? String(rounded) : rounded.toFixed(1)}`
}
