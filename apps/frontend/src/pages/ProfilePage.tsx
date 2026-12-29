import { Button, IconButton } from '@telegram-apps/telegram-ui'
import { useQueryClient, type InfiniteData } from '@tanstack/react-query'
import { Download, Settings } from 'lucide-react'
import { useCallback, useDeferredValue, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router'

import { ApiError, formatApiDetail } from '../api/client'
import { postExportMyCardsCsv } from '../api/profileApi'
import type { MovieCardPage, MyProfile } from '../api/profileTypes'
import { useAuthStatus } from '../auth/useAuthStatus'
import { ProfileActivityHeatmapSection } from '../components/profile/ProfileActivityHeatmapSection'
import { ProfilePassport } from '../components/profile/ProfilePassport'
import { ProfileRecapTile } from '../components/profile/ProfileRecapTile'
import { TastePrint } from '../components/profile/TastePrint'
import { PROFILE_FAVORITE_STRIP_ID } from '../lib/profileStatLinks'
import { ProfileLibraryToolbar } from '../components/profile/ProfileLibraryToolbar'
import { ProfileMainTabs, type ProfileMainTab } from '../components/profile/ProfileMainTabs'
import { ProfileRatedPanel } from '../components/profile/ProfileRatedPanel'
import { ProfileStatsTab } from '../components/profile/ProfileStatsTab'
import { ProfileWatchlistPanel } from '../components/profile/ProfileWatchlistPanel'
import { PageHeader } from '../components/layout/PageHeader'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { useCollapsedHeader } from '../hooks/useCollapsedHeader'
import { copy } from '../lib/copy/ru'
import { useRatingStreaksOfUsers } from '../hooks/useRatingStreaksOfUsers'
import { useMyProfileQuery } from '../hooks/useMyProfileQuery'
import { useMyLatestMonthlyRecapQuery } from '../hooks/useMyLatestMonthlyRecapQuery'
import { useProfileMoviesContent } from '../hooks/useProfileMoviesContent'
import { useProfilePalette } from '../hooks/useProfilePalette'
import { useUserMovieCardStatsQuery } from '../hooks/useUserMovieCardStatsQuery'
import { readMyProfileBundleCache, writeMyProfileBundleCache } from '../lib/myProfileBundleCache'
import {
  isDefaultRatedCardsQuery,
  ratedCardsQueryKey,
} from '../lib/ratedCardsListQuery'
import {
  isTelegramChatUnavailableDetail,
  notificationFailureMessage,
  openTelegramDeepLink,
  telegramBotOpenUrl,
} from '../lib/telegramNotificationError'
import { useGamification } from '../hooks/useGamification'
import { useProfileYearRecapScroll } from '../hooks/useProfileYearRecapScroll'
import { useProfileMoviesSegmentFromUrl } from '../hooks/useProfileMoviesSegmentFromUrl'
import {
  profileMoviesSegmentLoadsRated,
  profileMoviesSegmentLoadsWatchlist,
} from '../lib/profileMoviesSegment'
import { useRatedCardsQueryFromUrl } from '../hooks/useRatedCardsQueryFromUrl'
import { computeShelfPhysicsFromCards } from '../lib/gamification/shelfPhysicsFallback'
import { displayNameFromProfile, profileInitials } from '../lib/profileDisplay'
import { myProfileQueryKey, userCardsQueryKey } from '../lib/profileQueryKeys'
import { scheduleDeferredPepeDancingPrewarm } from '../lib/pepeGif'
import { userPhotoSrc } from '../lib/userPhotoSrc'
import { usePullToRefresh } from '../hooks/usePullToRefresh'
import { useNativeBackButton } from '../lib/telegram/nativeControls'
import './ProfilePage.css'

export function ProfilePage() {
  useNativeBackButton(undefined, false)
  const auth = useAuthStatus()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const initialBundle = useMemo(() => readMyProfileBundleCache(), [])

  const [mainTab, setMainTab] = useState<ProfileMainTab>('movies')
  const [moviesSegment, setMoviesSegment] = useProfileMoviesSegmentFromUrl()
  const [exportBusy, setExportBusy] = useState(false)
  const [exportOk, setExportOk] = useState<string | null>(null)
  const [exportTelegramErr, setExportTelegramErr] = useState<{
    message: string
    botUsername: string | null
  } | null>(null)
  const [exportGenericErr, setExportGenericErr] = useState<string | null>(null)
  const [recapDismissedKey, setRecapDismissedKey] = useState<string | null>(null)
  const [ratedQuery, setRatedQuery] = useRatedCardsQueryFromUrl()
  const deferredRatedQuery = useDeferredValue(ratedQuery)
  const ratedQueryKey = useMemo(
    () => ratedCardsQueryKey(deferredRatedQuery),
    [deferredRatedQuery],
  )

  const collapsed = useCollapsedHeader()
  const profileQuery = useMyProfileQuery()
  const profile = profileQuery.data ?? initialBundle?.profile ?? null

  const ensureRecapCardInView = useCallback(() => {
    setMainTab('movies')
    setMoviesSegment('rated')
  }, [setMoviesSegment])
  useProfileYearRecapScroll({
    onBeforeScroll: ensureRecapCardInView,
  })
  const yearRecapGridLead = null
  const loadError =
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
    watchlistLoading,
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
    initialCardsPage:
      isDefaultRatedCardsQuery(ratedQuery) && initialBundle?.cards != null
        ? initialBundle.cards
        : undefined,
    initialCardsPageUpdatedAt: initialBundle?.storedAt,
  })

  const profilePalette = useProfilePalette(favoriteStripItems)
  const movieCardStatsQuery = useUserMovieCardStatsQuery(profile?.id ?? '', null)
  const genreWeights = useMemo(() => {
    const rows = movieCardStatsQuery.data?.genre_distribution
    if (rows == null) {
      return {}
    }
    const weights: Record<string, number> = {}
    for (const row of rows) {
      weights[row.genre] = row.count
    }
    return weights
  }, [movieCardStatsQuery.data?.genre_distribution])

  const recapQuery = useMyLatestMonthlyRecapQuery()
  const recapBanner = useMemo(() => {
    const recap = recapQuery.data
    if (recap == null || recap.total_rated <= 0) {
      return null
    }
    const key = `recap_dismissed_${recap.year}_${recap.month}`
    if (localStorage.getItem(key) === '1' || recapDismissedKey === key) {
      return null
    }
    return recap
  }, [recapQuery.data, recapDismissedKey])

  const streakUserIds = useMemo(() => {
    if (profile == null) return []
    return [profile.id]
  }, [profile])
  const { streakByUserId } = useRatingStreaksOfUsers(streakUserIds, {
    enabled: streakUserIds.length > 0,
  })
  const gamificationQuery = useGamification({
    enabled:
      authReady &&
      profile != null &&
      mainTab === 'movies' &&
      profileMoviesSegmentLoadsRated(moviesSegment) &&
      (cards?.items.length ?? 0) > 0,
  })

  const shelfPhysicsMode = useMemo(() => {
    if (gamificationQuery.data?.shelf_physics.mode != null) {
      return gamificationQuery.data.shelf_physics.mode
    }
    const items = cards?.items
    if (items != null && items.length > 0 && isDefaultRatedCardsQuery(ratedQuery)) {
      return computeShelfPhysicsFromCards(items).mode
    }
    return 'neutral' as const
  }, [gamificationQuery.data, cards, ratedQuery])

  useEffect(() => {
    scheduleDeferredPepeDancingPrewarm()
  }, [])

  useEffect(() => {
    if (profile == null || cardsQuery.data == null || !isDefaultRatedCardsQuery(ratedQuery)) {
      return
    }
    writeMyProfileBundleCache(profile, cards)
  }, [profile, cardsQuery.data, ratedQuery, cards])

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
      queryClient.setQueryData<MyProfile>(myProfileQueryKey(), (prev) => {
        if (prev == null) {
          return prev
        }
        return {
          ...prev,
          favorites_count: Math.max(0, prev.favorites_count + (nextFavorite ? 1 : -1)),
        }
      })
    },
    [profile, queryClient, ratedQueryKey],
  )

  async function runExportCardsCsv() {
    setExportBusy(true)
    setExportOk(null)
    setExportTelegramErr(null)
    setExportGenericErr(null)
    try {
      await postExportMyCardsCsv()
      setExportOk('Файл с карточками отправлен в Telegram — откройте чат с ботом Filmony.')
    } catch (e) {
      if (e instanceof ApiError) {
        if (isTelegramChatUnavailableDetail(e.detail)) {
          setExportTelegramErr({
            message: e.detail.message,
            botUsername: e.detail.bot_username ?? null,
          })
        } else {
          setExportGenericErr(notificationFailureMessage(e.detail))
        }
      } else {
        setExportGenericErr(e instanceof Error ? e.message : 'Не удалось выгрузить')
      }
    } finally {
      setExportBusy(false)
    }
  }

  const drillToRatedCards = useCallback(() => {
    setMainTab('movies')
    setMoviesSegment('rated')
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        document.getElementById('profile-rated-cards-panel')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
      })
    })
  }, [setMoviesSegment])

  const handleHeatmapDaySelect = useCallback(
    (isoDate: string) => {
      setRatedQuery((prev) => ({ ...prev, completedOn: isoDate, categoryId: '', sort: 'recent' }))
      drillToRatedCards()
    },
    [drillToRatedCards, setRatedQuery],
  )

  const drillToWatchlist = useCallback(() => {
    setMainTab('movies')
    setMoviesSegment('watchlist')
  }, [setMoviesSegment])

  const drillToRatedSegment = useCallback(() => {
    setMainTab('movies')
    setMoviesSegment('rated')
  }, [setMoviesSegment])

  const drillToFavorites = useCallback(() => {
    setRatedQuery((prev) => ({ ...prev, favoritesOnly: true, sort: 'recent' }))
    drillToRatedSegment()
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        document.getElementById(PROFILE_FAVORITE_STRIP_ID)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
      })
    })
  }, [drillToRatedSegment, setRatedQuery])

  const handlePullRefresh = useCallback(async () => {
    await Promise.all([profileQuery.refetch(), cardsQuery.refetch()])
  }, [cardsQuery, profileQuery])

  const { setPullTarget, pullDistance, refreshing } = usePullToRefresh({
    onRefresh: handlePullRefresh,
  })

  if (auth.kind === 'error') {
    return <PageErrorState message={auth.message} backLabel="На главную" backHref="/" />
  }

  if (loadError != null) {
    return <PageErrorState message={loadError} backLabel="На главную" backHref="/" />
  }

  if (profile == null && profileQuery.isPending) {
    return <PageLoadingState message={copy.loading.profile} />
  }

  if (profile == null) {
    return <PageErrorState message="Не удалось загрузить профиль" backLabel="На главную" backHref="/" />
  }

  const displayName = displayNameFromProfile(profile)
  const miniAvatarSrc = userPhotoSrc(profile.photo_url)

  return (
    <div className="min-h-full">
      <PageHeader
        title="Профиль"
        pepeClassName="profile-page__title-pepe"
        subtitle={
          <div
            className="flex min-w-0 items-center gap-2 overflow-hidden"
            style={{
              maxHeight: collapsed ? 40 : 0,
              marginTop: collapsed ? 0 : -12,
              opacity: collapsed ? 1 : 0,
              transform: collapsed ? 'translateY(0)' : 'translateY(-6px)',
              transition:
                'opacity var(--filmony-duration-base), transform var(--filmony-duration-base)',
              pointerEvents: collapsed ? 'auto' : 'none',
            }}
            aria-hidden={!collapsed}
          >
            {miniAvatarSrc != null ? (
              <img
                src={miniAvatarSrc}
                alt=""
                width={32}
                height={32}
                className="size-8 shrink-0 rounded-full object-cover"
              />
            ) : (
              <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-(--tgui--secondary_bg_color) text-[11px] font-semibold text-(--tgui--text_color)">
                {profileInitials(profile)}
              </span>
            )}
            <span className="min-w-0 truncate text-sm font-medium text-(--tgui--text_color)">
              {displayName}
            </span>
          </div>
        }
        actions={
          <>
            <IconButton
              type="button"
              size="s"
              mode="gray"
              aria-label="Экспорт карточек в CSV в Telegram"
              disabled={exportBusy}
              onClick={() => void runExportCardsCsv()}
            >
              <Download className="relative z-1 block size-[18px]" strokeWidth={1.75} aria-hidden />
            </IconButton>
            <IconButton
              type="button"
              size="s"
              mode="gray"
              aria-label="Настройки профиля"
              onClick={() => {
                void navigate('/profile/edit')
              }}
            >
              <Settings className="relative z-1 block size-[18px]" strokeWidth={1.75} aria-hidden />
            </IconButton>
          </>
        }
      />

      <main ref={setPullTarget} className="px-4 pt-6 pb-8">
        {pullDistance > 0 || refreshing ? (
          <p className="pointer-events-none -mt-2 mb-2 text-center text-xs text-(--tgui--hint_color)">
            {refreshing ? 'Обновляем…' : 'Потяните, чтобы обновить'}
          </p>
        ) : null}
        <ProfilePassport
          profile={profile}
          favoriteStripItems={favoriteStripItems}
          streakByUserId={streakByUserId}
          onOpenCredits={() => {
            void navigate('/profile/credits')
          }}
          onRatedClick={drillToRatedSegment}
          onWatchlistClick={drillToWatchlist}
          onFavoritesClick={drillToFavorites}
          className="mb-3"
        />

        <TastePrint
          input={{
            seed: profile.id,
            palette: [profilePalette.primary, profilePalette.accent, profilePalette.muted],
            genreWeights,
            watchCount: profile.cards_count,
          }}
          nick={displayName}
          className="mb-3"
        />

        <ProfileRecapTile recap={recapQuery.data} className="mb-3" />

        {recapBanner != null ? (
          <div className="mx-auto mt-4 max-w-sm rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) px-4 py-3 text-left">
            <div className="flex gap-3">
              {recapBanner.top_films[0]?.poster_url ? (
                <img
                  src={recapBanner.top_films[0].poster_url}
                  alt=""
                  width={48}
                  height={72}
                  className="h-18 w-12 shrink-0 rounded object-cover"
                />
              ) : null}
              <div className="min-w-0 flex-1">
                <p className="text-sm font-medium text-(--tgui--text_color)">Итоги месяца готовы</p>
                <p className="filmony-text-panel mt-1 text-sm text-(--tgui--hint_color)">
                  {recapBanner.total_rated} оценок за последний полный месяц
                  {Number.isFinite(recapBanner.average_rating) ? (
                    <>
                      {' '}
                      · средняя{' '}
                      <span className="tabular-nums">{recapBanner.average_rating.toFixed(1)}</span>
                    </>
                  ) : null}
                  {recapBanner.top_films[0]?.title != null && recapBanner.top_films[0].title !== '' ? (
                    <> — «{recapBanner.top_films[0].title}»</>
                  ) : null}
                </p>
              </div>
            </div>
            <div className="mt-3 flex gap-2">
              <div className="min-w-0 flex-1">
                <Button
                  size="s"
                  stretched
                  onClick={() => {
                    void navigate(`/me/recap/${recapBanner.year}/${recapBanner.month}`)
                  }}
                >
                  Посмотреть
                </Button>
              </div>
              <Button
                size="s"
                mode="gray"
                className="shrink-0 whitespace-nowrap"
                onClick={() => {
                  const key = `recap_dismissed_${recapBanner.year}_${recapBanner.month}`
                  localStorage.setItem(key, '1')
                  setRecapDismissedKey(key)
                }}
              >
                Скрыть
              </Button>
            </div>
          </div>
        ) : null}

        {exportOk != null ? (
          <p className="filmony-text-panel mt-4 text-center text-sm text-[color-mix(in_srgb,var(--tgui--hint_color)_92%,var(--tgui--link_color)_8%)]">
            {exportOk}
          </p>
        ) : null}
        {exportTelegramErr != null ? (
          <div className="mx-auto mt-4 max-w-sm rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) px-4 py-3">
            <p className="text-sm font-medium text-(--tgui--text_color)">Нужен чат с ботом</p>
            <p className="filmony-text-panel mt-1 text-sm leading-relaxed text-(--tgui--hint_color)">
              {exportTelegramErr.message}
            </p>
            {telegramBotOpenUrl(exportTelegramErr.botUsername) != null ? (
              <div className="mt-3">
                <Button
                  size="s"
                  stretched
                  onClick={() => {
                    const u = telegramBotOpenUrl(exportTelegramErr.botUsername)
                    if (u) {
                      openTelegramDeepLink(u)
                    }
                  }}
                >
                  Открыть бота
                </Button>
              </div>
            ) : null}
          </div>
        ) : null}
        {exportGenericErr != null ? (
          <p className="filmony-text-panel mt-4 text-center text-sm text-(--tgui--destructive_text_color)">
            {exportGenericErr}
          </p>
        ) : null}

        <ProfileActivityHeatmapSection
          userId={profile.id}
          onDaySelect={handleHeatmapDaySelect}
          className="mt-6"
        />

        {mainTab === 'movies' ? (
          <div className="mt-6" id="profile-rated-cards-panel">
            <ProfileLibraryToolbar
              segment={moviesSegment}
              onSegmentChange={setMoviesSegment}
              sort={ratedQuery.sort}
              onSortChange={(sort) => {
                setRatedQuery((prev) => ({ ...prev, sort }))
              }}
              showSort={profileMoviesSegmentLoadsRated(moviesSegment)}
              className="mb-4"
            />

            {profileMoviesSegmentLoadsRated(moviesSegment) ? (
              <ProfileRatedPanel
                profileUserId={profile.id}
                viewerUserId={profile.id}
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
                emptyUserId={profile.id}
                showRateFilmCta
                showFavoriteToggle
                showContrarianBadge
                onFavoriteToggled={handleFavoriteToggled}
                shelfPhysicsMode={shelfPhysicsMode}
                gridLead={yearRecapGridLead}
              />
            ) : null}

            {profileMoviesSegmentLoadsWatchlist(moviesSegment) ? (
              <div className={moviesSegment === 'all' ? 'mt-6' : undefined}>
                {moviesSegment === 'all' ? (
                  <p className="mb-3 text-sm font-medium text-(--tgui--text_color)">Позже</p>
                ) : null}
                <ProfileWatchlistPanel
                  watchlist={watchlist}
                  error={watchlistError}
                  loading={watchlistLoading}
                  canLoadMore={canLoadMoreWatchlist}
                  isFetchingNextPage={watchlistQuery.isFetchingNextPage}
                  loadMoreRef={watchlistLoadMoreRef}
                  showAdd
                />
              </div>
            ) : null}
          </div>
        ) : null}

        {mainTab === 'stats' ? (
          <ProfileStatsTab
            className="mt-6"
            userId={profile.id}
            cardsQuery={ratedQuery}
            onCardsQueryChange={setRatedQuery}
            tasteOnly
            onDrillToRatedCards={drillToRatedCards}
          />
        ) : null}

      </main>

      <div
        className="sticky z-10 bg-(--tgui--bg_color) px-4 py-2"
        style={{ bottom: 'var(--filmony-bottom-nav-offset)' }}
      >
        <ProfileMainTabs value={mainTab} onChange={setMainTab} />
      </div>

    </div>
  )
}
