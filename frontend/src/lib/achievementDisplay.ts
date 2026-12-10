import type { AchievementItem, RarityTier } from '../api/achievementsTypes'

/** Locked achievements at or above this progress sort into the «скоро откроется» group. */
export const SOON_UNLOCK_PROGRESS_PERCENT = 80

export const RARITY_TIER_LABELS: Record<RarityTier, string> = {
  common: 'Обычная',
  uncommon: 'Необычная',
  rare: 'Редкая',
  epic: 'Эпическая',
  legendary: 'Легендарная',
}

export const RARITY_TIER_CLASSES: Record<RarityTier, string> = {
  common: 'text-(--tgui--hint_color)',
  uncommon: 'text-(--tgui--link_color)',
  rare: 'text-(--tgui--accent_text_color)',
  epic: 'text-(--tgui--destructive_text_color)',
  legendary: 'text-(--tgui--link_color)',
}

export function formatAchievementRarity(item: {
  rarity_percent: number | null
  holders_count: number
}): string {
  if (item.rarity_percent == null) {
    return '—'
  }
  const percent =
    item.rarity_percent >= 0.1
      ? item.rarity_percent.toFixed(1)
      : item.rarity_percent.toFixed(2)
  return `${percent}% · ${item.holders_count}`
}

export function formatAchievementProgress(item: {
  progress_current: number | null
  progress_target: number | null
}): string | null {
  const current = item.progress_current
  const target = item.progress_target
  if (current == null || target == null || target <= 0) {
    return null
  }
  return `${Math.min(current, target)}/${target}`
}

export function isSoonToUnlock(item: AchievementItem): boolean {
  if (item.unlocked) {
    return false
  }
  return (item.progress_percent ?? 0) >= SOON_UNLOCK_PROGRESS_PERCENT
}

/**
 * Unlocked first (newest first), then «скоро откроется» (closest first), then the rest by
 * catalog order.
 */
export function sortedAchievements(items: readonly AchievementItem[]): AchievementItem[] {
  return [...items].sort((a, b) => {
    if (a.unlocked !== b.unlocked) {
      return a.unlocked ? -1 : 1
    }
    if (a.unlocked && b.unlocked) {
      const aTime = a.unlocked_at ?? ''
      const bTime = b.unlocked_at ?? ''
      return bTime.localeCompare(aTime)
    }
    const aSoon = isSoonToUnlock(a)
    const bSoon = isSoonToUnlock(b)
    if (aSoon !== bSoon) {
      return aSoon ? -1 : 1
    }
    if (aSoon && bSoon) {
      return (b.progress_percent ?? 0) - (a.progress_percent ?? 0)
    }
    return a.sort_order - b.sort_order || a.title.localeCompare(b.title, 'ru')
  })
}

export function pinnedSlugsFromAchievements(items: readonly AchievementItem[]): string[] {
  return items
    .filter((item) => item.is_pinned && item.pin_slot_index != null)
    .sort((a, b) => (a.pin_slot_index ?? 0) - (b.pin_slot_index ?? 0))
    .map((item) => item.slug)
}

export function groupAchievementsByFamily(
  items: readonly AchievementItem[],
): Map<string, AchievementItem[]> {
  const grouped = new Map<string, AchievementItem[]>()
  for (const item of items) {
    const key = item.family_slug ?? item.slug
    const bucket = grouped.get(key) ?? []
    bucket.push(item)
    grouped.set(key, bucket)
  }
  for (const bucket of grouped.values()) {
    bucket.sort((a, b) => (a.tier ?? 0) - (b.tier ?? 0))
  }
  return grouped
}
