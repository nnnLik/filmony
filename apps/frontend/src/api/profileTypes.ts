import type {
  ReferencedInlineMovieCardSnippet,
  ReferencedMentionSnippet,
} from './inlineReferenceSnippetTypes'
import type {
  PinnedAchievement,
  RarestAchievement,
  UnlockedAchievement,
} from './achievementsTypes'

export type {
  ReferencedInlineMovieCardSnippet,
  ReferencedMentionSnippet,
} from './inlineReferenceSnippetTypes'

export type MyMovieCardTagStatItem = {
  tag: string
  use_count: number
}

export type MyMovieCardTagStatsResponse = {
  items: MyMovieCardTagStatItem[]
}

export type MyProfile = {
  id: string
  telegram_user_id: number
  username: string | null
  first_name: string | null
  last_name: string | null
  photo_url: string | null
  language_code: string | null
  profile_slug: string
  display_name: string | null
  cards_count: number
  favorites_count: number
  watchlist_count: number
  friends_count: number
  followers_count: number
  following_count: number
}

export type PublicProfile = {
  id: string
  profile_slug: string
  username: string | null
  first_name: string | null
  last_name: string | null
  photo_url: string | null
  display_name: string | null
  cards_count: number
  favorites_count: number
  watchlist_count: number
  friends_count: number
  followers_count: number
  following_count: number
  pinned_achievements?: PinnedAchievement[]
  rarest_achievement?: RarestAchievement | null
}

export type SubscriptionListType = 'followers' | 'following' | 'both'
export type SubscriptionRelationType = 'follower' | 'following'

export type SubscriptionListItem = {
  id: string
  profile_slug: string
  username: string | null
  first_name: string | null
  last_name: string | null
  photo_url: string | null
  display_name: string | null
  relation_type: SubscriptionRelationType
}

export type SubscriptionListResponse = {
  items: SubscriptionListItem[]
}

export type MovieCardPage = {
  items: MovieCard[]
  next_cursor: string | null
}

export type WatchlistEntryItem = {
  entry_id: number
  card_id: string
  /** Planned snippet card id when the watchlist entry has a rated-card placeholder. */
  planned_user_card_id?: number | null
  provider: UserCardProvider | 'custom'
  title: string
  poster_url: string | null
  year: number | null
  watch_tag: string
  watch_with_user_id: string | null
  watch_with_user_ids?: string[]
  created_at: string
  film_id: number | null
  film_kinopoisk_id: number | null
  film_genres: string[]
  catalog_item_id: number | null
  external_id: string | null
  /** Legacy Kinopoisk aliases from API */
  film_title?: string
  film_year?: number | null
  film_poster_url?: string | null
}

/** @deprecated Use WatchlistEntryItem */
export type WatchlistFilmItem = WatchlistEntryItem

export type WatchlistEntryPage = {
  items: WatchlistEntryItem[]
  next_cursor: string | null
}

/** @deprecated Use WatchlistEntryPage */
export type WatchlistFilmPage = WatchlistEntryPage

export type WatchlistMembership = {
  in_watchlist: boolean
}

export type WatchlistOverlapPartner = {
  user_id: string
  slug: string
  display_name: string | null
  avatar_url: string | null
}

export type WatchlistOverlapItem = {
  entry_id: number
  title: string
  poster_url: string | null
  card_id: string
  film_id: number | null
  catalog_item_id: number | null
  watch_with_user_ids: string[]
  company: CardCompany
  watch_note: string
  partners: WatchlistOverlapPartner[]
}

export type WatchlistOverlapListResponse = {
  items: WatchlistOverlapItem[]
}

export type PlannedUserCard = {
  user_card_id: number
  company: CardCompany
  category_id: number
  watch_note: string
}

export type WatchTag = 'watch_later'

export type CardCompany = 'alone' | 'partner' | 'friends' | 'family'
export type CardMoodBefore = 'relax' | 'laugh' | 'sad' | 'thrill'
export type CardMoodAfter = 'laughed' | 'cried' | 'enjoyed' | 'tense' | 'wasted_time'

/** Привязка карточки к каталогу / Kinopoisk / RAWG или ручной тайтл без внешнего id. */
export type UserCardProvider = 'kinopoisk' | 'rawg' | 'youtube' | 'no_provider'

/** Полка пользователя из ответов карточек (detail / профиль / лента). */
export type UserCardCategorySnippet = {
  id: number
  name: string
}

export type ReactionActor = {
  id: string
  profile_slug: string
  display_name: string | null
  username: string | null
  first_name: string | null
  last_name: string | null
  photo_url: string | null
}

