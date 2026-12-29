import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useState } from 'react'

import { ApiError, formatApiDetail } from '../api/client'
import { postCreateWatchlistEntry } from '../api/profileApi'
import type { WatchlistEntryItem } from '../api/profileTypes'
import { copy } from '../lib/copy/ru'
import { clearMyProfileBundleCache } from '../lib/myProfileBundleCache'
import {
  applyOptimisticWatchlistAdd,
  buildOptimisticWatchlistEntry,
  cancelQueriesForRoots,
  invalidateAfterWatchlistMutation,
  isLikelyNetworkError,
  nextOptimisticWatchlistEntryId,
  reconcileWatchlistEntryAfterCreate,
  restoreQueries,
  snapshotQueries,
  watchlistMutationSnapshotRoots,
} from '../lib/optimisticQueryCache'
import { safeHapticSuccess } from '../lib/safeHaptic'
import { myProfileUserId } from '../lib/watchlistQueryCache'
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
      const userId = myProfileUserId(queryClient)
      setBusy(true)
      const tempEntryId = nextOptimisticWatchlistEntryId()
      let cacheSnapshot: ReturnType<typeof snapshotQueries> | null = null
      if (userId !== '') {
        const optimisticEntry = buildOptimisticWatchlistEntry(payload, binding, tempEntryId)
        await cancelQueriesForRoots(queryClient, watchlistMutationSnapshotRoots)
        cacheSnapshot = snapshotQueries(queryClient, watchlistMutationSnapshotRoots)
        applyOptimisticWatchlistAdd(queryClient, userId, optimisticEntry)
      }
      try {
        const entry = await postCreateWatchlistEntry(payload)
        if (userId !== '') {
          reconcileWatchlistEntryAfterCreate(queryClient, userId, tempEntryId, entry)
          clearMyProfileBundleCache()
          await invalidateAfterWatchlistMutation(queryClient)
        }
        safeHapticSuccess()
        return { ok: true, entry }
      } catch (e) {
        if (cacheSnapshot != null) {
          restoreQueries(queryClient, cacheSnapshot)
        }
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
        if (isLikelyNetworkError(e)) {
          return { ok: false, error: copy.states.error.network }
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
