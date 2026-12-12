import { apiFetch, apiJson, ApiError, readErrorDetail } from './client'
import type { WatchPartySlugResolve, WatchPartySnapshot } from './watchPartyTypes'

/** Resolve invite deep link to party id (legacy watch-party invites redirect to film page). */
export async function resolveWatchPartyBySlug(inviteSlug: string): Promise<WatchPartySlugResolve> {
  return apiJson<WatchPartySlugResolve>(`/api/watch-parties/by-slug/${encodeURIComponent(inviteSlug)}`)
}

export async function getWatchParty(partyId: string): Promise<WatchPartySnapshot> {
  return apiJson<WatchPartySnapshot>(`/api/watch-parties/${partyId}`)
}

export async function joinWatchParty(partyId: string): Promise<void> {
  const res = await apiFetch(`/api/watch-parties/${partyId}/join`, { method: 'POST' })
  if (!res.ok) {
    throw new ApiError(res.status, await readErrorDetail(res))
  }
}