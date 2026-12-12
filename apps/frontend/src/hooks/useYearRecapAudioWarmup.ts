import { useEffect } from 'react'
import { useQueryClient } from '@tanstack/react-query'

import type { YearRecapResponse } from '../api/yearRecapTypes'
import { personalDeckSoundtrack, prefetchYearRecapSoundtrack } from '../lib/yearRecapMusic'
import { myYearRecapQueryKey, userYearRecapQueryKey } from '../lib/profileQueryKeys'

export function useYearRecapAudioWarmup(
  scope: { kind: 'me'; year: number | 'latest' } | { kind: 'user'; userId: string; year: number | 'latest' },
  data: YearRecapResponse | undefined,
): void {
  const queryClient = useQueryClient()

  useEffect(() => {
    const warm = (response: YearRecapResponse | undefined) => {
      if (response == null) return
      prefetchYearRecapSoundtrack(personalDeckSoundtrack(response.payload.slides))
    }

    warm(data)

    if (data != null) return

    const cached =
      scope.kind === 'me'
        ? queryClient.getQueryData<YearRecapResponse>(myYearRecapQueryKey(scope.year))
        : queryClient.getQueryData<YearRecapResponse>(
            userYearRecapQueryKey(scope.userId, scope.year),
          )
    warm(cached)
  }, [data, queryClient, scope])
}