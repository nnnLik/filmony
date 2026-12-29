import { Button } from '@telegram-apps/telegram-ui'
import { useCallback, useDeferredValue, useEffect, useMemo, useState, type CSSProperties } from 'react'
import { useNavigate } from 'react-router'

import { ApiError, formatApiDetail } from '../api/client'
import { postExportMyCardsCsv } from '../api/profileApi'
import type { MovieCard } from '../api/profileTypes'
import { useAuthStatus } from '../auth/useAuthStatus'
import type { ProfileMainTab } from '../components/profile/ProfileMainTabs'
import { ProfileStatsTab } from '../components/profile/ProfileStatsTab'
import { ProfileCardCloseup } from '../components/profile/projector/ProfileCardCloseup'
import { ProfileDiaryFab } from '../components/profile/projector/ProfileDiaryFab'
import { ProfileDiarySheet } from '../components/profile/projector/ProfileDiarySheet'
import { ProfileFavoritesDeck } from '../components/profile/projector/ProfileFavoritesDeck'
import { ProfileLibraryPanel } from '../components/profile/projector/ProfileLibraryPanel'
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
import { useProfileYearRecapScroll } from '../hooks/useProfileYearRecapScroll'
import { useRatedCardsQueryFromUrl } from '../hooks/useRatedCardsQueryFromUrl'
import { displayNameFromProfile } from '../lib/profileDisplay'
import { readFilmPalette } from '../lib/filmPalette'
import { scheduleDeferredPepeDancingPrewarm } from '../lib/pepeGif'
import { usePullToRefresh } from '../hooks/usePullToRefresh'
import { useNativeBackButton } from '../lib/telegram/nativeControls'

import './ProfilePage.css'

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

function resolveCurrentFavoritePalette(items: readonly MovieCard[], index: number) {
  const card = items[index] ?? items[0]
  const palette = card != null ? readFilmPalette(card) : null
  return {
    glow: palette?.dominant ?? '#5eead4',
    beam: palette?.accent ?? '#ffc56b',
  }
}

