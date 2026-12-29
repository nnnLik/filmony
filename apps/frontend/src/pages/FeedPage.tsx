import { IconButton } from '@telegram-apps/telegram-ui'
import { Film, List, Newspaper } from 'lucide-react'
import { useQueryClient } from '@tanstack/react-query'
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useLayoutEffect,
  useState,
  useTransition,
  type ComponentProps,
} from 'react'

import { NavigationType, useLocation, useNavigate, useNavigationType, type Location } from 'react-router'

import { useComposeFeedPost } from '../compose/useComposeFeedPost'

import { getMyMovieCardTagStats } from '../api/profileApi'
import { useAuthStatus } from '../auth/useAuthStatus'
import type { GlobalFeedKind } from '../api/profileTypes'
import { FeedCard } from '../components/feed/FeedCard'
import { FeedPostCard } from '../components/feed/FeedPostCard'
import { MediaNewsFeedCard } from '../components/feed/MediaNewsFeedCard'
import { FeedFilmstrip } from '../components/feed/FeedFilmstrip'
import { FeedVirtualizedList } from '../components/feed/FeedVirtualizedList'
import { CreateActionSheet } from '../components/feed/CreateActionSheet'
import { FeedTopFab } from '../components/feed/FeedTopFab'
import { RecentCardsStrip } from '../components/feed/RecentCardsStrip'
import { PageHeader } from '../components/layout/PageHeader'
import { EmptyState } from '../components/ui/EmptyState'
import { MicroFunToast } from '../components/ui/MicroFunToast'
import { ListErrorState } from '../components/ui/ListErrorState'
import { SegmentedControl } from '../components/ui/SegmentedControl'
import {
  MY_PROFILE_BUNDLE_CHANGED_EVENT,
  readMyProfileBundleCache,
} from '../lib/myProfileBundleCache'
import { myMovieCardTagStatsQueryKey } from '../feed/feedQueryKeys'
import { OfflineFeedBanner } from '../components/feed/OfflineFeedBanner'
import { YearRecapFeedNotice } from '../components/yearRecap/YearRecapFeedNotice'
import { writeCachedMyMovieCardTagStats } from '../lib/movieCardTagStatsStorage'
import { greetingFirstName } from '../lib/profileDisplay'
import { readRecentCardViews } from '../lib/recentCardViews'
import { FeedAuthorBadgesProvider } from '../context/FeedAuthorBadgesProvider'
import { FeedCardGlobalAudioProvider } from '../context/FeedCardGlobalAudioProvider'
import {
  isGlobalFeedCardDetailOpened,
  isGlobalFeedMediaNewsDetailOpened,
  isGlobalFeedPostDetailOpened,
} from '../lib/globalFeedViewedIds'
import { useScrollChromeVisible } from '../lib/bottomNavAutoHide'
import { scheduleDeferredPepeDancingPrewarm } from '../lib/pepeGif'
import { useFeedScrollDepthSecret } from '../hooks/useFeedScrollDepthSecret'
import { useGlobalFeed } from '../hooks/useGlobalFeed'
import { buildRouteKey, registerScrollContainer } from '../features/scrollRestore'
import {
  clearActiveFeedScrollCapture,
  consumeFeedScrollSnapshot,
  restoreFeedScrollY,
  setActiveFeedScrollCapture,
  type FeedReturnLocationState,
  type FeedScrollPayload,
} from '../lib/feedScrollRestore'
import type { FeedMovieCardPage } from '../api/feedListPageTypes'

import './FeedPage.css'

type GreetingProfile = Parameters<typeof greetingFirstName>[0]
const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null

/** MyProfile.id is a string; older guards wrongly required a number. */
function viewerIdStringFromProfile(value: unknown): string | null {
  if (!isRecord(value)) return null
  const id = value.id
  if (typeof id === 'string' && id.trim() !== '') return id.trim()
  if (typeof id === 'number' && Number.isFinite(id)) return String(id)
  return null
}

const buildRouteKeySafe = buildRouteKey as (loc: Location, keys: string[]) => string
const registerScrollContainerSafe = registerScrollContainer as (
  key: string,
  container: HTMLElement,
) => void | (() => void)

const isGreetingProfile = (value: unknown): value is GreetingProfile => isRecord(value)

