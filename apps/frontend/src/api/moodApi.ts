import { apiJson } from './client'

export type MoodRecommendationItem = {
  film_id: number
  title: string
  year: number | null
  poster_url: string | null
  palette: { dominant: string | null; accent: string | null; muted: string | null } | null
  filmony_avg: number
  source: 'watchlist' | 'catalog'
}

export type MoodRecommendationsResponse = {
  items: MoodRecommendationItem[]
}

export async function getMoodRecommendations(
  mood: 'laugh' | 'think' | 'scare',
  limit = 10,
): Promise<MoodRecommendationsResponse> {
  const params = new URLSearchParams({ mood, limit: String(limit) })
  return apiJson<MoodRecommendationsResponse>(`/api/recommendations/mood?${params.toString()}`)
}