export type ReactionCountItem = {
  reaction_type_id: number
  count: number
  image_url: string
  asset_key: string
  /** Кто поставил эту реакцию (ограниченный список; при большем `count` есть ещё реакции). */
  reactors: ReactionActor[]
}

export type ReactionSummary = {
  counts: ReactionCountItem[]
  my_reaction_type_ids: number[]
}

export type ReactionCatalogItem = {
  id: number
  image_url: string
  category_slug: string
  asset_key: string
  shortcode: string
}

export type ReactionCatalogTab = {
  category_slug: string
  label: string
  items: ReactionCatalogItem[]
}

export type ReactionGroupedCatalog = {
  tabs: ReactionCatalogTab[]
}

/** Dominant/accent/muted hex colors extracted from a film poster (optional on API payloads). */
export type FilmPaletteFields = {
  palette_dominant?: string | null
  palette_accent?: string | null
  palette_muted?: string | null
}

export type MovieCardCommentAuthor = {
  id: string
  profile_slug: string
  username: string | null
  first_name: string | null
  last_name: string | null
  photo_url: string | null
  display_name: string | null
}

/** Partner on a planned card (`GET /api/cards/:id`, `is_planned`). */
export type PlannedWatchPartner = MovieCardCommentAuthor & {
  has_rated: boolean
  rating: number | null
  rated_user_card_id: number | null
  planned_user_card_id: number | null
}

export type MovieCard = FilmPaletteFields & {
  id: number
  user_id?: string
  /** Приходит в GET /api/cards/:id и в элементах ленты; может отсутствовать в укороченных ответах. */
  card_author?: MovieCardCommentAuthor
  film_id: number | null
  film_kinopoisk_id: number | null
  film_genres: string[]
  film_primary_director_kinopoisk_id?: number | null
  film_primary_director_name?: string | null
  film_franchise_key?: string | null
  film_franchise_label?: string | null
  film_title: string
  film_year: number | null
  /** Kinopoisk: mirrors ``film_year``. RAWG: from ``Game.released``. */
  release_year?: number | null
  /** ISO ``YYYY-MM-DD`` when known (typically RAWG). */
  release_date?: string | null
  film_poster_url: string | null
  /** Связка с каталогом (универсальные карточки). */
  catalog_item_id?: number | null
  provider: UserCardProvider
  /** Внешний id провайдера (например Kinopoisk); для `no_provider` — null. */
  external_id: string | null
  /** Пользовательские поля отображения (приоритетнее legacy `film_*` в UI). */
  display_title: string
  display_cover_url?: string | null
  display_summary?: string | null
  /** Только GET /api/cards/:id (не в ленте). */
  film_short_description?: string | null
  film_description?: string | null
  rating: number
  /** True for watchlist «Позже» snippets without a user rating yet. */
  is_planned?: boolean
  company: CardCompany
  mood_before: CardMoodBefore
  mood_after: CardMoodAfter
  custom_tags: string[]
  /** Заметка о просмотре; в ленте и профиле приходит с бэкенда. */
  watch_note?: string
  /** Полка организации коллекции; может отсутствовать на устаревших кэшах клиента. */
  category?: UserCardCategorySnippet
  reactions?: ReactionSummary
  is_favorite?: boolean
  /** Опциональный аудио-слой (деталка / лента / профиль). */
  audio_url?: string | null
  /** Только GET /api/cards/:id для запланированных карточек. */
  planned_watch_partners?: PlannedWatchPartner[]
  /** Связанная запись watchlist; только GET /api/cards/:id для is_planned. */
  watchlist_entry_id?: number | null
  /** Средняя оценка сообщества по тайтлу (owner paths / detail). */
  community_avg_rating?: number | null
  /** Расхождение с community avg ≥ 4 при ratings_count ≥ 3. */
  is_contrarian?: boolean
  /** Oscar Best Picture nominee/winner badges for the film (feed + card detail). */
  award_badges?: FilmAwardBadge[]
  /** Achievements unlocked by the create/update request that produced this card. */
  newly_unlocked_achievements?: UnlockedAchievement[]
  /** Виртуальная карточка итогов года в библиотеке профиля. */
  year_recap_year?: number | null
  year_recap_pinned?: boolean
}

export type MyUserCardCategory = {
  id: number
  name: string
  created_at: string
}

/** Полки: `GET /api/me/card-categories` и публичный `GET /api/users/:userId/card-categories`. */
export type MyUserCardCategoryListResponse = {
  items: MyUserCardCategory[]
}

