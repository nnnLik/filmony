import {
  keepPreviousData,
  useInfiniteQuery,
  useQueryClient,
  type InfiniteData,
  type UseInfiniteQueryResult,
} from '@tanstack/react-query'
import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react'

import { getGlobalFeedPage } from '../api/cardApi'
import { ApiError, formatApiDetail } from '../api/client'
import type { FeedMovieCardPage } from '../api/feedListPageTypes'
import type {
  FeedPostComment,
  GlobalFeedKind,
  MediaNewsComment,
  MovieCardComment,
} from '../api/profileTypes'
import type { AuthStatus } from '../auth/auth-context'
import { globalFeedQueryKey } from '../feed/feedQueryKeys'
import {
  readCachedGlobalFeedPage,
  writeCachedGlobalFeedPage,
} from '../lib/globalFeedCacheStorage'
import { readAccessToken } from '../lib/filmonySession'
import {
  peekHydratedGlobalFeed,
  rememberHydratedGlobalFeed,
  subscribeGlobalFeedCacheHydration,
} from '../lib/globalFeedCacheHydration'
import { consumeGlobalFeedHeadSse } from '../lib/globalFeedSse'
import {
  readGlobalFeedExcludeNews,
  writeGlobalFeedExcludeNews,
} from '../lib/globalFeedExcludeNews'
import {
  readMyProfileBundleCache,
} from '../lib/myProfileBundleCache'
import { useInfiniteScrollLoadMore } from './useInfiniteScrollLoadMore'

const SCROLL_NEAR_TOP_PX = 12
const AT_TOP_AUTO_REFETCH_MS = 300

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null

const readViewerUserIdFromCache = (): string | null => {
  const bundle: unknown = readMyProfileBundleCache()
  if (!isRecord(bundle)) return null
  const profile = bundle.profile
  if (!isRecord(profile)) return null
  const id = profile.id
  if (typeof id === 'string' && id.trim() !== '') return id.trim()
  if (typeof id === 'number' && Number.isFinite(id)) return String(id)
  return null
}

function readWindowScrollY(): number {
  return window.scrollY || document.documentElement.scrollTop || 0
}

export type UseGlobalFeedOptions = {
  auth: AuthStatus
  viewerUserIdString: string | null
  initialFeedKind?: GlobalFeedKind
}

export type UseGlobalFeedResult = {
  feedKind: GlobalFeedKind
  setFeedKind: (kind: GlobalFeedKind) => void
  excludeNews: boolean
  setExcludeNews: (exclude: boolean) => void
  isNotSeenFeed: boolean
  isNewsFeed: boolean
  items: FeedMovieCardPage['items']
  feedQuery: UseInfiniteQueryResult<
    InfiniteData<FeedMovieCardPage, string | null>,
    Error
  >
  hasNextPage: boolean
  showSkeleton: boolean
  errorMessage: string | null
  feedLoadMoreSentinelRef: ReturnType<typeof useInfiniteScrollLoadMore>
  liveHeadVersion: number
  ackHeadVersion: number
  offlineCacheStoredAt: number | null
  showOfflineStaleBanner: boolean
  onCommentsState: (
    cardId: number,
    nextState: { comments_count: number; comments_preview: MovieCardComment[] },
  ) => void
  onFeedPostCommentsState: (
    postId: number,
    nextState: { comments_count: number; comments_preview: FeedPostComment[] },
  ) => void
  onMediaNewsCommentsState: (
    clusterId: number,
    nextState: { comments_count: number; comments_preview: MediaNewsComment[] },
  ) => void
  onFeedPostDeleted: (postId: number) => void
  onRefetchFeed: () => Promise<void>
}

