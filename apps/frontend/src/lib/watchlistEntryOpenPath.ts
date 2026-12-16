import type { WatchlistEntryItem } from '../api/profileTypes'

import { filmRateCardPath } from './filmRateCardPath'

/**
 * Where to go when the user taps a film already listed on the profile «Позже» tab.
 * Must not open `/watchlist/new` (that flow is for adding anew, not for rating after watching).
 */
export function watchlistEntryOpenPath(item: WatchlistEntryItem): string | null {
  const plannedId =
    item.planned_user_card_id != null && item.planned_user_card_id > 0
      ? item.planned_user_card_id
      : null

  if (plannedId != null) {
    return `/cards/${plannedId}`
  }

  if (item.film_id != null && item.film_id > 0) {
    return filmRateCardPath(item.film_id)
  }

  if (item.catalog_item_id != null && item.catalog_item_id > 0) {
    return `/cards/new?catalogItemId=${encodeURIComponent(String(item.catalog_item_id))}`
  }

  return null
}