import { useEffect, useMemo, useState, type ReactNode } from 'react'
import { useQuery } from '@tanstack/react-query'

import { useAuthStatus } from '../auth/useAuthStatus'
import { MentionProfileLookupProvider } from '../context/MentionProfileLookupProvider'
import { communityMembersQueryKey, loadCommunityMembers } from '../lib/communityMembers'
import { authorLikeToMentionRow } from '../lib/mentionProfileLookupUtils'
import { subscriptionToMentionRow } from '../lib/subscriptionToMentionRow'
import { readMyProfileBundleCache } from '../lib/myProfileBundleCache'
import { scheduleIdleWork } from '../lib/scheduleIdleWork'

/**
 * Регистрирует профили друзей сообщества и кэша своего профиля, чтобы @упоминания
 * в ленте/черновиках могли показать username и вести на `/u/:id`.
 */
export function MentionProfileLookupBootstrap({ children }: { children: ReactNode }) {
  const auth = useAuthStatus()
  const myUserId = auth.kind === 'ready' ? (readMyProfileBundleCache()?.profile.id ?? null) : null
  const [deferReady, setDeferReady] = useState(false)

  useEffect(() => {
    scheduleIdleWork(() => {
      queueMicrotask(() => {
        setDeferReady(true)
      })
    })
  }, [])

  const followingQuery = useQuery({
    queryKey: communityMembersQueryKey,
    queryFn: () => loadCommunityMembers(),
    enabled: myUserId != null && deferReady,
    staleTime: 60_000,
  })

  const value = useMemo(() => {
    const rows = []
    const bundle = readMyProfileBundleCache()
    if (bundle?.profile != null) {
      rows.push(authorLikeToMentionRow(bundle.profile))
    }
    for (const it of followingQuery.data ?? []) {
      rows.push(subscriptionToMentionRow(it))
    }
    return rows
  }, [followingQuery.data])

  return <MentionProfileLookupProvider value={value}>{children}</MentionProfileLookupProvider>
}
