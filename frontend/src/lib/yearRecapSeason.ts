/** Calendar year the current recap campaign labels (e.g. «20 / 26» → 2026). */
export const YEAR_RECAP_CAMPAIGN_YEAR = 2026

const SEASON_END_MONTH = 0
const SEASON_END_DAY = 15

export function yearRecapSeasonEnd(recapYear: number): Date {
  return new Date(recapYear + 1, SEASON_END_MONTH, SEASON_END_DAY, 23, 59, 59, 999)
}

/** Profile grid card and feed intro stay up until mid-January after the recap year. */
export function isYearRecapSeasonActive(recapYear: number, now = new Date()): boolean {
  return now.getTime() <= yearRecapSeasonEnd(recapYear).getTime()
}

export function yearRecapFeedIntroStorageKey(recapYear: number): string {
  return `year_recap_feed_intro_seen_${recapYear}`
}

export function readYearRecapFeedIntroSeen(recapYear: number): boolean {
  try {
    return localStorage.getItem(yearRecapFeedIntroStorageKey(recapYear)) === '1'
  } catch {
    return false
  }
}

export function writeYearRecapFeedIntroSeen(recapYear: number): void {
  try {
    localStorage.setItem(yearRecapFeedIntroStorageKey(recapYear), '1')
  } catch {
    // storage may be unavailable
  }
}

export const PROFILE_YEAR_RECAP_CARD_ID = 'profile-year-recap-card'