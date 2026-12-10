import { apiJson } from './client'
import type {
  DeveloperMode,
  FeatureFlagsResponse,
  YearRecapBannerListResponse,
  YearRecapResponse,
  YearRecapVisibilityResponse,
} from './yearRecapTypes'

export async function getMyYearRecap(year: number): Promise<YearRecapResponse> {
  return apiJson<YearRecapResponse>(`/api/me/year-recap/${encodeURIComponent(String(year))}`)
}

export async function getMyLatestYearRecap(): Promise<YearRecapResponse> {
  return apiJson<YearRecapResponse>('/api/me/year-recap/latest')
}

export async function getMyYearRecapBanners(): Promise<YearRecapBannerListResponse> {
  return apiJson<YearRecapBannerListResponse>('/api/me/year-recap/banners')
}

export async function setMyYearRecapVisibility(
  year: number,
  hidden: boolean,
): Promise<YearRecapVisibilityResponse> {
  return apiJson<YearRecapVisibilityResponse>(
    `/api/me/year-recap/${encodeURIComponent(String(year))}/visibility`,
    { method: 'PATCH', body: JSON.stringify({ hidden }) },
  )
}

export async function getUserYearRecap(
  userId: string,
  year: number,
): Promise<YearRecapResponse> {
  return apiJson<YearRecapResponse>(
    `/api/users/${encodeURIComponent(userId)}/year-recap/${encodeURIComponent(String(year))}`,
  )
}

export async function getUserLatestYearRecap(userId: string): Promise<YearRecapResponse> {
  return apiJson<YearRecapResponse>(
    `/api/users/${encodeURIComponent(userId)}/year-recap/latest`,
  )
}

export async function getMyDeveloperMode(): Promise<DeveloperMode> {
  return apiJson<DeveloperMode>('/api/me/developer-mode')
}

export async function setMyDeveloperMode(enabled: boolean): Promise<DeveloperMode> {
  return apiJson<DeveloperMode>('/api/me/developer-mode', {
    method: 'PATCH',
    body: JSON.stringify({ enabled }),
  })
}

export async function getMyFeatureFlags(): Promise<FeatureFlagsResponse> {
  return apiJson<FeatureFlagsResponse>('/api/me/feature-flags')
}
