import { useContext, useEffect, useMemo } from 'react'

import {
  FeedAuthorBadgesDataContext,
  FeedAuthorBadgesRegistrationContext,
} from '../context/feedAuthorBadgesContext'
import type { StreakBatchItem } from '../api/streaksTypes'
import type { TasteQuizKnowledgeBatchItem } from '../api/tasteQuizTypes'
import { useRatingStreaksOfUsers } from './useRatingStreaksOfUsers'
import { useTasteQuizKnowledgeOfUsers } from './useTasteQuizKnowledgeOfUsers'

type UseFeedCardAuthorBadgesArgs = {
  scopeKey: string
  tasteQuizOwnerIds: readonly string[]
  streakUserIds: readonly string[]
  panelCommentAuthorIds: readonly string[]
}

type FeedCardAuthorBadgesResult = {
  knowledgeByOwnerId: Record<string, TasteQuizKnowledgeBatchItem>
  streakByUserId: Record<string, StreakBatchItem>
}

/**
 * Uses page-level FeedAuthorBadgesProvider when present; falls back to local batch hooks elsewhere
 * (profile lists, post detail) so cards keep working without changing those pages.
 */
export function useFeedCardAuthorBadges({
  scopeKey,
  tasteQuizOwnerIds,
  streakUserIds,
  panelCommentAuthorIds,
}: UseFeedCardAuthorBadgesArgs): FeedCardAuthorBadgesResult {
  const providerData = useContext(FeedAuthorBadgesDataContext)
  const providerRegistration = useContext(FeedAuthorBadgesRegistrationContext)
  const hasProvider = providerData != null && providerRegistration != null

  const localTasteQuizOwnerIds = useMemo(
    () => [...new Set([...tasteQuizOwnerIds, ...panelCommentAuthorIds].filter((id) => id.trim() !== ''))].sort(),
    [panelCommentAuthorIds, tasteQuizOwnerIds],
  )
  const localStreakUserIds = useMemo(
    () => [...new Set([...streakUserIds, ...panelCommentAuthorIds].filter((id) => id.trim() !== ''))].sort(),
    [panelCommentAuthorIds, streakUserIds],
  )

  const { knowledgeByOwnerId: localKnowledgeByOwnerId } = useTasteQuizKnowledgeOfUsers(
    localTasteQuizOwnerIds,
    { enabled: !hasProvider && localTasteQuizOwnerIds.length > 0 },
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
      knowledgeByOwnerId: providerData.knowledgeByOwnerId,
      streakByUserId: providerData.streakByUserId,
    }
  }

  return {
    knowledgeByOwnerId: localKnowledgeByOwnerId,
    streakByUserId: localStreakByUserId,
  }
}