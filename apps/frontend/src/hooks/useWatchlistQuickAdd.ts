import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useState } from 'react'

import { ApiError, formatApiDetail } from '../api/client'
import { postCreateWatchlistEntry } from '../api/profileApi'
import type { WatchlistEntryItem } from '../api/profileTypes'
import { clearMyProfileBundleCache } from '../lib/myProfileBundleCache'
import { safeHapticSuccess } from '../lib/safeHaptic'
import {
  bumpMyProfileWatchlistCount,
  invalidateUserWatchlistQueries,
  myProfileUserId,
  prependWatchlistEntryToCache,
} from '../lib/watchlistQueryCache'
import { buildWatchlistCreatePayload, type WatchlistBinding } from '../lib/watchlistBinding'

export type WatchlistQuickAddResult =
  | { ok: true; entry: WatchlistEntryItem }
  | { ok: false; error: string }

/**
 * One-tap «Позже»: builds the minimal watchlist payload from an already known title
 * and refreshes the caches the profile/watchlist surfaces rely on.
 */
export function useWatchlistQuickAdd() {
  const queryClient = useQueryClient()
  const [busy, setBusy] = useState(false)

  const add = useCallback(
    async (binding: WatchlistBinding): Promise<WatchlistQuickAddResult> => {
      const payload = buildWatchlistCreatePayload(binding)
      if (payload == null) {
        return { ok: false, error: 'Не удалось подготовить запись' }
      }
      setBusy(true)
      try {
        const entry = await postCreateWatchlistEntry(payload)
        const userId = myProfileUserId(queryClient)
        prependWatchlistEntryToCache(queryClient, userId, entry)
        bumpMyProfileWatchlistCount(queryClient, 1)
        clearMyProfileBundleCache()
        await invalidateUserWatchlistQueries(queryClient)
        void queryClient.invalidateQueries({ queryKey: ['watchlistOverlaps'] })
        safeHapticSuccess()
        return { ok: true, entry }
      } catch (e) {
        if (e instanceof ApiError) {
          if (e.status === 409) {
            const detail = formatApiDetail(e.detail).toLowerCase()
            if (detail.includes('movie card already exists')) {
              return { ok: false, error: 'У вас уже есть оценённая карточка для этой темы.' }
            }
            return { ok: false, error: 'Эта тема уже в списке «Позже».' }
          }
          return { ok: false, error: formatApiDetail(e.detail) }
        }
        return { ok: false, error: 'Не удалось добавить в список' }
      } finally {
        setBusy(false)
      }
    },
    [queryClient],
  )

  return { busy, add }
}
