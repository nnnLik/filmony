import { startGlobalFeedCacheHydration } from './globalFeedCacheHydration'
import { readAccessToken, readAuthSessionFlag } from './filmonySession'

/**
 * Start cache hydration and idle chunk preloads as early as possible.
 * Bundle size is not a concern — prioritize time-to-interactive.
 */
export function warmAppCachesOnBoot(): void {
  startGlobalFeedCacheHydration()

  if (!readAuthSessionFlag() || !readAccessToken()) {
    return
  }

  const prefetch = () => {
    void import('../pages/PublicProfilePage')
    void import('../pages/CreateCardPage')
    void import('../pages/FeedPostDetailPage')
  }

  if (typeof requestIdleCallback === 'function') {
    requestIdleCallback(prefetch, { timeout: 2000 })
  } else {
    setTimeout(prefetch, 0)
  }
}