import { Button } from '@telegram-apps/telegram-ui'
import { useQueryClient, type InfiniteData } from '@tanstack/react-query'
import { useCallback, useDeferredValue, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router'

import { ApiError, formatApiDetail } from '../api/client'
import { postExportMyCardsCsv } from '../api/profileApi'
import type { MovieCardPage, MyProfile } from '../api/profileTypes'
import { useAuthStatus } from '../auth/useAuthStatus'
import { ProfileLibraryToolbar } from '../components/profile/ProfileLibraryToolbar'
import type { ProfileMainTab } from '../components/profile/ProfileMainTabs'
import { ProfileRatedPanel } from '../components/profile/ProfileRatedPanel'
import { ProfileStatsTab } from '../components/profile/ProfileStatsTab'
import { ProfileWatchlistPanel } from '../components/profile/ProfileWatchlistPanel'
import { ProfileDiaryFab } from '../components/profile/projector/ProfileDiaryFab'
import { ProfileDiarySheet } from '../components/profile/projector/ProfileDiarySheet'
import { ProfileFavoritesDeck } from '../components/profile/projector/ProfileFavoritesDeck'
import { ProfileMonthlyRecapTicket } from '../components/profile/projector/ProfileMonthlyRecapTicket'
import { ProfileProjectorHeader } from '../components/profile/projector/ProfileProjectorHeader'
import { ProfileRatingSpectrum } from '../components/profile/projector/ProfileRatingSpectrum'
import { ProfileSettingsSheet } from '../components/profile/projector/ProfileSettingsSheet'
import { ProfileStatsCreditsEntry } from '../components/profile/projector/ProfileStatsCreditsEntry'
import { ProfileYearRecapPlaque } from '../components/profile/projector/ProfileYearRecapPlaque'
import { PageErrorState } from '../components/ui/PageErrorState'
import { FilmonyBottomSheet } from '../components/ui/FilmonyBottomSheet'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { copy } from '../lib/copy/ru'
import { copyTextToClipboard } from '../lib/copyTextToClipboard'
import { useRatingStreaksOfUsers } from '../hooks/useRatingStreaksOfUsers'
import { useMyProfileQuery } from '../hooks/useMyProfileQuery'
import { useMyLatestMonthlyRecapQuery } from '../hooks/useMyLatestMonthlyRecapQuery'
import { useProfileMoviesContent } from '../hooks/useProfileMoviesContent'
import { useUserMovieCardStatsQuery } from '../hooks/useUserMovieCardStatsQuery'
import { useUserActivityHeatmapQuery } from '../hooks/useUserActivityHeatmapQuery'
import { readMyProfileBundleCache, writeMyProfileBundleCache } from '../lib/myProfileBundleCache'
import {
  isDefaultRatedCardsQuery,
  ratedCardsQueryKey,
} from '../lib/ratedCardsListQuery'
import {
  buildSpectrumCountsFromDistribution,
  type RatingSpectrumBucket,
} from '../lib/ratingSpectrumBuckets'
import {
  isTelegramChatUnavailableDetail,
  notificationFailureMessage,
  openTelegramDeepLink,
  telegramBotOpenUrl,
} from '../lib/telegramNotificationError'
import { openTelegramShareUrl } from '../lib/telegramShare'
import { useGamification } from '../hooks/useGamification'
import { useProfileYearRecapScroll } from '../hooks/useProfileYearRecapScroll'
import { useProfileMoviesSegmentFromUrl } from '../hooks/useProfileMoviesSegmentFromUrl'
import {
  profileMoviesSegmentLoadsRated,
  profileMoviesSegmentLoadsWatchlist,
} from '../lib/profileMoviesSegment'
import { useRatedCardsQueryFromUrl } from '../hooks/useRatedCardsQueryFromUrl'
import { computeShelfPhysicsFromCards } from '../lib/gamification/shelfPhysicsFallback'
import { displayNameFromProfile } from '../lib/profileDisplay'
import { myProfileQueryKey, userCardsQueryKey } from '../lib/profileQueryKeys'
import { scheduleDeferredPepeDancingPrewarm } from '../lib/pepeGif'
import { usePullToRefresh } from '../hooks/usePullToRefresh'
import { useNativeBackButton } from '../lib/telegram/nativeControls'

const MAIN_TAB_MOVIES: ProfileMainTab = 'movies'

function publicProfileUrl(userId: string): string {
  const path = `/u/${encodeURIComponent(userId)}`
  if (typeof window === 'undefined') {
    return path
  }
  return new URL(path, window.location.origin).href
}

async function sharePublicProfile(userId: string, title: string): Promise<void> {
  const url = publicProfileUrl(userId)
  const canNativeShare = typeof navigator !== 'undefined' && typeof navigator.share === 'function'
  if (canNativeShare) {
    try {
      await navigator.share({ url, title })
      return
    } catch {
      await copyTextToClipboard(url)
      return
    }
  }
  openTelegramShareUrl(url, title)
  await copyTextToClipboard(url)
}

export function ProfilePage() {
  const auth = useAuthStatus()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const initialBundle = useMemo(() => readMyProfileBundleCache(), [])

  const [moviesSegment, setMoviesSegment] = useProfileMoviesSegmentFromUrl()
  const [settingsOpen, setSettingsOpen] = useState(false)
  const [statsOpen, setStatsOpen] = useState(false)
  const [diaryOpen, setDiaryOpen] = useState(false)
  const [exportBusy, setExportBusy] = useState(false)
  const [exportOk, setExportOk] = useState<string | null>(null)
  const [exportTelegramErr, setExportTelegramErr] = useState<{
    message: string
    botUsername: string | null
  } | null>(null)
  const [exportGenericErr, setExportGenericErr] = useState<string | null>(null)
  const [ratedQuery, setRatedQuery] = useRatedCardsQueryFromUrl()
  const deferredRatedQuery = useDeferredValue(ratedQuery)
  const ratedQueryKey = useMemo(
    () => ratedCardsQueryKey(deferredRatedQuery),
    [deferredRatedQuery],
  )

  const profileQuery = useMyProfileQuery()
  const profile = profileQuery.data ?? initialBundle?.profile ?? null

  const scrollLibraryIntoView = useCallback(() => {
    setMoviesSegment('rated')
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        document.getElementById('profile-rated-cards-panel')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
      })
    })
  }, [setMoviesSegment])
  useProfileYearRecapScroll({
    onBeforeScroll: scrollLibraryIntoView,
  })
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
    mainTab: MAIN_TAB_MOVIES,
    moviesSegment,
    ratedQuery,
    favoritesCount: profile?.favorites_count ?? 0,
    initialCardsPage:
      isDefaultRatedCardsQuery(ratedQuery) && initialBundle?.cards != null
        ? initialBundle.cards
        : undefined,
    initialCardsPageUpdatedAt: initialBundle?.storedAt,
  })

  const movieCardStatsQuery = useUserMovieCardStatsQuery(profile?.id ?? '', null)
  const spectrumCounts = useMemo(
  () => buildSpectrumCountsFromDistribution(movieCardStatsQuery.data?.rating_distribution ?? []),
    [movieCardStatsQuery.data?.rating_distribution],
  )

  const heatmapQuery = useUserActivityHeatmapQuery(profile?.id ?? '', null, {
    enabled: profile != null && profile.id.trim() !== '',
  })
  const heatmap = heatmapQuery.data ?? null

  const recapQuery = useMyLatestMonthlyRecapQuery()
  const monthlyRecap = useMemo(() => {
    const recap = recapQuery.data
    if (recap == null || recap.total_rated <= 0) {
      return null
    }
    return recap
  }, [recapQuery.data])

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

  const sheetOpen = settingsOpen || statsOpen || diaryOpen
  const handleNativeBack = useCallback(() => {
    if (diaryOpen) {
      setDiaryOpen(false)
      return
    }
    if (statsOpen) {
      setStatsOpen(false)
      return
    }
    if (settingsOpen) {
      setSettingsOpen(false)
    }
  }, [diaryOpen, settingsOpen, statsOpen])
  useNativeBackButton(sheetOpen ? handleNativeBack : undefined, sheetOpen)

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
      setDiaryOpen(false)
      drillToRatedCards()
    },
    [drillToRatedCards, setRatedQuery],
  )

  const drillToWatchlist = useCallback(() => {
    setMoviesSegment('watchlist')
    scrollLibraryIntoView()
  }, [scrollLibraryIntoView, setMoviesSegment])

  const drillToRatedSegment = useCallback(() => {
    setMoviesSegment('rated')
    scrollLibraryIntoView()
  }, [scrollLibraryIntoView, setMoviesSegment])

  const drillToFavorites = useCallback(() => {
    setRatedQuery((prev) => ({ ...prev, favoritesOnly: true, sort: 'recent' }))
    drillToRatedSegment()
  }, [drillToRatedSegment, setRatedQuery])

  const handleSpectrumBucketChange = useCallback(
    (bucket: RatingSpectrumBucket | '') => {
      setRatedQuery((prev) => ({ ...prev, ratingBucket: bucket }))
      drillToRatedSegment()
    },
    [drillToRatedSegment, setRatedQuery],
  )

  const handleStatsDrillToRated = useCallback(() => {
    setStatsOpen(false)
    drillToRatedCards()
  }, [drillToRatedCards])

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

  const exportSuccessSlot =
    exportOk != null ? (
      <p className="filmony-text-panel text-center text-sm text-[color-mix(in_srgb,var(--tgui--hint_color)_92%,var(--tgui--link_color)_8%)]">
        {exportOk}
      </p>
    ) : null

  const exportErrorSlot = (
    <>
      {exportTelegramErr != null ? (
        <div className="rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) px-4 py-3">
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
        <p className="filmony-text-panel text-center text-sm text-(--tgui--destructive_text_color)">
          {exportGenericErr}
        </p>
      ) : null}
    </>
  )

  return (
    <div className="min-h-full">
      <main ref={setPullTarget} className="px-4 pt-4 pb-24">
        {pullDistance > 0 || refreshing ? (
          <p className="pointer-events-none mb-2 text-center text-xs text-(--tgui--hint_color)">
            {refreshing ? 'Обновляем…' : 'Потяните, чтобы обновить'}
          </p>
        ) : null}

        <ProfileProjectorHeader
          profile={profile}
          favoritePaletteItems={favoriteStripItems}
          streakByUserId={streakByUserId}
          onShare={() => {
            void sharePublicProfile(profile.id, displayName)
          }}
          onSettings={() => setSettingsOpen(true)}
          onRatedClick={drillToRatedSegment}
          onWatchlistClick={drillToWatchlist}
          onFavoritesClick={drillToFavorites}
          className="mb-4"
        />

        <div id="profile-favorites-deck">
          <ProfileFavoritesDeck items={favoriteStripItems} className="mb-4" />
        </div>

        <ProfileStatsCreditsEntry
          onOpenStats={() => setStatsOpen(true)}
          onOpenCredits={() => {
            void navigate('/profile/credits')
          }}
          className="mb-4"
        />

        <ProfileYearRecapPlaque profileUserId={profile.id} className="mx-auto mb-4 max-w-35" />

        {monthlyRecap != null ? (
          <ProfileMonthlyRecapTicket recap={monthlyRecap} loading={recapQuery.isPending} className="mb-4" />
        ) : recapQuery.isPending ? (
          <ProfileMonthlyRecapTicket recap={null} loading className="mb-4" />
        ) : null}

        <ProfileRatingSpectrum
          counts={spectrumCounts}
          selectedBucket={ratedQuery.ratingBucket}
          onBucketChange={handleSpectrumBucketChange}
          className="mb-4"
        />

        <div className="mt-2" id="profile-rated-cards-panel">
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
              showFavoriteStrip={false}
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
      </main>

      <ProfileDiaryFab onOpen={() => setDiaryOpen(true)} />

      <ProfileSettingsSheet
        open={settingsOpen}
        onClose={() => setSettingsOpen(false)}
        onEditProfile={() => {
          setSettingsOpen(false)
          void navigate('/profile/edit')
        }}
        onExportCsv={() => void runExportCardsCsv()}
        exportBusy={exportBusy}
        exportSuccessSlot={exportSuccessSlot}
        exportErrorSlot={exportErrorSlot}
      />

      <FilmonyBottomSheet
        open={statsOpen}
        onClose={() => setStatsOpen(false)}
        title={copy.profile.projector.statsTitle}
        titleId="profile-stats-sheet-title"
        panelClassName="max-h-[min(82dvh,36rem)] overflow-y-auto"
      >
        <ProfileStatsTab
          userId={profile.id}
          cardsQuery={ratedQuery}
          onCardsQueryChange={setRatedQuery}
          tasteOnly
          onDrillToRatedCards={handleStatsDrillToRated}
        />
      </FilmonyBottomSheet>

      <ProfileDiarySheet
        open={diaryOpen}
        onClose={() => setDiaryOpen(false)}
        activity={heatmap?.activity_distribution ?? []}
        activityStart={heatmap?.activity_start ?? ''}
        activityEnd={heatmap?.activity_end ?? ''}
        loading={heatmapQuery.isPending && heatmap == null}
        onDaySelect={handleHeatmapDaySelect}
      />
    </div>
  )
}
