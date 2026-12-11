import { useContext, useMemo } from 'react'

import {
  FeedAuthorBadgesDataContext,
  FeedAuthorBadgesRegistrationContext,
  type FeedAuthorBadgesContextValue,
} from '../context/feedAuthorBadgesContext'

function useAuthorBadgesParts(): FeedAuthorBadgesContextValue | null {
  const data = useContext(FeedAuthorBadgesDataContext)
  const registration = useContext(FeedAuthorBadgesRegistrationContext)
  return useMemo(() => {
    if (data == null || registration == null) {
      return null
    }
    return { ...data, ...registration }
  }, [data, registration])
}

export function useFeedAuthorBadges(): FeedAuthorBadgesContextValue {
  const context = useAuthorBadgesParts()
  if (context == null) {
    throw new Error('useFeedAuthorBadges must be used within FeedAuthorBadgesProvider')
  }
  return context
}

export function useOptionalFeedAuthorBadges(): FeedAuthorBadgesContextValue | null {
  return useAuthorBadgesParts()
}

/** Badge maps only — avoids re-renders when comment-author registration changes. */
export function useFeedAuthorBadgesData() {
  const data = useContext(FeedAuthorBadgesDataContext)
  if (data == null) {
    throw new Error('useFeedAuthorBadgesData must be used within FeedAuthorBadgesProvider')
  }
  return data
}

export function useFeedAuthorBadgesRegistration() {
  const registration = useContext(FeedAuthorBadgesRegistrationContext)
  if (registration == null) {
    throw new Error('useFeedAuthorBadgesRegistration must be used within FeedAuthorBadgesProvider')
  }
  return registration
}