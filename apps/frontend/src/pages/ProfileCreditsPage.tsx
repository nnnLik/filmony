import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react'
import { Link } from 'react-router'

import type { MovieCard, ProfileStatsMovieItem, UserMovieCardStats } from '../api/profileTypes'
import { useAuthStatus } from '../auth/useAuthStatus'
import { PageHeader } from '../components/layout/PageHeader'
import { AchievementsPanel } from '../components/profile/AchievementsPanel'
import { SocialTastePeers, TastePolarityChart } from '../components/profile/ProfileStatsCharts'
import { ProfileStatsMetricStrip, ProfileStatsSectionCard } from '../components/profile/ProfileStatsSummaryCard'
import { ProfileSurface } from '../components/profile/ProfileSurface'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { COUNT_UP_DURATION_MS, useCountUp } from '../hooks/useCountUp'
import { useMyProfileQuery } from '../hooks/useMyProfileQuery'
import { useUserCardsInfiniteQuery } from '../hooks/useUserCardsInfiniteQuery'
import { useUserMovieCardStatsQuery } from '../hooks/useUserMovieCardStatsQuery'
import { formatFilmsCount } from '../lib/formatRuPlural'
import { profileStatsMoviePrimaryTitle } from '../lib/movieCardDisplay'
import { readMyProfileBundleCache } from '../lib/myProfileBundleCache'
import { DEFAULT_RATED_CARDS_QUERY } from '../lib/ratedCardsListQuery'
import { formatRating } from '../lib/ratingDisplay'

type CrowdFilm = {
  cardId: number
  title: string
  rating: number
  communityAvg: number
  gap: number
}

function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return false
  }
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function formatSignedDelta(value: number): string {
  const rounded = Math.round(value * 10) / 10
  const formatted = Number.isInteger(rounded) ? String(rounded) : rounded.toFixed(1)
  if (rounded > 0) {
    return `+${formatted}`
  }
  return formatted
}

function formatInteger(value: number): string {
  return String(Math.round(value))
}

function hasRatingContrastData(stats: UserMovieCardStats | undefined): boolean {
  const contrast = stats?.rating_contrast
  if (contrast == null) {
    return false
  }
  return (contrast.compared_count ?? 0) > 0
}

function pickCrowdFilms(cards: MovieCard[]): CrowdFilm[] {
  const ranked: CrowdFilm[] = []
  for (const card of cards) {
    if (card.is_planned === true) {
      continue
    }
    const communityAvg = card.community_avg_rating
    if (communityAvg == null || !Number.isFinite(communityAvg) || !Number.isFinite(card.rating)) {
      continue
    }
    ranked.push({
      cardId: card.id,
      title: card.display_title || card.film_title,
      rating: card.rating,
      communityAvg,
      gap: Math.abs(card.rating - communityAvg),
    })
  }
  ranked.sort((a, b) => b.gap - a.gap)
  return ranked.slice(0, 3)
}

function CountUpValue({
  value,
  enabled,
  format,
}: {
  value: number
  enabled: boolean
  format: (n: number) => string
}) {
  const current = useCountUp(value, { enabled })
  return <span className="tabular-nums">{format(current)}</span>
}

function CreditsBlock({
  children,
  reducedMotion,
}: {
  children: (visible: boolean) => ReactNode
  reducedMotion: boolean
}) {
  const ref = useRef<HTMLDivElement | null>(null)
  const [inView, setInView] = useState(false)

  useEffect(() => {
    if (reducedMotion) {
      return
    }
    const el = ref.current
    if (el == null) {
      return
    }
    if (typeof IntersectionObserver === 'undefined') {
      const frame = requestAnimationFrame(() => {
        setInView(true)
      })
      return () => {
        cancelAnimationFrame(frame)
      }
    }
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          setInView(true)
          observer.disconnect()
        }
      },
      { threshold: 0.2 },
    )
    observer.observe(el)
    return () => {
      observer.disconnect()
    }
  }, [reducedMotion])

  const visible = reducedMotion || inView

  return (
    <div
      ref={ref}
      style={{
        transform: visible ? 'translateY(0)' : 'translateY(16px)',
        opacity: visible ? 1 : 0,
        transition: reducedMotion
          ? undefined
          : `transform ${COUNT_UP_DURATION_MS}ms var(--filmony-ease), opacity ${COUNT_UP_DURATION_MS}ms var(--filmony-ease)`,
      }}
    >
      <ProfileSurface as="section">{children(visible)}</ProfileSurface>
    </div>
  )
}

