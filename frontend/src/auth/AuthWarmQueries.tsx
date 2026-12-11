import { useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'

import { prefetchPrimaryNavTargets } from '../lib/prefetchNavTargets'
import { useAuthStatus } from './useAuthStatus'

/** After auth, prefetch tab data and warm route chunks — avoids revisit loaders. */
export function AuthWarmQueries() {
  const auth = useAuthStatus()
  const queryClient = useQueryClient()

  useEffect(() => {
    if (auth.kind !== 'ready') {
      return
    }
    prefetchPrimaryNavTargets(queryClient)
  }, [auth.kind, queryClient])

  return null
}