const getProfileFromBundle = (bundle: unknown): GreetingProfile | null => {
  if (!isRecord(bundle)) return null
  const profile = bundle.profile
  if (!isGreetingProfile(profile)) return null
  return profile
}

const readViewerUserIdFromCache = (): string | null => {
  const bundle = readMyProfileBundleCache()
  if (bundle == null) return null
  return viewerIdStringFromProfile(bundle.profile)
}

const FEED_KIND_TABS: Array<{ value: GlobalFeedKind; segmentLabel: string }> = [
  { value: 'all', segmentLabel: 'Все' },
  { value: 'not_seen', segmentLabel: 'Не видел' },
  { value: 'news', segmentLabel: 'Новости' },
]

type RecentCardsStripItems = ComponentProps<typeof RecentCardsStrip>['items']
const getEmptyRecentStrip = (): RecentCardsStripItems => []

const FEED_VIEW_STORAGE_KEY = 'filmony.feedView'
type FeedViewMode = 'list' | 'filmstrip'

const readFeedViewMode = (): FeedViewMode => {
  try {
    const stored = localStorage.getItem(FEED_VIEW_STORAGE_KEY)
    if (stored === 'filmstrip' || stored === 'list') {
      return stored
    }
  } catch {
    /* ignore */
  }
  return 'list'
}

const writeFeedViewMode = (mode: FeedViewMode): void => {
  try {
    localStorage.setItem(FEED_VIEW_STORAGE_KEY, mode)
  } catch {
    /* ignore */
  }
}

