import { useCallback, useMemo, useState } from 'react'
import { useNavigate } from 'react-router'
import { Sparkles } from 'lucide-react'

import {
  isYearRecapSeasonActive,
  readYearRecapFeedIntroSeen,
  writeYearRecapFeedIntroSeen,
  YEAR_RECAP_CAMPAIGN_YEAR,
} from '../../lib/yearRecapSeason'
import {
  useFeatureFlagsQuery,
  useMyYearRecapBannersQuery,
} from '../../hooks/useYearRecapQueries'

type YearRecapFeedNoticeProps = {
  className?: string
}

export function YearRecapFeedNotice({ className = '' }: YearRecapFeedNoticeProps) {
  const navigate = useNavigate()
  const featureFlagsQuery = useFeatureFlagsQuery()
  const flags = featureFlagsQuery.data?.flags
  const developerMode = featureFlagsQuery.data?.developer_mode === true
  const yearRecapEnabled = flags?.year_recap_enabled === true
  const bannersQuery = useMyYearRecapBannersQuery({
    enabled: yearRecapEnabled || developerMode,
  })
  const banner = bannersQuery.data?.items[0]
  const recapYear = banner?.year ?? YEAR_RECAP_CAMPAIGN_YEAR

  const [hiddenLocally, setHiddenLocally] = useState(false)
  const alreadySeen = useMemo(() => readYearRecapFeedIntroSeen(recapYear), [recapYear])

  const visible =
    !hiddenLocally &&
    (yearRecapEnabled || developerMode) &&
    banner != null &&
    isYearRecapSeasonActive(recapYear) &&
    !alreadySeen &&
    featureFlagsQuery.isSuccess

  const handleOpen = useCallback(() => {
    writeYearRecapFeedIntroSeen(recapYear)
    setHiddenLocally(true)
    void navigate(
      { pathname: '/profile', hash: '#profile-year-recap-card' },
      { state: { yearRecapHighlight: true } },
    )
  }, [navigate, recapYear])

  const handleDismiss = useCallback(() => {
    writeYearRecapFeedIntroSeen(recapYear)
    setHiddenLocally(true)
  }, [recapYear])

  if (!visible) return null

  return (
    <div
      className={`flex items-start gap-2.5 rounded-xl border border-[color-mix(in_srgb,var(--filmony-teal,#3d9b8f)_45%,var(--tgui--divider_color))] bg-[color-mix(in_srgb,var(--filmony-teal,#3d9b8f)_12%,var(--tgui--secondary_bg_color))] px-3 py-2.5 shadow-[0_4px_16px_-8px_rgba(0,0,0,0.35)] ${className}`.trim()}
    >
      <Sparkles
        className="mt-0.5 block size-4 shrink-0 text-(--filmony-teal,#3d9b8f)"
        strokeWidth={2.25}
        aria-hidden
      />
      <div className="min-w-0 flex-1">
        <p className="text-[12px] leading-snug font-semibold text-(--tgui--text_color)">
          Итоги {recapYear} уже в профиле
        </p>
        <p className="mt-0.5 text-[11px] leading-snug text-(--tgui--hint_color)">
          Открой колоду в первой карточке списка «Оценённые».
        </p>
        <FeedNoticeActions onOpen={handleOpen} onDismiss={handleDismiss} />
      </div>
    </div>
  )
}

function FeedNoticeActions({
  onOpen,
  onDismiss,
}: {
  onOpen: () => void
  onDismiss: () => void
}) {
  return (
    <div className="mt-2 flex gap-2">
      <button
        type="button"
        className="rounded-lg bg-(--filmony-teal,#3d9b8f) px-3 py-1.5 text-[11px] font-semibold text-(--filmony-ink,#0a0e14)"
        onClick={onOpen}
      >
        Посмотреть
      </button>
      <button
        type="button"
        className="rounded-lg px-2 py-1.5 text-[11px] text-(--tgui--hint_color)"
        onClick={onDismiss}
      >
        Позже
      </button>
    </div>
  )
}
