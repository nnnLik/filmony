import type { QueryClient } from '@tanstack/react-query'

import type { MyProfile } from '../api/profileTypes'
import { writeMyProfileBundleCache } from './myProfileBundleCache'
import { myProfileQueryKey } from './profileQueryKeys'

export type AppBootstrapPayload = {
  profile: MyProfile
}

let pendingBootstrap: AppBootstrapPayload | null = null

export function storeAppBootstrap(payload: AppBootstrapPayload): void {
  pendingBootstrap = payload
  applyAppBootstrapSyncCaches(payload)
}

export function peekAppBootstrap(): AppBootstrapPayload | null {
  return pendingBootstrap
}

export function consumeAppBootstrap(): AppBootstrapPayload | null {
  const payload = pendingBootstrap
  pendingBootstrap = null
  return payload
}

export function applyAppBootstrapSyncCaches(payload: AppBootstrapPayload): void {
  writeMyProfileBundleCache(payload.profile, null)
}

export function applyAppBootstrapToQueryClient(
  queryClient: QueryClient,
  payload: AppBootstrapPayload,
): void {
  queryClient.setQueryData(myProfileQueryKey(), payload.profile)
}

export function parseAppBootstrapJson(body: { profile: MyProfile }): AppBootstrapPayload {
  return {
    profile: body.profile,
  }
}