/** Query-параметр `mode` для GET /api/cards/feed (legacy) */
export type FeedListMode = 'default' | 'subscriptions_only' | 'subscribers_only'

/** Вкладка ленты: GET /api/feed/global */
export type GlobalFeedKind = 'all' | 'not_seen' | 'news'

/** Источник элемента в ленте (legacy + глобальная лента) */
export type FeedCardSource =
  | 'subscriptions'
  | 'subscribers'
  | 'personal_affinity'
  | 'discovery'
  | 'feed_posts'
  | 'own_cards'
  | 'global'

/** Карточка ленты: данные тайтла и автора из GET /api/cards/feed */
export type FeedMovieCard = MovieCard & {
  kind: 'movie_card'
  user_id: string
  feed_source: FeedCardSource
  card_author: MovieCardCommentAuthor
  comments_count: number
  comments_preview: MovieCardComment[]
}

/** Ответ POST /api/feed-posts */
export type FeedPostPayload = {
  id: number
  user_id: string
  body: string
  image_url: string | null
  referenced_movie_card_id: number | null
  source_comment_id: number | null
  created_at: string
}

export type FollowingRatingEntry = {
  user_id: string
  movie_card_id: number
  profile_slug: string
  username: string | null
  first_name: string | null
  last_name: string | null
  photo_url: string | null
  display_name: string | null
  rating?: number | null
  is_planned?: boolean
}

export type FollowingRatingsResponse = {
  /** Ваша оценка этого тайтла, если открыта чужая карточка и карточка есть у вас. */
  viewer_rating: FollowingRatingEntry | null
  items: FollowingRatingEntry[]
}

export type MovieCardComment = {
  id: number
  movie_card_id: number
  parent_comment_id: number | null
  text: string
  image_url?: string | null
  created_at: string
  replies_count: number
  total_descendants_count: number
  author: MovieCardCommentAuthor
  reactions?: ReactionSummary
  referenced_movie_cards?: ReferencedInlineMovieCardSnippet[]
  referenced_mentions?: ReferencedMentionSnippet[]
}

export type MovieCardCommentPage = {
  items: MovieCardComment[]
  next_cursor: string | null
}

/** Комментарий к текстовому посту ленты (GET/POST `/api/feed-posts/:id/comments`). */
export type FeedPostComment = {
  id: number
  feed_post_id: number
  parent_comment_id: number | null
  text: string
  created_at: string
  replies_count: number
  total_descendants_count: number
  author: MovieCardCommentAuthor
  reactions?: ReactionSummary
  referenced_movie_cards?: ReferencedInlineMovieCardSnippet[]
  referenced_mentions?: ReferencedMentionSnippet[]
}

export type FeedPostCommentPage = {
  items: FeedPostComment[]
  next_cursor: string | null
}

export type MediaNewsComment = {
  id: number
  media_news_id: number
  parent_comment_id: number | null
  text: string
  created_at: string
  replies_count: number
  total_descendants_count: number
  author: MovieCardCommentAuthor
  reactions?: ReactionSummary
  referenced_movie_cards?: ReferencedInlineMovieCardSnippet[]
  referenced_mentions?: ReferencedMentionSnippet[]
}

export type MediaNewsCommentPage = {
  items: MediaNewsComment[]
  next_cursor: string | null
}

export type FilmAwardBadge = {
  kind: 'oscar_best_picture_nominee' | 'oscar_best_picture_winner'
  ceremony_year: number
}

export type FilmRecommendationItem = {
  title: string
  film_id?: number
  in_catalog: boolean
}

export type RatingContrastBiggestGap = {
  film_title: string
  film_id: number | null
  card_id: number
  gap: number
}

export type RatingContrastInsights = {
  avg_delta_kinopoisk: number | null
  avg_delta_imdb: number | null
  biggest_gap: RatingContrastBiggestGap | null
  agreement_percent: number
  contrarian_count: number
  compared_count?: number
}

export type Film = FilmPaletteFields & {
  id: number
  kinopoisk_id: number
  genres: string[]
  primary_director_kinopoisk_id?: number | null
  primary_director_name?: string | null
  franchise_key?: string | null
  franchise_label?: string | null
  title: string
  year: number | null
  poster_url: string | null
  short_description?: string | null
  description?: string | null
  film_length?: number | null
  slogan?: string | null
  rating_kinopoisk?: number | null
  rating_imdb?: number | null
  rating_age_limits?: string | null
  tmdb_recommendations?: FilmRecommendationItem[]
  trailer_youtube_url?: string | null
  watch_providers_ru?: string[]
  /** Present when the API knows the viewer already has a card for this film. */
  my_card_id?: number | null
  award_badges?: FilmAwardBadge[]
}

