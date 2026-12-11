import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useLayoutEffect } from 'react'

import {
  applyAppBootstrapToQueryClient,
  consumeAppBootstrap,
  peekAppBootstrap,
} from '../lib/appBootstrapHydration'
import { prefetchPrimaryNavTargets } from '../lib/prefetchNavTargets'
import { useAuthStatus } from './useAuthStatus'

/** After auth, prefetch tab data and warm route chunks — avoids revisit loaders. */
export function AuthWarmQueries() {
  const auth = useAuthStatus()
  const queryClient = useQueryClient()

  useLayoutEffect(() => {
    if (auth.kind !== 'ready') {
      return
    }
    const payload = consumeAppBootstrap() ?? peekAppBootstrap()
    if (payload != null) {
      applyAppBootstrapToQueryClient(queryClient, payload)
    }
  }, [auth.kind, queryClient])

  useEffect(() => {
    if (auth.kind !== 'ready') {
      return
    }
    prefetchPrimaryNavTargets(queryClient)
  }, [auth.kind, queryClient])

  return null
}