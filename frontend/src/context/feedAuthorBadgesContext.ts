import { createContext } from 'react'

import type { StreakBatchItem } from '../api/streaksTypes'
import type { TasteQuizKnowledgeBatchItem } from '../api/tasteQuizTypes'
import type { WatchingNowBatchItem } from '../api/watchPartyTypes'

export type FeedAuthorBadgesDataValue = {
  knowledgeByOwnerId: Record<string, TasteQuizKnowledgeBatchItem>
  streakByUserId: Record<string, StreakBatchItem>
  watchingByUserId: Record<string, WatchingNowBatchItem>
}

export type FeedAuthorBadgesRegistrationValue = {
  registerCommentAuthors: (scopeKey: string, ids: readonly string[]) => void
}

export type FeedAuthorBadgesContextValue = FeedAuthorBadgesDataValue & FeedAuthorBadgesRegistrationValue

export const FeedAuthorBadgesDataContext = createContext<FeedAuthorBadgesDataValue | null>(null)
export const FeedAuthorBadgesRegistrationContext =
  createContext<FeedAuthorBadgesRegistrationValue | null>(null)

/** @deprecated use split contexts — kept for single-provider convenience typing */
export const FeedAuthorBadgesContext = createContext<FeedAuthorBadgesContextValue | null>(null)