export type FilmCommunityAuthor = {
  id: string
  profile_slug: string
  username: string | null
  first_name: string | null
  last_name: string | null
  photo_url: string | null
  display_name: string | null
}

export type FilmCommunityCardItem = {
  id: number
  author: FilmCommunityAuthor
  rating: number
  company: CardCompany
  mood_before: CardMoodBefore
  mood_after: CardMoodAfter
  watch_note: string
  custom_tags: string[]
  updated_at: string
  is_favorite: boolean
}

export type FilmCommunityCardsPage = {
  items: FilmCommunityCardItem[]
  next_cursor: string | null
}

export type RatingDistributionItem = {
  rating: number
  count: number
}

export type YearDistributionItem = {
  year: number
  count: number
}

export type ValueDistributionItem = {
  value: string
  count: number
}

export type TagDistributionItem = {
  tag: string
  count: number
}

export type GenreDistributionItem = {
  genre: string
  count: number
}

export type DirectorDistributionItem = {
  kinopoisk_id: number
  name: string
  poster_url?: string | null
  count: number
}

export type ActorDistributionItem = {
  kinopoisk_id: number
  name: string
  poster_url?: string | null
  count: number
}

export type FranchiseDistributionItem = {
  franchise_key: string
  label: string
  count: number
}

/** Срез оценённых карточек по пользовательской полке (GET /stats). */
export type CategoryDistributionItem = {
  category_id: number | null
  name: string
  count: number
}

export type ActivityDistributionItem = {
  date: string
  count: number
}

export type ProfileStatsMovieItem = {
  card_id: number
  film_id: number | null
  film_title: string
  film_year: number | null
  film_poster_url: string | null
  display_title?: string | null
  display_cover_url?: string | null
  rating: number
}

/** Тег с весом для пузырьковой диаграммы вкуса (GET /stats tag_taste). */
export type TagTasteItem = {
  tag: string
  count: number
  average_rating?: number | null
  /** @deprecated use average_rating */
  avg_rating?: number | null
  weight?: number | null
}

/** Краткий инсайт для блока «Обзор» (клиентская проекция). */
export type ProfileInsightItem = {
  key: string
  label: string
  value: string
  hint?: string | null
  /** React Router path when the insight should link to a detail page. */
  to?: string
}

/** Сводка активности и доминирующих паттернов (GET /stats insights). */
export type ProfileInsightsSnapshot = {
  activity_total_180d: number
  dominant_company: string | null
  dominant_mood_after: string | null
  top_tag: string | null
  top_director_kinopoisk_id?: number | null
  top_director_name?: string | null
  top_director_count?: number
  top_actor_kinopoisk_id?: number | null
  top_actor_name?: string | null
  top_actor_count?: number
  top_franchise_key?: string | null
  top_franchise_label?: string | null
  top_franchise_count?: number
}

/** Breakdown of weighted taste match signals (v2). */
export type TasteMatchBreakdown = {
  shared_titles: number
  tag_overlap: number
  rating_agreement: number
  shared_favorites: number
}

/** Пользователь с пересечением вкуса (GET /stats social.taste_peers). */
export type SocialTastePeerItem = {
  id: string
  profile_slug: string
  display_name: string | null
  photo_url: string | null
  similarity_score: number
  shared_films_count: number
  score_v2: number
  breakdown: TasteMatchBreakdown
}

/** Социальные агрегаты профиля (GET /stats social). */
export type ProfileStatsSocial = {
  mutual_subscriptions_count: number
  taste_peers: SocialTastePeerItem[]
}

export type UserMovieCardStats = {
  total_movies: number
  average_rating: number
  rating_distribution: RatingDistributionItem[]
  year_distribution: YearDistributionItem[]
  /** Год с наибольшим числом оценок (GET /stats rated_year_distribution). */
  rated_year_distribution?: YearDistributionItem[]
  category_distribution: CategoryDistributionItem[]
  genre_distribution?: GenreDistributionItem[]
  director_distribution?: DirectorDistributionItem[]
  actor_distribution?: ActorDistributionItem[]
  franchise_distribution?: FranchiseDistributionItem[]
  popular_tags: TagDistributionItem[]
  watch_with_distribution: ValueDistributionItem[]
  mood_after_distribution: ValueDistributionItem[]
  top_movies: ProfileStatsMovieItem[]
  worst_movies: ProfileStatsMovieItem[]
  activity_distribution: ActivityDistributionItem[]
  activity_start: string
  activity_end: string
  /** Расширенный срез тегов для визуализации вкуса; fallback — popular_tags. */
  tag_taste?: TagTasteItem[]
  /** Сводка активности и доминирующих паттернов. */
  insights?: ProfileInsightsSnapshot
  /** Социальные метрики и похожие профили. */
  social?: ProfileStatsSocial
  /** Сравнение оценок пользователя с КП и IMDb. */
  rating_contrast?: RatingContrastInsights
}