function Statement({ children }: { children: ReactNode }) {
  return <p className="text-[15px] leading-relaxed text-(--tgui--text_color)">{children}</p>
}

function Caption({ children }: { children: ReactNode }) {
  return <p className="mt-1 text-xs leading-relaxed text-(--tgui--hint_color)">{children}</p>
}

function polarityFromStats(stats: UserMovieCardStats): {
  low: number
  mid: number
  high: number
  total: number
  midPct: number
  highPct: number
} {
  const low = (stats.rating_distribution ?? [])
    .filter((item) => item.rating <= 4)
    .reduce((acc, item) => acc + item.count, 0)
  const mid = (stats.rating_distribution ?? [])
    .filter((item) => item.rating >= 5 && item.rating <= 7)
    .reduce((acc, item) => acc + item.count, 0)
  const high = (stats.rating_distribution ?? [])
    .filter((item) => item.rating >= 8)
    .reduce((acc, item) => acc + item.count, 0)
  const total = low + mid + high
  const lowPct = total > 0 ? Math.round((low / total) * 100) : 0
  const midPct = total > 0 ? Math.round((mid / total) * 100) : 0
  const highPct = Math.max(0, 100 - lowPct - midPct)
  return { low, mid, high, total, midPct, highPct }
}

function CreditsMovieRows({ items }: { items: ProfileStatsMovieItem[] }) {
  if (items.length === 0) {
    return <p className="text-sm text-(--tgui--hint_color)">Пока нет данных</p>
  }
  return (
    <ul className="divide-y divide-(--tgui--divider_color) overflow-hidden rounded-xl border border-(--tgui--divider_color) bg-(--tgui--bg_color)">
      {items.map((entry) => (
        <li key={entry.card_id}>
          <Link
            to={`/cards/${entry.card_id}`}
            className="flex items-center justify-between gap-3 px-3 py-2.5 text-sm no-underline"
          >
            <div className="min-w-0">
              <p className="truncate text-(--tgui--text_color)">{profileStatsMoviePrimaryTitle(entry)}</p>
              <p className="text-xs text-(--tgui--hint_color)">{entry.film_year ?? 'Год неизвестен'}</p>
            </div>
            <span className="shrink-0 text-base font-semibold text-(--tgui--link_color) tabular-nums">
              {formatRating(entry.rating)}
            </span>
          </Link>
        </li>
      ))}
    </ul>
  )
}

