import { createContext } from 'react'

import type { StreakBatchItem } from '../api/streaksTypes'

export type FeedAuthorBadgesDataValue = {
  streakByUserId: Record<string, StreakBatchItem>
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
