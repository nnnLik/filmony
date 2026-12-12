const PREFIX = 'year_recap_deck_index:v1:'

export function yearRecapDeckStorageKey(userKey: string, year: number): string {
  return `${PREFIX}${userKey}:${year}`
}

export function readYearRecapDeckIndex(
  userKey: string,
  year: number,
  slideCount: number,
): number {
  if (slideCount <= 0) return 0
  try {
    const raw = sessionStorage.getItem(yearRecapDeckStorageKey(userKey, year))
    if (raw == null) return 0
    const parsed = Number.parseInt(raw, 10)
    if (!Number.isInteger(parsed)) return 0
    return Math.max(0, Math.min(slideCount - 1, parsed))
  } catch {
    return 0
  }
}

export function writeYearRecapDeckIndex(userKey: string, year: number, index: number): void {
  try {
    sessionStorage.setItem(yearRecapDeckStorageKey(userKey, year), String(index))
  } catch {
    // storage may be unavailable
  }
}

export function clearYearRecapDeckIndex(userKey: string, year: number): void {
  try {
    sessionStorage.removeItem(yearRecapDeckStorageKey(userKey, year))
  } catch {
    // storage may be unavailable
  }
}