export function useGlobalFeed({
  auth,
  viewerUserIdString,
  initialFeedKind,
}: UseGlobalFeedOptions): UseGlobalFeedResult {
  const queryClient = useQueryClient()

  const [feedKind, setFeedKind] = useState<GlobalFeedKind>(initialFeedKind ?? 'all')
  const [excludeNewsPref, setExcludeNewsPref] = useState(() =>
    readGlobalFeedExcludeNews(viewerUserIdString),
  )
  const isNotSeenFeed = feedKind === 'not_seen'
  const isNewsFeed = feedKind === 'news'
  const effectiveExcludeNews = excludeNewsPref && !isNewsFeed

  const [liveHeadVersion, setLiveHeadVersion] = useState(0)
  const [ackHeadVersion, setAckHeadVersion] = useState(0)
  const [offlineCacheStoredAt, setOfflineCacheStoredAt] = useState<number | null>(null)
  const [skipPlaceholder, setSkipPlaceholder] = useState(false)

  const liveHeadRef = useRef(liveHeadVersion)
  const ackHeadRef = useRef(ackHeadVersion)
  const authKindRef = useRef(auth.kind)

  const atTopAutoRefetchTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const atTopAutoRefetchInFlightRef = useRef(false)

  const resolvedViewerId = viewerUserIdString ?? readViewerUserIdFromCache()

  useEffect(() => {
    queueMicrotask(() => {
      setExcludeNewsPref(readGlobalFeedExcludeNews(viewerUserIdString))
    })
  }, [viewerUserIdString])

  const hydratedBlob = useSyncExternalStore(
    subscribeGlobalFeedCacheHydration,
    () => {
      if (resolvedViewerId == null) {
        return undefined
      }
      return peekHydratedGlobalFeed(resolvedViewerId, feedKind, effectiveExcludeNews)
    },
    () => undefined,
  )

  const feedQueryEnabled =
    auth.kind === 'ready' ||
    (auth.kind === 'loading' && readAccessToken() != null && hydratedBlob != null)

  useEffect(() => {
    if (viewerUserIdString == null) {
      queueMicrotask(() => {
        setOfflineCacheStoredAt(null)
      })
      return
    }
    let cancelled = false
    void readCachedGlobalFeedPage(
      viewerUserIdString,
      feedKind,
      effectiveExcludeNews,
    ).then((blob) => {
      if (cancelled || blob == null) {
        return
      }
      queryClient.setQueryData<InfiniteData<FeedMovieCardPage, string | null>>(
        globalFeedQueryKey(feedKind, effectiveExcludeNews),
        blob.payload,
      )
      queueMicrotask(() => {
        setOfflineCacheStoredAt(blob.storedAt)
      })
    })
    return () => {
      cancelled = true
    }
  }, [viewerUserIdString, feedKind, effectiveExcludeNews, queryClient])

  const feedQuery = useInfiniteQuery<
    FeedMovieCardPage,
    Error,
    InfiniteData<FeedMovieCardPage, string | null>,
    ReturnType<typeof globalFeedQueryKey>,
    string | null
  >({
    queryKey: globalFeedQueryKey(feedKind, effectiveExcludeNews),
    initialPageParam: null,
    queryFn: async ({ pageParam }) => {
      return getGlobalFeedPage({
        limit: 20,
        kind: feedKind,
        excludeNews: effectiveExcludeNews,
        ...(pageParam != null && pageParam !== '' ? { cursor: pageParam } : {}),
      })
    },
    getNextPageParam: (lastPage) => lastPage.next_cursor ?? undefined,
    enabled: feedQueryEnabled,
    staleTime: 2 * 60_000,
    gcTime: 60 * 60_000,
    placeholderData: skipPlaceholder ? undefined : keepPreviousData,
    initialData: hydratedBlob?.payload,
    initialDataUpdatedAt: hydratedBlob?.storedAt,
  })

  useEffect(() => {
    if (
      viewerUserIdString == null ||
      !feedQuery.isSuccess ||
      feedQuery.data?.pages[0] == null
    ) {
      return
    }
    queueMicrotask(() => {
      setOfflineCacheStoredAt(null)
    })
    void writeCachedGlobalFeedPage(
      viewerUserIdString,
      feedKind,
      feedQuery.data,
      effectiveExcludeNews,
    )
    rememberHydratedGlobalFeed(
      viewerUserIdString,
      feedKind,
      feedQuery.data,
      effectiveExcludeNews,
    )
  }, [
    viewerUserIdString,
    feedKind,
    effectiveExcludeNews,
    feedQuery.isSuccess,
    feedQuery.data,
    feedQuery.dataUpdatedAt,
  ])

  useEffect(() => {
    const p0 = feedQuery.data?.pages[0]
    if (p0 == null) return
    const v = typeof p0.feed_head_version === 'number' ? p0.feed_head_version : 0
    queueMicrotask(() => {
      setAckHeadVersion((prev) => Math.max(prev, v))
      setLiveHeadVersion((prev) => Math.max(prev, v))
    })
  }, [feedQuery.data?.pages, feedQuery.dataUpdatedAt])

  useEffect(() => {
    liveHeadRef.current = liveHeadVersion
    ackHeadRef.current = ackHeadVersion
    authKindRef.current = auth.kind
  }, [liveHeadVersion, ackHeadVersion, auth.kind])

  useEffect(() => {
    if (auth.kind !== 'ready') return
    const ac = new AbortController()
    void consumeGlobalFeedHeadSse(ac.signal, (v) => {
      setLiveHeadVersion((prev) => Math.max(prev, v))
    }).catch(() => {})
    return () => ac.abort()
  }, [auth.kind])

  const performHeadRefetch = useCallback(async () => {
    setSkipPlaceholder(true)
    try {
      await feedQuery.refetch()
    } finally {
      queueMicrotask(() => {
        setSkipPlaceholder(false)
      })
    }
  }, [feedQuery])

  const scheduleAtTopAutoRefetch = useCallback(() => {
    if (auth.kind !== 'ready') return
    if (liveHeadRef.current <= ackHeadRef.current) return
    if (readWindowScrollY() > SCROLL_NEAR_TOP_PX) return
    if (atTopAutoRefetchInFlightRef.current) return

    if (atTopAutoRefetchTimerRef.current != null) {
      clearTimeout(atTopAutoRefetchTimerRef.current)
    }
    atTopAutoRefetchTimerRef.current = setTimeout(() => {
      atTopAutoRefetchTimerRef.current = null
      if (authKindRef.current !== 'ready') return
      if (liveHeadRef.current <= ackHeadRef.current) return
      if (readWindowScrollY() > SCROLL_NEAR_TOP_PX) return
      if (atTopAutoRefetchInFlightRef.current) return
      atTopAutoRefetchInFlightRef.current = true
      void performHeadRefetch().finally(() => {
        atTopAutoRefetchInFlightRef.current = false
      })
    }, AT_TOP_AUTO_REFETCH_MS)
  }, [auth.kind, performHeadRefetch])

  useEffect(() => {
    const onScroll = () => {
      scheduleAtTopAutoRefetch()
    }
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => {
      window.removeEventListener('scroll', onScroll)
      if (atTopAutoRefetchTimerRef.current != null) {
        clearTimeout(atTopAutoRefetchTimerRef.current)
        atTopAutoRefetchTimerRef.current = null
      }
    }
  }, [scheduleAtTopAutoRefetch])

  useEffect(() => {
    scheduleAtTopAutoRefetch()
  }, [liveHeadVersion, scheduleAtTopAutoRefetch])

  const items = useMemo<FeedMovieCardPage['items']>(
    () => feedQuery.data?.pages.flatMap((p) => p.items) ?? [],
    [feedQuery.data],
  )

  const hasNextPage = Boolean(feedQuery.hasNextPage)
  const showSkeleton =
    items.length === 0 &&
    hydratedBlob == null &&
    feedQuery.isPending &&
    feedQuery.fetchStatus === 'fetching'

  const errorMessage =
    feedQuery.isError && feedQuery.error instanceof ApiError
      ? formatApiDetail(feedQuery.error.detail)
      : feedQuery.isError
        ? feedQuery.error instanceof Error
          ? feedQuery.error.message
          : 'Не удалось загрузить ленту'
        : null

  const feedLoadMoreSentinelRef = useInfiniteScrollLoadMore({
    enabled:
      auth.kind === 'ready' && hasNextPage && items.length > 0 && errorMessage == null,
    isBusy: feedQuery.isFetchingNextPage,
    onLoadMore: () => {
      void feedQuery.fetchNextPage()
    },
  })

  const showOfflineStaleBanner =
    offlineCacheStoredAt != null &&
    items.length > 0 &&
    (feedQuery.isError || (feedQuery.isFetching && !feedQuery.isFetchedAfterMount))

  const updateFeedCache = useCallback(
    (
      updater: (
        old: InfiniteData<FeedMovieCardPage, string | null>,
      ) => InfiniteData<FeedMovieCardPage, string | null>,
    ) => {
      const key = globalFeedQueryKey(feedKind, effectiveExcludeNews)
      queryClient.setQueryData<InfiniteData<FeedMovieCardPage, string | null>>(key, (old) => {
        if (old == null) return old
        const next = updater(old)
        if (viewerUserIdString != null) {
          void writeCachedGlobalFeedPage(
            viewerUserIdString,
            feedKind,
            next,
            effectiveExcludeNews,
          )
        }
        return next
      })
    },
    [queryClient, feedKind, effectiveExcludeNews, viewerUserIdString],
  )

  const setExcludeNews = useCallback(
    (exclude: boolean) => {
      if (exclude === excludeNewsPref) {
        return
      }
      const previousEffective = excludeNewsPref && feedKind !== 'news'
      writeGlobalFeedExcludeNews(viewerUserIdString, exclude)
      setExcludeNewsPref(exclude)
      if (feedKind === 'news') {
        return
      }
      const nextEffective = exclude
      void queryClient.refetchQueries({
        queryKey: globalFeedQueryKey(feedKind, previousEffective),
      })
      void queryClient.refetchQueries({
        queryKey: globalFeedQueryKey(feedKind, nextEffective),
      })
    },
    [excludeNewsPref, feedKind, queryClient, viewerUserIdString],
  )

  const onCommentsState = useCallback(
    (cardId: number, nextState: { comments_count: number; comments_preview: MovieCardComment[] }) => {
      updateFeedCache((old) => ({
        ...old,
        pages: old.pages.map((page) => ({
          ...page,
          items: page.items.map((entry) => {
            if (entry.kind === 'feed_post' || entry.kind === 'media_news') {
              return entry
            }
            if (entry.id !== cardId) {
              return entry
            }
            return { ...entry, ...nextState }
          }),
        })),
      }))
    },
    [updateFeedCache],
  )

  const onFeedPostCommentsState = useCallback(
    (postId: number, nextState: { comments_count: number; comments_preview: FeedPostComment[] }) => {
      updateFeedCache((old) => ({
        ...old,
        pages: old.pages.map((page) => ({
          ...page,
          items: page.items.map((entry) => {
            if (entry.kind !== 'feed_post' || entry.id !== postId) {
              return entry
            }
            return { ...entry, ...nextState }
          }),
        })),
      }))
    },
    [updateFeedCache],
  )

  const onMediaNewsCommentsState = useCallback(
    (
      clusterId: number,
      nextState: { comments_count: number; comments_preview: MediaNewsComment[] },
    ) => {
      updateFeedCache((old) => ({
        ...old,
        pages: old.pages.map((page) => ({
          ...page,
          items: page.items.map((entry) => {
            if (entry.kind !== 'media_news' || entry.id !== clusterId) {
              return entry
            }
            return { ...entry, ...nextState }
          }),
        })),
      }))
    },
    [updateFeedCache],
  )

  const onFeedPostDeleted = useCallback(
    (postId: number) => {
      updateFeedCache((old) => ({
        ...old,
        pages: old.pages.map((page) => ({
          ...page,
          items: page.items.filter((entry) => entry.kind !== 'feed_post' || entry.id !== postId),
        })),
      }))
    },
    [updateFeedCache],
  )

  const onRefetchFeed = useCallback(async () => {
    await performHeadRefetch()
  }, [performHeadRefetch])

  return {
    feedKind,
    setFeedKind,
    excludeNews: excludeNewsPref,
    setExcludeNews,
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
  }
}
