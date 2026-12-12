import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'

import {
  getMyDeveloperMode,
  getMyFeatureFlags,
  getMyLatestYearRecap,
  getMyYearRecap,
  getMyYearRecapBanners,
  getUserLatestYearRecap,
  getUserYearRecap,
  setMyDeveloperMode,
} from '../api/yearRecapApi'
import type {
  DeveloperMode,
  FeatureFlagsResponse,
  YearRecapBannerListResponse,
  YearRecapResponse,
} from '../api/yearRecapTypes'
import { useAuthStatus } from '../auth/useAuthStatus'
import {
  myDeveloperModeQueryKey,
  myFeatureFlagsQueryKey,
  myYearRecapBannersQueryKey,
  myYearRecapQueryKey,
  userYearRecapQueryKey,
} from '../lib/profileQueryKeys'

export function useMyYearRecapQuery(year: number | 'latest', options?: { enabled?: boolean }) {
  const auth = useAuthStatus()
  const enabled = (options?.enabled ?? true) && auth.kind === 'ready'

  return useQuery<YearRecapResponse, Error>({
    queryKey: myYearRecapQueryKey(year),
    queryFn: () => (year === 'latest' ? getMyLatestYearRecap() : getMyYearRecap(year)),
    enabled,
    staleTime: 10 * 60_000,
    gcTime: 30 * 60_000,
    retry: false,
  })
}

export function useUserYearRecapQuery(
  userId: string,
  year: number | 'latest',
  options?: { enabled?: boolean },
) {
  const enabled = (options?.enabled ?? true) && userId !== ''

  return useQuery<YearRecapResponse, Error>({
    queryKey: userYearRecapQueryKey(userId, year),
    queryFn: () =>
      year === 'latest' ? getUserLatestYearRecap(userId) : getUserYearRecap(userId, year),
    enabled,
    staleTime: 10 * 60_000,
    gcTime: 30 * 60_000,
    retry: false,
  })
}

export function useMyYearRecapBannersQuery(options?: { enabled?: boolean }) {
  const auth = useAuthStatus()
  const enabled = (options?.enabled ?? true) && auth.kind === 'ready'

  return useQuery<YearRecapBannerListResponse, Error>({
    queryKey: myYearRecapBannersQueryKey(),
    queryFn: getMyYearRecapBanners,
    enabled,
    staleTime: 10 * 60_000,
    gcTime: 30 * 60_000,
    retry: false,
  })
}

export function useDeveloperModeQuery(options?: { enabled?: boolean }) {
  const auth = useAuthStatus()
  const enabled = (options?.enabled ?? true) && auth.kind === 'ready'

  return useQuery<DeveloperMode, Error>({
    queryKey: myDeveloperModeQueryKey(),
    queryFn: getMyDeveloperMode,
    enabled,
    staleTime: 60_000,
    gcTime: 10 * 60_000,
    retry: false,
  })
}

export function useSetDeveloperModeMutation() {
  const queryClient = useQueryClient()

  return useMutation<DeveloperMode, Error, boolean>({
    mutationFn: setMyDeveloperMode,
    onSuccess: (data) => {
      queryClient.setQueryData(myDeveloperModeQueryKey(), data)
      void queryClient.invalidateQueries({ queryKey: myFeatureFlagsQueryKey() })
      void queryClient.invalidateQueries({ queryKey: myYearRecapBannersQueryKey() })
    },
  })
}

export function useFeatureFlagsQuery(options?: { enabled?: boolean }) {
  const auth = useAuthStatus()
  const enabled = (options?.enabled ?? true) && auth.kind === 'ready'

  return useQuery<FeatureFlagsResponse, Error>({
    queryKey: myFeatureFlagsQueryKey(),
    queryFn: getMyFeatureFlags,
    enabled,
    staleTime: 30_000,
    gcTime: 10 * 60_000,
    retry: false,
  })
}
