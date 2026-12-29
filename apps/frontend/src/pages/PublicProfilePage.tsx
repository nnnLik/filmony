import { Button, Section } from '@telegram-apps/telegram-ui'
import { useQuery, useQueryClient, type InfiniteData } from '@tanstack/react-query'
import { useCallback, useDeferredValue, useMemo, useState } from 'react'
import { useLocation, useNavigate, useParams } from 'react-router'

import { ApiError, formatApiDetail } from '../api/client'
import { getPublicProfileById, getUserLatestMonthlyRecap } from '../api/profileApi'
import type { MonthlyRecap, MovieCardPage, PublicProfile } from '../api/profileTypes'
import { ratedCardsQueryKey } from '../lib/ratedCardsListQuery'
import { useAuthStatus } from '../auth/useAuthStatus'
import { readAccessToken } from '../lib/filmonySession'
import { useRatingStreaksOfUsers } from '../hooks/useRatingStreaksOfUsers'
import { useRatedCardsQueryFromUrl } from '../hooks/useRatedCardsQueryFromUrl'
import { useMyProfileQuery } from '../hooks/useMyProfileQuery'
import { useProfileMoviesContent } from '../hooks/useProfileMoviesContent'
import { ProfileHeader } from '../components/profile/ProfileHeader'
import { ProfileCompactMetrics } from '../components/profile/ProfileCompactMetrics'
import { PROFILE_FAVORITE_STRIP_ID } from '../lib/profileStatLinks'
import { ProfileMainTabs, type ProfileMainTab } from '../components/profile/ProfileMainTabs'
import { ProfileMoviesSegmentToggle } from '../components/profile/ProfileMoviesSegmentToggle'
import { ProfileRatedPanel } from '../components/profile/ProfileRatedPanel'
import { ProfileStatsTab } from '../components/profile/ProfileStatsTab'
import { ProfileActivityHeatmapSection } from '../components/profile/ProfileActivityHeatmapSection'
import { PublicProfilePinnedAchievements } from '../components/profile/PublicProfilePinnedAchievements'
import { RarestAchievementCard } from '../components/profile/RarestAchievementCard'
import { ProfileWatchlistPanel } from '../components/profile/ProfileWatchlistPanel'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import type { ProfileMoviesSegment } from '../lib/profileMoviesSegment'
import { readFilmPalette } from '../lib/filmPalette'
import {
  userCardsQueryKey,
  userPublicProfileQueryKey,
} from '../lib/profileQueryKeys'
import { useProfileYearRecapScroll } from '../hooks/useProfileYearRecapScroll'
import { usePullToRefresh } from '../hooks/usePullToRefresh'
import { useNativeBackButton } from '../lib/telegram/nativeControls'
export function PublicProfilePage() {
  const { userId } = useParams<{ userId?: string }>()
  const resolvedUserId = useMemo(() => decodeURIComponent(userId ?? ''), [userId])
  const auth = useAuthStatus()
  const navigate = useNavigate()
  const location = useLocation()
  const queryClient = useQueryClient()

  const [mainTab, setMainTab] = useState<ProfileMainTab>('movies')
  const [moviesSegment, setMoviesSegment] = useState<ProfileMoviesSegment>('rated')
  const [ratedQuery, setRatedQuery] = useRatedCardsQueryFromUrl()
  const deferredRatedQuery = useDeferredValue(ratedQuery)
  const ratedQueryKey = useMemo(
    () => ratedCardsQueryKey(deferredRatedQuery),
    [deferredRatedQuery],
  )

  const myProfileQuery = useMyProfileQuery()
  const myUserId = myProfileQuery.data?.id ?? null

  const profileQuery = useQuery<PublicProfile, Error>({
    queryKey: userPublicProfileQueryKey(resolvedUserId),
    queryFn: () => getPublicProfileById(resolvedUserId),
    enabled:
      resolvedUserId !== '' &&
      (auth.kind === 'ready' || (auth.kind === 'loading' && readAccessToken() != null)),
    staleTime: 2 * 60_000,
  })

  const profile = profileQuery.data ?? null

  const publicMonthlyRecapQuery = useQuery<MonthlyRecap | null, Error>({
    queryKey: ['user', resolvedUserId, 'monthly-recap-latest'],
    queryFn: async () => {
      try {
        return await getUserLatestMonthlyRecap(resolvedUserId)
      } catch {
        return null
      }
    },
    enabled: resolvedUserId !== '',
    staleTime: 5 * 60_000,
    retry: false,
  })

  const publicMonthlyRecapEntry = useMemo(() => {
    const recap = publicMonthlyRecapQuery.data
    if (recap == null || recap.total_rated <= 0) return null
    return recap
  }, [publicMonthlyRecapQuery.data])

  const ensureRecapCardInView = useCallback(() => {
    setMainTab('movies')
    setMoviesSegment('rated')
  }, [])
  useProfileYearRecapScroll({
    onBeforeScroll: ensureRecapCardInView,
  })
  const yearRecapGridLead = null


  const error =
    profileQuery.error instanceof ApiError
      ? formatApiDetail(profileQuery.error.detail)
      : profileQuery.error != null
        ? profileQuery.error.message
        : null

  const authReady = auth.kind === 'ready'

  const {
    cardsQuery,
    watchlistQuery,
    cards,
    watchlist,
    favoriteStripItems,
    cardsError,
    ratedCardsLoading,
    watchlistError,
    canLoadMoreCards,
    canLoadMoreWatchlist,
    ratedCardsLoadMoreRef,
    watchlistLoadMoreRef,
  } = useProfileMoviesContent({
    profileUserId: profile?.id ?? '',
    authReady,
    mainTab,
    moviesSegment,
    ratedQuery,
    favoritesCount: profile?.favorites_count ?? 0,
    eagerWatchlist: true,
  })

  const profileHeaderAccentColor = useMemo(() => {
    return readFilmPalette(favoriteStripItems[0])?.accent ?? null
  }, [favoriteStripItems])

  const handleFavoriteToggled = useCallback(
    (cardId: number, nextFavorite: boolean) => {
      if (profile == null) {
        return
      }
      queryClient.setQueryData<InfiniteData<MovieCardPage, string | null>>(
        userCardsQueryKey(profile.id, ratedQueryKey),
        (prev) => {
          if (prev == null) {
            return prev
          }
          return {
            ...prev,
            pages: prev.pages.map((page) => ({
              ...page,
              items: page.items.map((c) =>
                c.id === cardId ? { ...c, is_favorite: nextFavorite } : c,
              ),
            })),
          }
        },
      )
      queryClient.setQueryData<PublicProfile>(
        userPublicProfileQueryKey(resolvedUserId),
        (prev) => {
          if (prev == null) {
            return prev
          }
          return {
            ...prev,
            favorites_count: Math.max(0, prev.favorites_count + (nextFavorite ? 1 : -1)),
          }
        },
      )
    },
    [profile, queryClient, ratedQueryKey, resolvedUserId],
  )

  const drillToRatedCards = useCallback(() => {
    setMainTab('movies')
    setMoviesSegment('rated')
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        document.getElementById('profile-rated-cards-panel')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
      })
    })
  }, [])

  const drillToWatchlist = useCallback(() => {
    setMainTab('movies')
    setMoviesSegment('watchlist')
  }, [])

  const drillToRatedSegment = useCallback(() => {
    setMainTab('movies')
    setMoviesSegment('rated')
  }, [])

  const drillToFavorites = useCallback(() => {
    setRatedQuery((prev) => ({ ...prev, favoritesOnly: true, sort: 'recent' }))
    drillToRatedSegment()
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        document.getElementById(PROFILE_FAVORITE_STRIP_ID)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
      })
    })
  }, [drillToRatedSegment, setRatedQuery])

  const handleHeatmapDaySelect = useCallback(
    (isoDate: string) => {
      setRatedQuery((prev) => ({ ...prev, completedOn: isoDate, categoryId: '', sort: 'recent' }))
      drillToRatedCards()
    },
    [drillToRatedCards, setRatedQuery],
  )

  const handleNavigateBack = useCallback(() => {
    if (location.key === 'default') {
      void navigate('/')
      return
    }
    void navigate(-1)
  }, [location.key, navigate])

  useNativeBackButton(handleNavigateBack)

  const handlePullRefresh = useCallback(async () => {
    await Promise.all([profileQuery.refetch(), cardsQuery.refetch()])
  }, [cardsQuery, profileQuery])

  const { setPullTarget, pullDistance, refreshing } = usePullToRefresh({
    onRefresh: handlePullRefresh,
    disabled: resolvedUserId === '',
  })

  const streakUserIds = useMemo(() => {
    if (profile == null) return []
    return [profile.id]
  }, [profile])
  const { streakByUserId } = useRatingStreaksOfUsers(streakUserIds, {
    enabled: streakUserIds.length > 0,
  })
  if (auth.kind === 'error') {
    return (
      <PageErrorState
        message={auth.message}
        backLabel="На главную"
        backHref="/"
      />
    )
  }

  if (resolvedUserId === '') {
    return <PageErrorState message="Не указан пользователь." backLabel="К профилю" backHref="/profile" />
  }

  if (error != null) {
    return <PageErrorState message={error} backLabel="К профилю" backHref="/profile" />
  }

  if (profile == null && profileQuery.isPending) {
    return <PageLoadingState message="Загрузка профиля…" />
  }

  if (profile == null) {
    return <PageErrorState message="Не удалось загрузить профиль." backLabel="К профилю" backHref="/profile" />
  }

  const isOwnPublicProfile = myUserId != null && myUserId === profile.id

  return (
    <div
      ref={setPullTarget}
      className="min-h-dvh bg-(--tgui--bg_color) pb-6 text-(--tgui--text_color)"
    >
      {pullDistance > 0 || refreshing ? (
        <p className="pointer-events-none sticky top-12 z-10 py-1 text-center text-xs text-(--tgui--hint_color)">
          {refreshing ? 'Обновляем…' : 'Потяните, чтобы обновить'}
        </p>
      ) : null}
      <header className="sticky top-0 z-20 flex items-center gap-2 border-b border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--bg_color)_88%,transparent)] p-2 backdrop-blur-md">
        <button
          type="button"
          onClick={handleNavigateBack}
          className="filmony-in-app-back flex min-h-10 min-w-10 items-center justify-center rounded-lg text-lg text-(--tgui--link_color)"
          aria-label="Назад"
        >
          ←
        </button>
        <span className="truncate text-sm font-medium text-(--tgui--hint_color)">Профиль</span>
      </header>

      <div className="mx-auto max-w-md px-4 pt-4">
        <ProfileHeader
          profile={profile}
          subtitle=""
          streakByUserId={streakByUserId}
          accentColor={profileHeaderAccentColor}
          className="mb-3"
        />

        <ProfileCompactMetrics
          className="mb-3"
          cards_count={profile.cards_count}
          watchlist_count={profile.watchlist_count}
          favorites_count={profile.favorites_count}
          onRatedClick={drillToRatedSegment}
          onWatchlistClick={drillToWatchlist}
          onFavoritesClick={drillToFavorites}
        />

        {myUserId !== profile.id ? (
          <Button
            stretched
            className="mb-4"
            onClick={() => {
              void navigate(`/profile/duel/${encodeURIComponent(profile.id)}`)
            }}
          >
            Сравнить
          </Button>
        ) : null}

        <RarestAchievementCard item={profile.rarest_achievement ?? null} className="mb-4" />

        {publicMonthlyRecapEntry != null ? (
          <button
            type="button"
            className="mb-4 w-full rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) px-4 py-3 text-left"
            onClick={() =>
              void navigate(
                `/u/${encodeURIComponent(profile.id)}/recap/${publicMonthlyRecapEntry.year}/${publicMonthlyRecapEntry.month}`,
              )
            }
          >
            <p className="text-[11px] text-(--tgui--hint_color)">Итоги месяца</p>
            <p className="text-sm font-semibold">
              {publicMonthlyRecapEntry.month_label ??
                `${publicMonthlyRecapEntry.month}.${publicMonthlyRecapEntry.year}`}
            </p>
          </button>
        ) : null}

        <PublicProfilePinnedAchievements
          items={profile.pinned_achievements ?? []}
          className="mb-4"
        />

        <ProfileActivityHeatmapSection
          userId={profile.id}
          onDaySelect={handleHeatmapDaySelect}
          className="mb-4"
        />

        <ProfileMainTabs value={mainTab} onChange={setMainTab} className="mb-4" />

        {mainTab === 'movies' ? (
          <div id="profile-rated-cards-panel">
            <Section header="Карточки">
              <ProfileMoviesSegmentToggle
                value={moviesSegment}
                onChange={setMoviesSegment}
                className="mx-4 mb-3"
              />

              {moviesSegment === 'rated' ? (
                <ProfileRatedPanel
                  profileUserId={profile.id}
                  viewerUserId={myUserId}
                  ratedQuery={ratedQuery}
                  onRatedQueryChange={setRatedQuery}
                  enableCategoryFilter
                  favoriteStripItems={favoriteStripItems}
                  cards={cards}
                  loading={ratedCardsLoading}
                  error={cardsError}
                  canLoadMore={canLoadMoreCards}
                  isFetchingNextPage={cardsQuery.isFetchingNextPage}
                  loadMoreRef={ratedCardsLoadMoreRef}
                  onRetry={() => {
                    void cardsQuery.refetch()
                  }}
                  emptyUserId={myUserId}
                  emptyFallback="Пока нет карточек."
                  filteredEmptyFallback="Нет карточек с такими фильтрами."
                  gridLead={yearRecapGridLead}
                  showFavoriteToggle={isOwnPublicProfile}
                  onFavoriteToggled={isOwnPublicProfile ? handleFavoriteToggled : undefined}
                  filtersClassName="mx-4"
                  gridClassName="px-3 pb-3"
                  errorClassName="filmony-text-panel mx-4 my-2 text-sm text-(--tgui--destructive_text_color)"
                  refreshingClassName="filmony-text-panel mx-4 my-2 text-center text-xs text-(--tgui--hint_color)"
                  emptyClassName="mx-4 my-4"
                  loadMoreClassName="px-3 pb-3 pt-1"
                />
              ) : (
                <ProfileWatchlistPanel
                  watchlist={watchlist}
                  error={watchlistError}
                  canLoadMore={canLoadMoreWatchlist}
                  isFetchingNextPage={watchlistQuery.isFetchingNextPage}
                  loadMoreRef={watchlistLoadMoreRef}
                  errorClassName="filmony-text-panel mx-4 my-2 text-sm text-(--tgui--destructive_text_color)"
                  gridClassName="px-3 pb-3"
                  loadMoreClassName="px-3 pb-3 pt-1"
                />
              )}
            </Section>
          </div>
        ) : null}

        {mainTab === 'stats' ? (
          <ProfileStatsTab
            userId={profile.id}
            cardsQuery={ratedQuery}
            onCardsQueryChange={setRatedQuery}
            onDrillToRatedCards={drillToRatedCards}
          />
        ) : null}

      </div>
    </div>
  )
}
