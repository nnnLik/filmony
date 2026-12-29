import { apiJson } from './client'
import type { ProfileStreakResponse, StreakBatchResponse } from './streaksTypes'

export async function batchRatingStreaks(userIds: string[]): Promise<StreakBatchResponse> {
  return apiJson<StreakBatchResponse>('/api/streaks/batch', {
    method: 'POST',
    body: JSON.stringify({
      user_ids: userIds,
    }),
  })
}

function clientTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
}

export async function getProfileStreak(): Promise<ProfileStreakResponse> {
  return apiJson<ProfileStreakResponse>('/api/profile/streak', {
    headers: { 'X-Timezone': clientTimezone() },
  })
}
