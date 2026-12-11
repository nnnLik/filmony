import { useMemo } from 'react'

import {
  isYearRecapSeasonActive,
  YEAR_RECAP_CAMPAIGN_YEAR,
} from '../lib/yearRecapSeason'
import {
  useFeatureFlagsQuery,
  useMyYearRecapBannersQuery,
} from './useYearRecapQueries'

type UseYearRecapProfileCardArgs = {
  variant: 'own' | 'public'
  profileUserId: string
}

export type YearRecapProfileCardConfig = {
  visible: boolean
  year: number
  href: string
}

export function useYearRecapProfileCard({
  variant,
  profileUserId,
}: UseYearRecapProfileCardArgs): YearRecapProfileCardConfig {
  const featureFlagsQuery = useFeatureFlagsQuery()
  const flags = featureFlagsQuery.data?.flags
  const developerMode = featureFlagsQuery.data?.developer_mode === true
  const yearRecapEnabled = flags?.year_recap_enabled === true
  const yearRecapPublicEnabled = flags?.year_recap_public_enabled === true

  const bannersQuery = useMyYearRecapBannersQuery({
    enabled: variant === 'own' && (yearRecapEnabled || developerMode),
  })
  const banner = bannersQuery.data?.items[0]

  return useMemo(() => {
    const year = banner?.year ?? YEAR_RECAP_CAMPAIGN_YEAR
    if (!isYearRecapSeasonActive(year)) {
      return { visible: false, year, href: '' }
    }

    if (variant === 'own') {
      if (!(yearRecapEnabled || developerMode) || banner == null) {
        return { visible: false, year, href: '' }
      }
      return {
        visible: true,
        year: banner.year,
        href: `/me/year/${banner.year}`,
      }
    }

    const trimmedId = profileUserId.trim()
    if (trimmedId === '') {
      return { visible: false, year, href: '' }
    }
    if (!(yearRecapPublicEnabled || developerMode)) {
      return { visible: false, year, href: '' }
    }
    return {
      visible: true,
      year,
      href: `/u/${encodeURIComponent(trimmedId)}/year/latest`,
    }
  }, [
    banner,
    developerMode,
    profileUserId,
    variant,
    yearRecapEnabled,
    yearRecapPublicEnabled,
  ])
}