export function ProfileCreditsPage() {
  const auth = useAuthStatus()
  const reducedMotion = prefersReducedMotion()
  const bundle = useMemo(() => readMyProfileBundleCache(), [])
  const profileQuery = useMyProfileQuery()
  const profile = profileQuery.data ?? bundle?.profile ?? null
  const statsQuery = useUserMovieCardStatsQuery(profile?.id ?? '', null, {
    enabled: profile != null,
  })
  const cardsQuery = useUserCardsInfiniteQuery(profile?.id ?? '', DEFAULT_RATED_CARDS_QUERY, {
    enabled: profile != null,
    initialPage: bundle?.cards ?? undefined,
    initialPageUpdatedAt: bundle?.storedAt,
  })

  const loadedCards = useMemo(() => {
    const pages = cardsQuery.data?.pages
    if (pages == null) {
      return []
    }
    return pages.flatMap((page) => page.items)
  }, [cardsQuery.data])

  const crowdFilms = useMemo(() => pickCrowdFilms(loadedCards), [loadedCards])

  if (auth.kind === 'loading') {
    return <PageLoadingState authPending />
  }

  if (auth.kind === 'error') {
    return <PageErrorState message={auth.message} backLabel="На главную" backHref="/" />
  }

  if (profileQuery.isError && profile == null) {
    return (
      <PageErrorState
        message={profileQuery.error.message || 'Не удалось загрузить профиль'}
        backLabel="К профилю"
        backHref="/profile"
      />
    )
  }

  if (profile == null && profileQuery.isPending) {
    return <PageLoadingState message="Загрузка профиля…" />
  }

  if (profile == null) {
    return (
      <PageErrorState message="Не удалось загрузить профиль" backLabel="К профилю" backHref="/profile" />
    )
  }

  if (statsQuery.isPending && statsQuery.data == null) {
    return <PageLoadingState message="Загрузка титров…" />
  }

  if (statsQuery.isError && statsQuery.data == null) {
    return (
      <PageErrorState
        message={statsQuery.error.message || 'Не удалось загрузить статистику'}
        onRetry={() => {
          void statsQuery.refetch()
        }}
        backLabel="К профилю"
        backHref="/profile"
      />
    )
  }

  const stats = statsQuery.data
  const insights = stats?.insights
  const contrast = stats?.rating_contrast
  const contrastReady = hasRatingContrastData(stats)
  const polarity = stats != null ? polarityFromStats(stats) : null
  const communityMembersCount = stats?.social?.mutual_subscriptions_count ?? 0
  const tastePeers = stats?.social?.taste_peers ?? []

  const showActivity = insights != null && Number.isFinite(insights.activity_total_180d)
  const showDirector =
    insights?.top_director_name != null &&
    insights.top_director_name !== '' &&
    insights.top_director_count != null
  const showActor =
    insights?.top_actor_name != null &&
    insights.top_actor_name !== '' &&
    insights.top_actor_count != null
  const showFranchise =
    insights?.top_franchise_label != null &&
    insights.top_franchise_label !== '' &&
    insights.top_franchise_count != null
  const showDeltaKp = contrastReady && contrast?.avg_delta_kinopoisk != null
  const showDeltaImdb = contrastReady && contrast?.avg_delta_imdb != null
  const showAgreement = contrastReady && contrast != null && Number.isFinite(contrast.agreement_percent)
  const showContrarian = contrastReady && contrast != null && Number.isFinite(contrast.contrarian_count)
  const showCrowd = crowdFilms.length > 0

  const hasAnyBlock =
    showActivity ||
    showDirector ||
    showActor ||
    showFranchise ||
    showDeltaKp ||
    showDeltaImdb ||
    showAgreement ||
    showContrarian ||
    showCrowd

  return (
    <div className="min-h-full">
      <PageHeader title="Титры" />
      <main className="flex flex-col gap-3 px-4 pt-4 pb-8">
        <Link
          to="/profile"
          className="inline-flex min-h-10 items-center text-sm text-(--tgui--link_color) no-underline"
        >
          Профиль
        </Link>

        {showActivity && insights != null ? (
          <CreditsBlock reducedMotion={reducedMotion}>
            {(visible) => (
              <Statement>
                За 6 месяцев:{' '}
                <CountUpValue
                  value={insights.activity_total_180d}
                  enabled={visible}
                  format={formatInteger}
                />{' '}
                завершённых просмотров
              </Statement>
            )}
          </CreditsBlock>
        ) : null}

        {showDirector && insights != null ? (
          <CreditsBlock reducedMotion={reducedMotion}>
            {(visible) => (
              <Statement>
                Любимый режиссёр: {insights.top_director_name},{' '}
                <CountUpValue
                  value={insights.top_director_count ?? 0}
                  enabled={visible}
                  format={formatInteger}
                />{' '}
                {formatFilmsCount(insights.top_director_count ?? 0).replace(/^\d+\s/, '')}
              </Statement>
            )}
          </CreditsBlock>
        ) : null}

        {showActor && insights != null ? (
          <CreditsBlock reducedMotion={reducedMotion}>
            {(visible) => (
              <Statement>
                Любимый актёр: {insights.top_actor_name},{' '}
                <CountUpValue
                  value={insights.top_actor_count ?? 0}
                  enabled={visible}
                  format={formatInteger}
                />{' '}
                {formatFilmsCount(insights.top_actor_count ?? 0).replace(/^\d+\s/, '')}
              </Statement>
            )}
          </CreditsBlock>
        ) : null}

        {showFranchise && insights != null ? (
          <CreditsBlock reducedMotion={reducedMotion}>
            {(visible) => (
              <Statement>
                Любимая серия: {insights.top_franchise_label},{' '}
                <CountUpValue
                  value={insights.top_franchise_count ?? 0}
                  enabled={visible}
                  format={formatInteger}
                />{' '}
                {formatFilmsCount(insights.top_franchise_count ?? 0).replace(/^\d+\s/, '')}
              </Statement>
            )}
          </CreditsBlock>
        ) : null}

        {showDeltaKp && contrast?.avg_delta_kinopoisk != null ? (
          <CreditsBlock reducedMotion={reducedMotion}>
            {(visible) => (
              <>
                <Statement>
                  Средняя дельта с КП:{' '}
                  <CountUpValue
                    value={contrast.avg_delta_kinopoisk ?? 0}
                    enabled={visible}
                    format={formatSignedDelta}
                  />
                </Statement>
                <Caption>Плюс — ваша оценка выше, минус — ниже.</Caption>
              </>
            )}
          </CreditsBlock>
        ) : null}

        {showDeltaImdb && contrast?.avg_delta_imdb != null ? (
          <CreditsBlock reducedMotion={reducedMotion}>
            {(visible) => (
              <>
                <Statement>
                  Средняя дельта с IMDb:{' '}
                  <CountUpValue
                    value={contrast.avg_delta_imdb ?? 0}
                    enabled={visible}
                    format={formatSignedDelta}
                  />
                </Statement>
                <Caption>Плюс — ваша оценка выше, минус — ниже.</Caption>
              </>
            )}
          </CreditsBlock>
        ) : null}

        {showAgreement && contrast != null ? (
          <CreditsBlock reducedMotion={reducedMotion}>
            {(visible) => (
              <Statement>
                Совпадение с агрегаторами:{' '}
                <CountUpValue
                  value={contrast.agreement_percent}
                  enabled={visible}
                  format={formatInteger}
                />
                %
              </Statement>
            )}
          </CreditsBlock>
        ) : null}

        {showContrarian && contrast != null ? (
          <CreditsBlock reducedMotion={reducedMotion}>
            {(visible) => (
              <>
                <Statement>
                  Контр-культура:{' '}
                  <CountUpValue
                    value={contrast.contrarian_count}
                    enabled={visible}
                    format={formatInteger}
                  />
                </Statement>
                <Caption>оценок с разрывом ≥4</Caption>
              </>
            )}
          </CreditsBlock>
        ) : null}

        {showCrowd ? (
          <CreditsBlock reducedMotion={reducedMotion}>
            {(visible) => (
              <>
                <Statement>Ты против толпы</Statement>
                <ul className="mt-3 flex list-none flex-col gap-3 p-0">
                  {crowdFilms.map((film) => (
                    <li key={film.cardId}>
                      <Link
                        to={`/cards/${film.cardId}`}
                        className="block text-sm font-medium text-(--tgui--link_color) no-underline"
                      >
                        {film.title}
                      </Link>
                      <p className="mt-0.5 text-xs text-(--tgui--hint_color)">
                        Ваша оценка:{' '}
                        <CountUpValue value={film.rating} enabled={visible} format={formatRating} />
                        {' · '}
                        Средняя Filmony:{' '}
                        <CountUpValue
                          value={film.communityAvg}
                          enabled={visible}
                          format={formatRating}
                        />
                      </p>
                    </li>
                  ))}
                </ul>
              </>
            )}
          </CreditsBlock>
        ) : null}

        {!hasAnyBlock ? (
          <ProfileSurface as="section">
            <p className="text-sm text-(--tgui--hint_color)">Пока недостаточно данных для титров.</p>
          </ProfileSurface>
        ) : null}

        {stats != null ? (
          <>
            <ProfileSurface as="section">
              <ProfileStatsMetricStrip
                metrics={[
                  { label: 'Карточек', value: String(stats.total_movies) },
                  { label: 'Средний балл', value: formatRating(stats.average_rating) },
                ]}
              />
            </ProfileSurface>

            {contrastReady && contrast != null ? (
              <ProfileStatsSectionCard title="Оценки vs КП и IMDb">
                <div className="grid gap-2 sm:grid-cols-2">
                  {contrast.avg_delta_kinopoisk != null ? (
                    <div className="rounded-xl border border-(--tgui--divider_color) bg-(--tgui--bg_color) px-3 py-2">
                      <p className="text-[10px] text-(--tgui--hint_color)">Средняя дельта КП</p>
                      <p className="text-lg font-semibold tabular-nums">
                        {formatSignedDelta(contrast.avg_delta_kinopoisk)}
                      </p>
                    </div>
                  ) : null}
                  {contrast.avg_delta_imdb != null ? (
                    <div className="rounded-xl border border-(--tgui--divider_color) bg-(--tgui--bg_color) px-3 py-2">
                      <p className="text-[10px] text-(--tgui--hint_color)">Средняя дельта IMDb</p>
                      <p className="text-lg font-semibold tabular-nums">
                        {formatSignedDelta(contrast.avg_delta_imdb)}
                      </p>
                    </div>
                  ) : null}
                  <div className="rounded-xl border border-(--tgui--divider_color) bg-(--tgui--bg_color) px-3 py-2">
                    <p className="text-[10px] text-(--tgui--hint_color)">Совпадение с агрегаторами</p>
                    <p className="text-lg font-semibold tabular-nums">
                      {Math.round(contrast.agreement_percent)}%
                    </p>
                  </div>
                  <div className="rounded-xl border border-(--tgui--divider_color) bg-(--tgui--bg_color) px-3 py-2">
                    <p className="text-[10px] text-(--tgui--hint_color)">Контр-культ</p>
                    <p className="text-lg font-semibold tabular-nums">{contrast.contrarian_count}</p>
                  </div>
                  {contrast.biggest_gap != null ? (
                    <div className="rounded-xl border border-(--tgui--divider_color) bg-(--tgui--bg_color) px-3 py-2 sm:col-span-2">
                      <p className="text-[10px] text-(--tgui--hint_color)">Самый большой разрыв</p>
                      {contrast.biggest_gap.film_id != null && contrast.biggest_gap.film_id > 0 ? (
                        <Link
                          to={`/films/${contrast.biggest_gap.film_id}`}
                          className="mt-0.5 block truncate text-sm font-medium text-(--tgui--link_color) no-underline"
                        >
                          {contrast.biggest_gap.film_title}
                        </Link>
                      ) : contrast.biggest_gap.card_id > 0 ? (
                        <Link
                          to={`/cards/${contrast.biggest_gap.card_id}`}
                          className="mt-0.5 block truncate text-sm font-medium text-(--tgui--link_color) no-underline"
                        >
                          {contrast.biggest_gap.film_title}
                        </Link>
                      ) : (
                        <p className="mt-0.5 truncate text-sm font-medium">{contrast.biggest_gap.film_title}</p>
                      )}
                      <p className="mt-0.5 text-xs text-(--tgui--hint_color) tabular-nums">
                        Δ {formatSignedDelta(contrast.biggest_gap.gap)}
                      </p>
                    </div>
                  ) : null}
                </div>
              </ProfileStatsSectionCard>
            ) : null}

            <ProfileStatsSectionCard title="Полярность оценок">
              {polarity != null && polarity.total > 0 ? (
                <TastePolarityChart sentiment={polarity} />
              ) : (
                <p className="text-sm text-(--tgui--hint_color)">Пока нет данных</p>
              )}
            </ProfileStatsSectionCard>

            <ProfileStatsSectionCard title="Топ по оценке">
              <CreditsMovieRows items={stats.top_movies ?? []} />
            </ProfileStatsSectionCard>

            <ProfileStatsSectionCard title="Самые низкие оценки">
              <CreditsMovieRows items={stats.worst_movies ?? []} />
            </ProfileStatsSectionCard>

            <ProfileStatsSectionCard title="Сообщество">
              <div className="rounded-xl border border-(--tgui--divider_color) bg-(--tgui--bg_color) px-3 py-2">
                <p className="text-[10px] text-(--tgui--hint_color)">Других участников Filmony</p>
                <p className="text-lg font-semibold tabular-nums">{communityMembersCount}</p>
              </div>
            </ProfileStatsSectionCard>

            <ProfileStatsSectionCard title="Похожие профили">
              <SocialTastePeers peers={tastePeers} />
            </ProfileStatsSectionCard>
          </>
        ) : null}

        <AchievementsPanel />
      </main>
    </div>
  )
}
