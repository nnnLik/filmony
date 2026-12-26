import { useContext, useEffect, useMemo } from 'react'

import {
  FeedAuthorBadgesDataContext,
  FeedAuthorBadgesRegistrationContext,
} from '../context/feedAuthorBadgesContext'
import type { StreakBatchItem } from '../api/streaksTypes'
import { useRatingStreaksOfUsers } from './useRatingStreaksOfUsers'

type UseFeedCardAuthorBadgesArgs = {
  scopeKey: string
  streakUserIds: readonly string[]
  panelCommentAuthorIds: readonly string[]
}

type FeedCardAuthorBadgesResult = {
  streakByUserId: Record<string, StreakBatchItem>
}

/**
 * Uses page-level FeedAuthorBadgesProvider when present; falls back to local batch hooks elsewhere
 * (profile lists, post detail) so cards keep working without changing those pages.
 */
export function useFeedCardAuthorBadges({
  scopeKey,
  streakUserIds,
  panelCommentAuthorIds,
}: UseFeedCardAuthorBadgesArgs): FeedCardAuthorBadgesResult {
  const providerData = useContext(FeedAuthorBadgesDataContext)
  const providerRegistration = useContext(FeedAuthorBadgesRegistrationContext)
  const hasProvider = providerData != null && providerRegistration != null

  const localStreakUserIds = useMemo(
    () => [...new Set([...streakUserIds, ...panelCommentAuthorIds].filter((id) => id.trim() !== ''))].sort(),
    [panelCommentAuthorIds, streakUserIds],
  )

  const { streakByUserId: localStreakByUserId } = useRatingStreaksOfUsers(localStreakUserIds, {
    enabled: !hasProvider && localStreakUserIds.length > 0,
  })

  useEffect(() => {
    if (!hasProvider || providerRegistration == null) {
      return
    }
    providerRegistration.registerCommentAuthors(scopeKey, panelCommentAuthorIds)
    return () => {
      providerRegistration.registerCommentAuthors(scopeKey, [])
    }
  }, [hasProvider, panelCommentAuthorIds, providerRegistration, scopeKey])

  if (hasProvider && providerData != null) {
    return {
      streakByUserId: providerData.streakByUserId,
    }
  }

  return {
    streakByUserId: localStreakByUserId,
  }
}