export type UserActivityHeatmap = {
  activity_distribution: ActivityDistributionItem[]
  activity_start: string
  activity_end: string
  category_distribution: CategoryDistributionItem[]
}

export type MonthlyRecapTopFilm = {
  card_id: number
  film_id: number | null
  title: string
  poster_url: string | null
  rating: number
}

export type MonthlyRecapStamp = {
  stamp_id: string
  title: string
  unlocked_at: string
}

export type MonthlyRecapMarathon = {
  kind: string
  key: string
  label: string
  unlocked_at: string
}

export type MonthlyRecapDistributionItem = {
  label: string
  count: number
}

export type MonthlyRecapDecadeItem = {
  decade_start: number
  label: string
  count: number
}

export type MonthlyRecapDirectorItem = {
  kinopoisk_id: number
  label: string
  count: number
}

export type MonthlyRecapActorItem = {
  kinopoisk_id: number
  label: string
  count: number
}

export type MonthlyRecapCollectionDeltaItem = {
  collection_slug: string
  title: string
  films_rated_in_period: number
}

export type MonthlyRecapAchievementItem = {
  slug: string
  title: string
  rarity_percent: number | null
}

export type MonthlyRecapFranchiseItem = {
  franchise_key: string
  label: string
  count: number
}

export type MonthlyRecapActivityDay = {
  date: string
  count: number
}

export type MonthlyRecapRatingContrast = {
  compared_count: number
  agreement_percent: number
  avg_delta: number | null
  higher_count: number
  lower_count: number
  source: string
}

/** GET/PATCH `/api/me/taste-duel`. Missing row reads as `enabled: false`. */
export type TasteDuelSetting = {
  enabled: boolean
}

/** Shared title with the largest rating gap on `GET /api/profile/duel/{targetUserID}`. */
export type TasteDuelControversialFilm = {
  title: string
  poster_url: string | null
  my_rating: number
  their_rating: number
  film_id: number | null
  my_card_id: number
  their_card_id: number
}

/** Pairwise taste duel. 403 `{ code: taste_duel_disabled }` has no match fields. */
export type TasteDuelResult = {
  match_percent: number
  shared_films_count: number
  controversial_film: TasteDuelControversialFilm | null
  my_palette: string[]
  their_palette: string[]
}

export type MonthlyRecap = {
  year: number
  month: number
  month_label?: string
  total_rated: number
  average_rating: number
  top_films: MonthlyRecapTopFilm[]
  cover_posters?: string[]
  new_stamps: MonthlyRecapStamp[]
  marathons_unlocked: MonthlyRecapMarathon[]
  peak_activity_date: string | null
  peak_activity_count: number
  genre_of_month: string | null
  genre_of_month_count?: number
  top_director_name?: string | null
  top_director_count?: number
  top_director_kinopoisk_id?: number | null
  top_country?: string | null
  top_country_count?: number
  new_countries_count?: number
  genre_breakdown?: MonthlyRecapDistributionItem[]
  decade_breakdown?: MonthlyRecapDecadeItem[]
  director_breakdown?: MonthlyRecapDirectorItem[]
  franchise_breakdown?: MonthlyRecapFranchiseItem[]
  top_actor_kinopoisk_id?: number | null
  top_actor_name?: string | null
  top_actor_count?: number
  actor_breakdown?: MonthlyRecapActorItem[]
  collection_deltas?: MonthlyRecapCollectionDeltaItem[]
  achievements_unlocked?: MonthlyRecapAchievementItem[]
  streak_current?: number
  streak_best_in_period?: number
  vs_previous_total_rated?: number | null
  vs_previous_average_rating?: number | null
  prev_total_rated?: number | null
  prev_average_rating?: number | null
  rating_contrast?: MonthlyRecapRatingContrast | null
  days_since_previous_rating?: number | null
  is_return_month?: boolean
  is_record_month?: boolean
  dominant_mood_after?: CardMoodAfter | null
  dominant_company?: CardCompany | null
  fun_facts?: string[]
  activity_days?: MonthlyRecapActivityDay[]
  is_hidden?: boolean
  longest_film_title?: string | null
  longest_film_length?: number | null
  longest_film_id?: number | null
  longest_film_poster_url?: string | null
}
