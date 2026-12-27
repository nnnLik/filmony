import type { QueryClient } from '@tanstack/react-query'

import { globalFeedQueryRootKey } from '../feed/feedQueryKeys'
import { clearGlobalFeedCacheForUser } from './globalFeedCacheStorage'

/** After hide source / dismiss news item: refetch feed and drop cached first page. */
export async function invalidateGlobalFeedAfterNewsAction(
  queryClient: QueryClient,
  viewerUserId: string | null | undefined,
): Promise<void> {
  await queryClient.invalidateQueries({
    queryKey: globalFeedQueryRootKey,
    refetchType: 'active',
  })
  const uid = viewerUserId?.trim()
  if (uid != null && uid !== '') {
    await clearGlobalFeedCacheForUser(uid)
  }
}
