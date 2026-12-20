import type { QueryClient } from '@tanstack/react-query'

import { getGlobalFeedPage } from '../api/cardApi'
import { getMyProfile } from '../api/profileApi'
import { globalFeedQueryKey } from '../feed/feedQueryKeys'
import { myProfileQueryKey } from './profileQueryKeys'

/** Prefetch tab targets before navigation — no UI spinners on revisit. */
export function prefetchPrimaryNavTargets(queryClient: QueryClient): void {
  if (queryClient.getQueryData(myProfileQueryKey()) == null) {
    void queryClient.prefetchQuery({
      queryKey: myProfileQueryKey(),
      queryFn: getMyProfile,
      staleTime: 2 * 60_000,
    })
  }

  void queryClient.prefetchInfiniteQuery({
    queryKey: globalFeedQueryKey('all'),
    initialPageParam: null,
    queryFn: async () =>
      getGlobalFeedPage({
        limit: 20,
        kind: 'all',
      }),
    staleTime: 2 * 60_000,
  })

  void import('../pages/CreateCardPage')
  void import('../pages/PublicProfilePage')
  void import('../pages/FeedPostDetailPage')
}
