import type { QueryClient } from '@tanstack/react-query'

import { getGlobalFeedPage } from '../api/cardApi'
import { getMyProfile } from '../api/profileApi'
import { globalFeedQueryKey } from '../feed/feedQueryKeys'
import { readGlobalFeedExcludeNews } from './globalFeedExcludeNews'
import { readMyProfileBundleCache } from './myProfileBundleCache'
import { myProfileQueryKey } from './profileQueryKeys'

function viewerUserIdFromProfileCache(): string | null {
  const bundle = readMyProfileBundleCache()
  const profile = bundle?.profile
  if (profile == null || typeof profile.id !== 'string') {
    return null
  }
  return profile.id
}

/** Prefetch tab targets before navigation — no UI spinners on revisit. */
export function prefetchPrimaryNavTargets(queryClient: QueryClient): void {
  if (queryClient.getQueryData(myProfileQueryKey()) == null) {
    void queryClient.prefetchQuery({
      queryKey: myProfileQueryKey(),
      queryFn: getMyProfile,
      staleTime: 2 * 60_000,
    })
  }

  const viewerUserId = viewerUserIdFromProfileCache()
  const excludeNews = readGlobalFeedExcludeNews(viewerUserId)

  void queryClient.prefetchInfiniteQuery({
    queryKey: globalFeedQueryKey('all', excludeNews),
    initialPageParam: null,
    queryFn: async () =>
      getGlobalFeedPage({
        limit: 20,
        kind: 'all',
        excludeNews,
      }),
    staleTime: 2 * 60_000,
  })

  void import('../pages/CreateCardPage')
  void import('../pages/PublicProfilePage')
  void import('../pages/FeedPostDetailPage')
}
