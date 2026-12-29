export const COLLECTION_MILESTONE_THRESHOLDS = [25, 50, 75, 100] as const

export type CollectionMilestoneThreshold = (typeof COLLECTION_MILESTONE_THRESHOLDS)[number]

/** Returns thresholds newly crossed between prev and next percent; mutates crossedSet for session tracking. */
export function getNewlyCrossedMilestones(
  prevPercent: number,
  nextPercent: number,
  crossedSet: Set<number>,
): CollectionMilestoneThreshold[] {
  const prev = Math.min(100, Math.max(0, prevPercent))
  const next = Math.min(100, Math.max(0, nextPercent))
  const newly: CollectionMilestoneThreshold[] = []
  for (const threshold of COLLECTION_MILESTONE_THRESHOLDS) {
    if (prev < threshold && next >= threshold && !crossedSet.has(threshold)) {
      crossedSet.add(threshold)
      newly.push(threshold)
    }
  }
  return newly
}

/** Cinema seat label from 1-based position in the collection list. */
export function collectionHighlightPosition1Based(
  films: readonly { viewer_has_rated: boolean | null }[],
): number {
  const idx = films.findIndex((f) => f.viewer_has_rated !== true)
  return (idx >= 0 ? idx : Math.max(0, films.length - 1)) + 1
}

export function ticketSeatCode(position1Based: number): string {
  const pos = Math.max(1, Math.floor(position1Based))
  const row = Math.ceil(pos / 12)
  const seat = ((pos - 1) % 12) + 1
  return `Ряд ${row}, место ${seat}`
}
