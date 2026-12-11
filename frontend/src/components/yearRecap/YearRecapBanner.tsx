import { useCallback, useMemo } from 'react'
import { useNavigate } from 'react-router'

import {
  useFeatureFlagsQuery,
  useMyYearRecapBannersQuery,
} from '../../hooks/useYearRecapQueries'
import { unlockYearRecapAutoplay } from '../../lib/yearRecapAutoplay'

type YearRecapBannerProps = {
  /** Own profile or another user's profile. */
  variant: 'own' | 'public'
  userId?: string
  className?: string
}

const DISMISS_PREFIX = 'year_recap_dismissed_'

export function YearRecapBanner({ variant, userId, className }: YearRecapBannerProps) {
  const navigate = useNavigate()
  const featureFlagsQuery = useFeatureFlagsQuery()
  const yearRecapEnabled = featureFlagsQuery.data?.flags.year_recap_enabled === true
  const yearRecapPublicEnabled =
    featureFlagsQuery.data?.flags.year_recap_public_enabled === true
  const bannersQuery = useMyYearRecapBannersQuery({
    enabled: variant === 'own' && yearRecapEnabled,
  })
  const banner = bannersQuery.data?.items[0]

  const dismissed = useMemo(() => {
    if (banner == null) return true
    try {
      return localStorage.getItem(`${DISMISS_PREFIX}${banner.year}`) === '1'
    } catch {
      return false
    }
  }, [banner])

  const handleOpen = useCallback(() => {
    unlockYearRecapAutoplay()
    if (variant === 'public') {
      const targetUserId = userId?.trim() ?? ''
      if (targetUserId === '') return
      void navigate(`/u/${encodeURIComponent(targetUserId)}/year/latest`)
      return
    }
    if (banner == null) return
    void navigate(`/me/year/${banner.year}`)
  }, [banner, navigate, userId, variant])

  const handleDismiss = useCallback(() => {
    if (banner == null) return
    try {
      localStorage.setItem(`${DISMISS_PREFIX}${banner.year}`, '1')
    } catch {
      // storage may be unavailable
    }
    void bannersQuery.refetch()
  }, [banner, bannersQuery])

  if (variant === 'own' && (!yearRecapEnabled || banner == null || dismissed)) {
    return null
  }

  if (variant === 'public' && !yearRecapPublicEnabled) {
    return null
  }

  if (variant === 'public') {
    return (
      <button
        type="button"
        className={`w-full rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) px-4 py-3 text-left ${className ?? ''}`}
        onClick={handleOpen}
      >
        <p className="text-sm font-medium text-(--tgui--text_color)">Итоги года</p>
        <p className="mt-1 text-sm text-(--tgui--hint_color)">
          Посмотреть годовой recap этого пользователя
        </p>
      </button>
    )
  }

  if (banner == null) {
    return null
  }

  return (
    <div
      className={`rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) px-4 py-3 text-left ${className ?? ''}`}
    >
      <p className="text-sm font-medium text-(--tgui--text_color)">Итоги года {banner.year}</p>
      <p className="mt-1 text-lg font-semibold text-(--tgui--link_color)">{banner.archetype_title}</p>
      {banner.top_film_title != null ? (
        <p className="mt-1 text-sm text-(--tgui--hint_color)">
          «{banner.top_film_title}»
          {banner.top_film_rating != null ? ` · ${banner.top_film_rating.toFixed(0)}` : ''}
        </p>
      ) : null}
      <div className="mt-3 flex gap-2">
        <button
          type="button"
          className="flex-1 rounded-xl bg-(--tgui--button_color) px-3 py-2 text-sm font-semibold text-(--tgui--button_text_color)"
          onClick={handleOpen}
        >
          Смотреть итоги
        </button>
        <button
          type="button"
          className="rounded-xl border border-(--tgui--divider_color) px-3 py-2 text-sm text-(--tgui--hint_color)"
          onClick={handleDismiss}
        >
          Скрыть
        </button>
      </div>
    </div>
  )
}
