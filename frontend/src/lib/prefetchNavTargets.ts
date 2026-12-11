import type { QueryClient } from '@tanstack/react-query'

import { getGlobalFeedPage, getMovieCardFeedPage } from '../api/cardApi'
import { getMyProfile } from '../api/profileApi'
import { globalFeedQueryKey } from '../feed/feedQueryKeys'
import { readGlobalFeedHideMine } from './globalFeedHideMine'
import { readMyProfileBundleCache } from './myProfileBundleCache'
import { myProfileQueryKey } from './profileQueryKeys'

function viewerUserIdFromCache(): string | null {
  const bundle = readMyProfileBundleCache()
  const id = bundle?.profile?.id
  return typeof id === 'number' ? String(id) : null
}

/** Prefetch tab targets before navigation — no UI spinners on revisit. */
export function prefetchPrimaryNavTargets(queryClient: QueryClient): void {
  const uid = viewerUserIdFromCache()
  const excludeOwn = readGlobalFeedHideMine(uid)

  if (queryClient.getQueryData(myProfileQueryKey()) == null) {
    void queryClient.prefetchQuery({
      queryKey: myProfileQueryKey(),
      queryFn: getMyProfile,
      staleTime: 2 * 60_000,
    })
  }

  if (queryClient.getQueryData(globalFeedQueryKey('for_you', excludeOwn)) == null) {
    void queryClient.prefetchInfiniteQuery({
      queryKey: globalFeedQueryKey('for_you', excludeOwn),
      initialPageParam: null,
      queryFn: async () =>
        getMovieCardFeedPage({
          limit: 20,
        }),
      staleTime: 2 * 60_000,
    })
  }

  void queryClient.prefetchInfiniteQuery({
    queryKey: globalFeedQueryKey('all', excludeOwn),
    initialPageParam: null,
    queryFn: async () =>
      getGlobalFeedPage({
        limit: 20,
        kind: 'all',
        excludeOwn,
      }),
    staleTime: 2 * 60_000,
  })

  void import('../pages/CreateCardPage')
  void import('../pages/PublicProfilePage')
  void import('../pages/FeedPostDetailPage')
}