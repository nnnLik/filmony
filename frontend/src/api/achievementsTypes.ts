export type AchievementKind = 'collection' | 'milestone' | 'marathon'

export type RarityTier = 'common' | 'uncommon' | 'rare' | 'epic' | 'legendary'

export type AchievementUnlockContext = {
  director_kinopoisk_id?: number
  director_name?: string | null
  franchise_key?: string
  franchise_label?: string | null
}

export type AchievementItem = {
  slug: string
  kind: AchievementKind
  family_slug: string | null
  tier: number | null
  title: string
  description: string | null
  icon_key: string | null
  collection_slug: string | null
  target_value: number | null
  progress_current: number | null
  progress_target: number | null
  progress_percent: number | null
  unlocked: boolean
  unlocked_at: string | null
  unlock_context: AchievementUnlockContext | null
  holders_count: number
  eligible_users_count: number
  rarity_percent: number | null
  rarity_tier: RarityTier | null
  rarity_calculated_at: string | null
  is_pinned: boolean
  pin_slot_index: number | null
  sort_order: number
}

export type MyAchievementsListResponse = {
  items: AchievementItem[]
}

export type PinnedAchievement = {
  slug: string
  kind: AchievementKind
  family_slug: string | null
  tier: number | null
  title: string
  description: string | null
  icon_key: string | null
  collection_slug: string | null
  unlocked_at: string
  unlock_context: AchievementUnlockContext | null
  holders_count: number
  eligible_users_count: number
  rarity_percent: number | null
  rarity_tier: RarityTier | null
  rarity_calculated_at: string | null
  slot_index: number
}

export type RarestAchievement = {
  slug: string
  kind: AchievementKind
  family_slug: string | null
  tier: number | null
  title: string
  description: string | null
  icon_key: string | null
  collection_slug: string | null
  unlocked_at: string
  unlock_context: AchievementUnlockContext | null
  holders_count: number
  eligible_users_count: number
  rarity_percent: number | null
  rarity_tier: RarityTier | null
  rarity_calculated_at: string | null
}

export type ComparedAchievement = {
  slug: string
  kind: AchievementKind
  title: string
  description: string | null
  icon_key: string | null
  unlocked_at: string
  unlock_context: AchievementUnlockContext | null
  holders_count: number
  eligible_users_count: number
  rarity_percent: number | null
  rarity_tier: RarityTier | null
}

export type AchievementComparison = {
  shared: ComparedAchievement[]
  only_viewer: ComparedAchievement[]
  only_target: ComparedAchievement[]
}

export type UnlockedAchievement = {
  slug: string
  kind: AchievementKind
  title: string
  description: string | null
  icon_key: string | null
  tier: number | null
  family_slug: string | null
  target_value: number | null
  unlock_context: AchievementUnlockContext | null
}

export type SetAchievementPinsRequest = {
  achievement_slugs: string[]
}

export type ShareAchievementResponse = {
  feed_post_id: number
}
