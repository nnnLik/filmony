export type YearRecapFilmItem = {
  card_id: number
  film_id: number | null
  catalog_item_id: number | null
  title: string
  poster_url: string | null
  rating: number
  year: number | null
}

export type YearRecapDistributionItem = {
  label: string
  count: number
}

export type YearRecapDecadeItem = {
  decade_start: number
  label: string
  count: number
}

export type YearRecapPersonItem = {
  kinopoisk_id: number
  label: string
  count: number
  poster_url?: string | null
}

export type YearRecapFranchiseItem = {
  franchise_key: string
  label: string
  count: number
}

export type YearRecapMonthBar = {
  month: number
  count: number
}

export type YearRecapActivity = {
  cards_year: number
  ratings_year: number
  comments_year: number
  reactions_year: number
  posts_year: number
  coview_year: number
  quiz_sessions_year: number
  active_months: number
  monthly_bars: YearRecapMonthBar[]
  peak_month: number | null
  max_day_cards: number
  burst_days: number
  backfill_share: number
  night_share: number
  weekend_share: number
  longest_streak: number
}

export type YearRecapArchive = {
  total_cards: number
  film_cards: number
  game_cards: number
  youtube_cards: number
  manual_cards: number
  archive_min_year: number | null
  archive_max_year: number | null
  decade_count: number
  country_count: number
  oldest_film: YearRecapFilmItem | null
  newest_film: YearRecapFilmItem | null
}

export type YearRecapTaste = {
  genre_breakdown: YearRecapDistributionItem[]
  decade_breakdown: YearRecapDecadeItem[]
  country_breakdown: YearRecapDistributionItem[]
  tag_breakdown: YearRecapDistributionItem[]
  mood_breakdown: YearRecapDistributionItem[]
  company_breakdown: YearRecapDistributionItem[]
}

export type YearRecapPeople = {
  director_breakdown: YearRecapPersonItem[]
  actor_breakdown: YearRecapPersonItem[]
  franchise_breakdown: YearRecapFranchiseItem[]
}

export type YearRecapContrast = {
  avg_user_rating: number
  avg_kinopoisk: number | null
  avg_imdb: number | null
  delta_kinopoisk: number | null
  delta_imdb: number | null
  most_underrated: YearRecapFilmItem | null
  most_overrated: YearRecapFilmItem | null
}

export type YearRecapTop = {
  top_films_year: YearRecapFilmItem[]
  top_films_all_time: YearRecapFilmItem[]
  top_games: YearRecapFilmItem[]
  top_youtube: YearRecapFilmItem[]
}

export type YearRecapFirsts = {
  first_card_ever: YearRecapFilmItem | null
  first_card_year: YearRecapFilmItem | null
  first_rating_10: YearRecapFilmItem | null
  first_rating_1: YearRecapFilmItem | null
  first_country: string | null
  first_director: string | null
  first_game: YearRecapFilmItem | null
  first_youtube: YearRecapFilmItem | null
}

export type YearRecapAchievements = {
  marathons: Array<Record<string, unknown>>
  collections: Array<Record<string, unknown>>
  achievements: Array<Record<string, unknown>>
  stamps: Array<Record<string, unknown>>
  rarest_achievement: Record<string, unknown> | null
}

export type YearRecapSocial = {
  taste_match_top: Array<Record<string, unknown>>
  quiz_knowledge: number | null
  controversy: Record<string, unknown> | null
  top_companion: string | null
}

export type YearRecapCommunity = {
  most_added_film_year: Record<string, unknown> | null
  highest_rated_film_year: Record<string, unknown> | null
  community_avg_rating: number | null
  percentiles: Record<string, number>
}

export type YearRecapArchetype = {
  id: string
  title: string
  description: string
  matched_features: Record<string, unknown>
}

export type YearRecapTheme = {
  accent: string
  accent_secondary: string
  texture: string
  icon: string
}

export type YearRecapSoundtrack = {
  id: string
  url: string
  title: string
  mood: string
}

export type YearRecapSlide = {
  kind: string
  eyebrow: string
  big_value: string
  headline: string
  twist: string
  data: Record<string, unknown>
}

export type YearRecapPayload = {
  user_id: string
  year: number
  is_final: boolean
  generated_at: string
  payload_version: number
  features: Record<string, unknown>
  activity: YearRecapActivity
  archive: YearRecapArchive
  taste: YearRecapTaste
  people: YearRecapPeople
  contrast: YearRecapContrast
  top: YearRecapTop
  firsts: YearRecapFirsts
  achievements: YearRecapAchievements
  social: YearRecapSocial
  community: YearRecapCommunity
  archetype: YearRecapArchetype
  theme: YearRecapTheme
  soundtrack: YearRecapSoundtrack
  slides: YearRecapSlide[]
}

export type YearRecapResponse = {
  year: number
  is_final: boolean
  is_hidden: boolean
  payload: YearRecapPayload
}

export type YearRecapVisibilityResponse = {
  year: number
  is_hidden: boolean
}

export type YearRecapBanner = {
  year: number
  archetype_title: string
  top_film_title: string | null
  top_film_rating: number | null
  is_final: boolean
}

export type YearRecapBannerListResponse = {
  items: YearRecapBanner[]
}

export type DeveloperMode = {
  is_developer: boolean
  enabled: boolean
}

export type FeatureFlagsResponse = {
  flags: Record<string, boolean>
  developer_mode: boolean
}