export function ProfilePage() {
  const auth = useAuthStatus()
  const navigate = useNavigate()
  const initialBundle = useMemo(() => readMyProfileBundleCache(), [])

  const [settingsOpen, setSettingsOpen] = useState(false)
  const [statsOpen, setStatsOpen] = useState(false)
  const [diaryOpen, setDiaryOpen] = useState(false)
  const [closeupCard, setCloseupCard] = useState<MovieCard | null>(null)
  const [favoriteActiveIndex, setFavoriteActiveIndex] = useState(0)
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
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        document.getElementById('profile-rated-cards-panel')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
      })
    })
  }, [])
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
    cards,
    favoriteStripItems,
    cardsError,
    ratedCardsLoading,
    canLoadMoreCards,
    ratedCardsLoadMoreRef,
  } = useProfileMoviesContent({
    profileUserId: profile?.id ?? '',
    authReady,
    mainTab: MAIN_TAB_MOVIES,
    moviesSegment: 'rated',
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
  const spectrumTotalCount = useMemo(
    () => spectrumCounts.reduce((sum, n) => sum + n, 0),
    [spectrumCounts],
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

  const currentPalette = useMemo(
    () => resolveCurrentFavoritePalette(favoriteStripItems, favoriteActiveIndex),
    [favoriteActiveIndex, favoriteStripItems],
  )

  const sheetOpen = settingsOpen || statsOpen || diaryOpen || closeupCard != null
  const handleNativeBack = useCallback(() => {
    if (closeupCard != null) {
      setCloseupCard(null)
      return
    }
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
  }, [closeupCard, diaryOpen, settingsOpen, statsOpen])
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

  const handleHeatmapDaySelect = useCallback(
    (isoDate: string) => {
      setRatedQuery((prev) => ({ ...prev, completedOn: isoDate, categoryId: '', sort: 'recent' }))
      setDiaryOpen(false)
      scrollLibraryIntoView()
    },
    [scrollLibraryIntoView, setRatedQuery],
  )

  const handleSpectrumBucketChange = useCallback(
    (bucket: RatingSpectrumBucket | '') => {
      setRatedQuery((prev) => ({ ...prev, ratingBucket: bucket }))
      scrollLibraryIntoView()
    },
    [scrollLibraryIntoView, setRatedQuery],
  )

  const handleStatsDrillToRated = useCallback(() => {
    setStatsOpen(false)
    scrollLibraryIntoView()
  }, [scrollLibraryIntoView])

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
  const libraryFiltered =
    ratedQuery.ratingBucket !== '' || ratedQuery.completedOn.trim() !== '' || ratedQuery.favoritesOnly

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
    <div
      className="profile-page"
      style={
        {
          '--profile-glow': currentPalette.glow,
          '--profile-beam': currentPalette.beam,
        } as CSSProperties
      }
    >
      <div className="profile-page__glow" aria-hidden />
      <div className="profile-page__beam" aria-hidden />
      <main ref={setPullTarget} className="profile-page__main">
        {pullDistance > 0 || refreshing ? (
          <p className="pointer-events-none mb-2 text-center text-xs text-(--tgui--hint_color)">
            {refreshing ? 'Обновляем…' : 'Потяните, чтобы обновить'}
          </p>
        ) : null}

        <ProfileProjectorHeader
          profile={profile}
          favoritePaletteItems={favoriteStripItems}
          onShare={() => {
            void sharePublicProfile(profile.id, displayName)
          }}
          onSettings={() => setSettingsOpen(true)}
          className="mb-2"
        />

        <div id="profile-favorites-deck">
          <ProfileFavoritesDeck
            items={favoriteStripItems}
            className="mb-4"
            onActiveIndexChange={setFavoriteActiveIndex}
            closeupCard={closeupCard}
            onCloseupChange={setCloseupCard}
          />
        </div>

        <ProfileStatsCreditsEntry onOpen={() => setStatsOpen(true)} className="mb-4" />

        <ProfileYearRecapPlaque profileUserId={profile.id} className="mb-4" />

        {monthlyRecap != null ? (
          <ProfileMonthlyRecapTicket recap={monthlyRecap} className="mb-4" />
        ) : recapQuery.isPending ? (
          <ProfileMonthlyRecapTicket recap={null} loading className="mb-4" />
        ) : null}

        <ProfileRatingSpectrum
          counts={spectrumCounts}
          selectedBucket={ratedQuery.ratingBucket}
          onBucketChange={handleSpectrumBucketChange}
          totalCount={spectrumTotalCount || profile.cards_count}
          className="mb-3"
        />

        <div className="mt-2" id="profile-rated-cards-panel">
          <ProfileLibraryPanel
            cards={cards}
            loading={ratedCardsLoading}
            error={cardsError}
            canLoadMore={canLoadMoreCards}
            isFetchingNextPage={cardsQuery.isFetchingNextPage}
            loadMoreRef={ratedCardsLoadMoreRef}
            onRetry={() => {
              void cardsQuery.refetch()
            }}
            onCardOpen={setCloseupCard}
            dealKey={ratedQueryKey}
            filtered={libraryFiltered}
          />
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
        title={copy.profile.projector.statsAndCredits}
        titleId="profile-stats-sheet-title"
        panelClassName="profile-stats-sheet max-h-[min(82dvh,36rem)] overflow-y-auto"
      >
        <ProfileStatsTab
          userId={profile.id}
          cardsQuery={ratedQuery}
          onCardsQueryChange={setRatedQuery}
          tasteOnly
          onDrillToRatedCards={handleStatsDrillToRated}
        />
        <button
          type="button"
          className="profile-stats-sheet__credits"
          onClick={() => {
            setStatsOpen(false)
            void navigate('/profile/credits')
          }}
        >
          {copy.profile.projector.creditsTitle}
        </button>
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

      {closeupCard != null ? (
        <ProfileCardCloseup card={closeupCard} onClose={() => setCloseupCard(null)} />
      ) : null}
    </div>
  )
}
