import { useQueryClient } from '@tanstack/react-query'
import { useCallback } from 'react'

import { deleteMovieCard } from '../api/cardApi'
import { invalidateProfileAggregates } from '../lib/invalidateProfileAggregates'

/** Aligns with `--dur-base` in `styles/tokens.css`. */
export const MOTION_DISSOLVE_MS = 250

export async function waitForMotionDissolve(): Promise<void> {
  if (
    typeof window !== 'undefined' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  ) {
    return
  }
  await new Promise<void>((resolve) => {
    window.setTimeout(resolve, MOTION_DISSOLVE_MS)
  })
}

export function useRemoveMovieCard() {
  const queryClient = useQueryClient()

  return useCallback(
    async (cardId: number, options?: { awaitDissolve?: boolean }) => {
      if (options?.awaitDissolve === true) {
        await waitForMotionDissolve()
      }
      await deleteMovieCard(cardId)
      invalidateProfileAggregates(queryClient)
    },
    [queryClient],
  )
}