export function FeedPage() {
  const [, startFeedKindTransition] = useTransition()
  const auth = useAuthStatus()
  const queryClient = useQueryClient()
  const location = useLocation()
  const navigationType = useNavigationType()
  const navigate = useNavigate()
  const { openCompose } = useComposeFeedPost()
  const scrollContainerRef = useRef<HTMLElement | null>(null)
  const feedChromeRef = useRef<HTMLDivElement | null>(null)
  const [feedChromeHeight, setFeedChromeHeight] = useState(0)
  const scrollChromeVisible = useScrollChromeVisible()
  const feedRestoreBootstrappedRef = useRef(false)
  const pendingFeedRestoreRef = useRef<FeedScrollPayload | null>(null)

  const [createSheetOpen, setCreateSheetOpen] = useState(false)
  const [feedView, setFeedView] = useState<FeedViewMode>(() => readFeedViewMode())
  const [myProfileBundle, setMyProfileBundle] = useState<unknown>(() => {
    const bundle: unknown = readMyProfileBundleCache()
    return bundle
  })
  const profile = useMemo(() => getProfileFromBundle(myProfileBundle), [myProfileBundle])
  const viewerUserIdString = viewerIdStringFromProfile(profile)
  const emptyFeedGreeting = greetingFirstName(profile ?? undefined)

  const [recentStrip, setRecentStrip] = useState<RecentCardsStripItems>(() => {
    const uid = readViewerUserIdFromCache()
    return uid != null ? readRecentCardViews(uid) : getEmptyRecentStrip()
  })

  const routeKey = useMemo(() => buildRouteKeySafe(location, ['q', 'filter']), [location])

  const {
    feedKind,
    setFeedKind,
    isNotSeenFeed,
    isNewsFeed,
    items,
    feedQuery,
    hasNextPage,
    showSkeleton,
    errorMessage,
    feedLoadMoreSentinelRef,
    liveHeadVersion,
    ackHeadVersion,
    offlineCacheStoredAt,
    showOfflineStaleBanner,
    onCommentsState,
    onFeedPostCommentsState,
    onMediaNewsCommentsState,
    onFeedPostDeleted,
    onRefetchFeed,
    excludeNews,
    setExcludeNews,
  } = useGlobalFeed({ auth, viewerUserIdString })

  const feedHasMovieCards = useMemo(
    () => items.some((entry) => entry.kind === 'movie_card'),
    [items],
  )
  const showFilmstripFeed = feedView === 'filmstrip' && feedHasMovieCards

  const onFeedViewToggle = useCallback(() => {
    setFeedView((prev) => {
      const next: FeedViewMode = prev === 'list' ? 'filmstrip' : 'list'
      writeFeedViewMode(next)
      return next
    })
  }, [])

  const feedRefreshConsumedRef = useRef(false)

  useLayoutEffect(() => {
    if (feedRestoreBootstrappedRef.current) {
      return
    }
    feedRestoreBootstrappedRef.current = true
    const explicitRestore =
      (location.state as FeedReturnLocationState | null)?.restoreFeedScroll === true
    const shouldRestore = explicitRestore || navigationType === NavigationType.Pop
    if (!shouldRestore) {
      return
    }
    const payload = consumeFeedScrollSnapshot()
    pendingFeedRestoreRef.current = payload
    if (payload != null) {
      setFeedKind(payload.kind)
    }
  }, [location.state, navigationType, setFeedKind])

  useEffect(() => {
    scheduleDeferredPepeDancingPrewarm()
  }, [])

  useLayoutEffect(() => {
    const el = feedChromeRef.current
    if (el == null) {
      return undefined
    }
    const measure = () => {
      setFeedChromeHeight(el.offsetHeight)
    }
    measure()
    const ro = new ResizeObserver(measure)
    ro.observe(el)
    return () => {
      ro.disconnect()
    }
  }, [auth.kind, feedKind])

  const refreshRecentStrip = useCallback(() => {
    const uid = readViewerUserIdFromCache()
    setRecentStrip(uid != null ? readRecentCardViews(uid) : getEmptyRecentStrip())
  }, [])

  const refreshProfileBundle = useCallback(() => {
    setMyProfileBundle(readMyProfileBundleCache())
  }, [])

  useEffect(() => {
    const container = scrollContainerRef.current
    if (!container) return undefined
    return registerScrollContainerSafe(routeKey, container)
  }, [routeKey])

  useEffect(() => {
    setActiveFeedScrollCapture(feedKind, scrollContainerRef.current)
    return () => {
      clearActiveFeedScrollCapture()
    }
  }, [feedKind])

  useEffect(() => {
    const pending = pendingFeedRestoreRef.current
    if (pending == null || feedKind !== pending.kind) {
      return
    }
    if (showSkeleton && items.length === 0) {
      return
    }
    pendingFeedRestoreRef.current = null
    void restoreFeedScrollY(scrollContainerRef.current, pending.y)
  }, [feedKind, items.length, showSkeleton])

  useEffect(() => {
    if ((location.state as FeedReturnLocationState | null)?.restoreFeedScroll !== true) {
      return
    }
    void navigate(location.pathname + location.search, {
      replace: true,
      state: null,
    })
  }, [location.pathname, location.search, location.state, navigate])

  useEffect(() => {
    const wantsRefresh =
      (location.state as FeedReturnLocationState | null)?.feedRefresh === true
    if (!wantsRefresh || feedRefreshConsumedRef.current) {
      return
    }
    feedRefreshConsumedRef.current = true
    void onRefetchFeed()
  }, [location.state, onRefetchFeed])

  useEffect(() => {
    if (auth.kind !== 'ready') {
      return
    }
    void queryClient.prefetchQuery({
      queryKey: myMovieCardTagStatsQueryKey(),
      queryFn: async () => {
        const res = await getMyMovieCardTagStats()
        writeCachedMyMovieCardTagStats(res)
        return res
      },
      staleTime: 2 * 60_000,
    })
  }, [auth.kind, queryClient])

  const { toastMessage, dismissToast } = useFeedScrollDepthSecret({
    containerRef: scrollContainerRef,
    userId: viewerUserIdString,
    enabled: auth.kind === 'ready' && errorMessage == null,
    itemCount: items.length,
    hasNextPage,
    isFetchingNextPage: feedQuery.isFetchingNextPage,
  })

  useEffect(() => {
    void Promise.resolve().then(() => {
      refreshRecentStrip()
      refreshProfileBundle()
    })
    const onVis = () => {
      if (document.visibilityState === 'visible') {
        refreshRecentStrip()
        refreshProfileBundle()
      }
    }
    const onRecent = () => refreshRecentStrip()
    const onProfile = () => {
      refreshProfileBundle()
      refreshRecentStrip()
    }
    document.addEventListener('visibilitychange', onVis)
    window.addEventListener('filmony-recent-cards-changed', onRecent)
    window.addEventListener(MY_PROFILE_BUNDLE_CHANGED_EVENT, onProfile)
    return () => {
      document.removeEventListener('visibilitychange', onVis)
      window.removeEventListener('filmony-recent-cards-changed', onRecent)
      window.removeEventListener(MY_PROFILE_BUNDLE_CHANGED_EVENT, onProfile)
    }
  }, [refreshRecentStrip, refreshProfileBundle])

  useEffect(() => {
    if (auth.kind !== 'ready') {
      return
    }
    queueMicrotask(() => {
      refreshRecentStrip()
    })
  }, [auth.kind, viewerUserIdString, refreshRecentStrip])

  const onFeedKindChange = useCallback(
    (kind: GlobalFeedKind) => {
      startFeedKindTransition(() => {
        setFeedKind(kind)
      })
    },
    [setFeedKind, startFeedKindTransition],
  )

  const renderFeedEntry = useCallback(
    (entry: FeedMovieCardPage['items'][number], index: number) => {
      if (entry.kind === 'media_news') {
        const dimN = isGlobalFeedMediaNewsDetailOpened(entry.id)
        return (
          <div className={dimN ? 'opacity-0.88' : undefined}>
            <MediaNewsFeedCard
              item={entry}
              viewerUserId={viewerUserIdString}
              linkToDetail={!isNewsFeed}
              onCommentsState={onMediaNewsCommentsState}
            />
          </div>
        )
      }
      if (entry.kind === 'feed_post') {
        const dim = isGlobalFeedPostDetailOpened(entry.id)
        return (
          <div className={dim ? 'opacity-0.88' : undefined}>
            <FeedPostCard
              post={entry}
              viewerUserId={viewerUserIdString}
              onCommentsState={onFeedPostCommentsState}
              onPostDeleted={onFeedPostDeleted}
            />
          </div>
        )
      }
      const dimC = isGlobalFeedCardDetailOpened(entry.id)
      return (
        <div className={dimC ? 'opacity-0.88' : undefined}>
          <FeedCard
            card={entry}
            viewerUserId={viewerUserIdString}
            onCommentsState={onCommentsState}
            posterFetchPriority={index === 0 ? 'high' : 'auto'}
          />
        </div>
      )
    },
    [
      onCommentsState,
      onFeedPostCommentsState,
      onMediaNewsCommentsState,
      onFeedPostDeleted,
      isNewsFeed,
      viewerUserIdString,
    ],
  )

  if (auth.kind === 'error') {
    return (
      <div className="min-h-full px-4 py-12">
        <p className="filmony-text-panel text-sm text-(--tgui--destructive_text_color)">{auth.message}</p>
        <p className="mt-3 text-sm text-(--tgui--hint_color)">Обновите страницу или откройте мини-приложение снова из Telegram.</p>
      </div>
    )
  }

  const authPending = auth.kind === 'loading'

  return (
    <FeedCardGlobalAudioProvider>
    <div className="min-h-full">
      <div
        ref={feedChromeRef}
        className={`feed-page__chrome sticky top-0 z-20 transition-transform duration-200 ease-out motion-reduce:transition-none motion-reduce:duration-0 ${
          scrollChromeVisible ? 'translate-y-0' : 'pointer-events-none -translate-y-full'
        }`}
        aria-hidden={!scrollChromeVisible}
      >
        <PageHeader
          sticky={false}
          title="Лента"
          pepeClassName="feed-page__title-pepe"
          actions={
            auth.kind === 'ready' ? (
              <div className="flex items-center gap-1">
                {!isNewsFeed ? (
                  <IconButton
                    type="button"
                    size="s"
                    mode={excludeNews ? 'bezeled' : 'gray'}
                    aria-label={excludeNews ? 'Показывать новости' : 'Скрыть новости'}
                    aria-pressed={excludeNews}
                    title={excludeNews ? 'Новости скрыты' : 'Скрыть новости из ленты'}
                    onClick={() => setExcludeNews(!excludeNews)}
                  >
                    <Newspaper className="relative z-1 block size-[18px]" strokeWidth={2} aria-hidden />
                  </IconButton>
                ) : null}
                <IconButton
                  type="button"
                  size="s"
                  mode={feedView === 'filmstrip' ? 'bezeled' : 'gray'}
                  aria-label={feedView === 'filmstrip' ? 'Список' : 'Кинолента'}
                  aria-pressed={feedView === 'filmstrip'}
                  title={feedView === 'filmstrip' ? 'Показать списком' : 'Показать кинолентой'}
                  onClick={onFeedViewToggle}
                >
                  {feedView === 'filmstrip' ? (
                    <List className="relative z-1 block size-[18px]" strokeWidth={2} aria-hidden />
                  ) : (
                    <Film className="relative z-1 block size-[18px]" strokeWidth={2} aria-hidden />
                  )}
                </IconButton>
              </div>
            ) : null
          }
          tabs={
            <SegmentedControl
              value={feedKind}
              onChange={onFeedKindChange}
              ariaLabel="Тип ленты"
              segments={FEED_KIND_TABS.map((entry) => ({
                value: entry.value,
                label: entry.segmentLabel,
              }))}
            />
          }
        />
      </div>

      <div
        className="transition-[margin-top] duration-200 ease-out motion-reduce:transition-none motion-reduce:duration-0"
        style={{ marginTop: scrollChromeVisible ? 0 : -feedChromeHeight }}
      >
      <RecentCardsStrip items={recentStrip} />

      <main
        ref={scrollContainerRef}
        data-route-key={routeKey}
        className="max-w-full overflow-x-hidden px-4 pt-3 pb-4"
      >
        <div className="flex flex-col gap-5">
          {auth.kind === 'ready' ? <YearRecapFeedNotice /> : null}
          {!authPending && errorMessage != null && items.length === 0 && (
            <ListErrorState
              message={errorMessage}
              onRetry={() => {
                void feedQuery.refetch()
              }}
            />
          )}

          {!authPending && errorMessage == null && items.length === 0 && !showSkeleton && (
            <EmptyState
              message={
                isNewsFeed
                  ? 'Пока нет новостей.'
                  : isNotSeenFeed
                    ? 'Ты уже оценил всё, что друзья выложили — или пока никто не добавил новое.'
                    : emptyFeedGreeting != null
                      ? 'здесь пока пусто'
                      : 'Здесь появятся посты и оценки друзей.'
              }
              playfulKey="feed_empty"
              playfulSeedUserId={viewerUserIdString}
              playfulMessagePrefix={
                emptyFeedGreeting != null ? `${emptyFeedGreeting}, ` : undefined
              }
              action={
                auth.kind === 'ready'
                  ? { label: 'Создать', onClick: () => setCreateSheetOpen(true) }
                  : undefined
              }
            />
          )}

          {showOfflineStaleBanner && offlineCacheStoredAt != null ? (
            <OfflineFeedBanner
              storedAt={offlineCacheStoredAt}
              showRefresh={feedQuery.isError}
              onRefresh={() => {
                void feedQuery.refetch()
              }}
            />
          ) : null}

          {items.length > 0 ? (
            <FeedAuthorBadgesProvider items={items} viewerUserId={viewerUserIdString}>
              {showFilmstripFeed ? (
                <FeedFilmstrip items={items} />
              ) : (
                <FeedVirtualizedList
                  scrollRef={scrollContainerRef}
                  items={items}
                  renderItem={renderFeedEntry}
                />
              )}
              {hasNextPage ? (
                <div
                  ref={feedLoadMoreSentinelRef}
                  className="h-1 w-full shrink-0"
                  aria-hidden
                />
              ) : null}
            </FeedAuthorBadgesProvider>
          ) : null}
        </div>
      </main>
      </div>

      {auth.kind === 'ready' ? (
        <FeedTopFab
          liveHeadVersion={liveHeadVersion}
          ackHeadVersion={ackHeadVersion}
          onRefetch={onRefetchFeed}
        />
      ) : null}

      {createSheetOpen ? (
        <CreateActionSheet
          onClose={() => setCreateSheetOpen(false)}
          onOpenCompose={() => openCompose()}
        />
      ) : null}

      <MicroFunToast message={toastMessage} onDismiss={dismissToast} />
    </div>
    </FeedCardGlobalAudioProvider>
  )
}
