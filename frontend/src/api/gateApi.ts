import { apiJson } from './client'

export type GateStatus = {
  gate_request_id: string
  telegram_user_id: number
  username: string | null
  first_name: string | null
  last_name: string | null
  photo_url: string | null
  language_code: string | null
  cool_requested_at: string | null
}

export type GateAccessRequestItem = {
  id: string
  telegram_user_id: number
  username: string | null
  first_name: string | null
  last_name: string | null
  photo_url: string | null
  language_code: string | null
  cool_requested_at: string | null
  created_at: string
}

export type GateAccessRequestListResponse = {
  items: GateAccessRequestItem[]
}

export function displayNameFromGateStatus(
  status: Pick<GateStatus, 'first_name' | 'last_name' | 'username'>,
): string | undefined {
  const full = [status.first_name, status.last_name].filter(Boolean).join(' ').trim()
  if (full) {
    return full
  }
  const username = status.username?.trim()
  return username || undefined
}

export async function fetchGateStatus(): Promise<GateStatus> {
  return apiJson<GateStatus>('/api/gate/status')
}

export async function requestGateCool(): Promise<GateStatus> {
  return apiJson<GateStatus>('/api/gate/request-cool', { method: 'POST' })
}

export async function listPendingGateAccessRequests(): Promise<GateAccessRequestListResponse> {
  return apiJson<GateAccessRequestListResponse>('/api/me/gate-access-requests')
}

export async function approveGateAccessRequest(gateRequestId: string): Promise<void> {
  await apiJson(`/api/me/gate-access-requests/${encodeURIComponent(gateRequestId)}/approve`, {
    method: 'POST',
  })
}