import { useNavigate } from 'react-router'

import type { MonthlyRecap } from '../../api/profileTypes'
import { useCountUp } from '../../hooks/useCountUp'
import { navigateWithViewTransition } from '../../lib/viewTransitionNavigate'

export type ProfileRecapTileProps = {
  recap: MonthlyRecap | null | undefined
  className?: string
}

function recapTitle(recap: MonthlyRecap | null | undefined): string {
  const currentYear = new Date().getFullYear()
  if (currentYear === 2026) {
    return 'Итоги 2026'
  }
  const year = recap != null && Number.isFinite(recap.year) ? recap.year : currentYear
  return `Итоги ${year}`
}

function recapHref(recap: MonthlyRecap | null | undefined): string {
  if (
    recap != null &&
    Number.isInteger(recap.year) &&
    recap.year >= 1 &&
    Number.isInteger(recap.month) &&
    recap.month >= 1 &&
    recap.month <= 12
  ) {
    return `/me/recap/${recap.year}/${recap.month}`
  }
  return '/me/recap/latest'
}

export function ProfileRecapTile({ recap, className = '' }: ProfileRecapTileProps) {
  const navigate = useNavigate()
  const title = recapTitle(recap)
  const href = recapHref(recap)
  const totalRated = recap != null && Number.isFinite(recap.total_rated) ? recap.total_rated : 0
  const averageRating =
    recap != null && Number.isFinite(recap.average_rating) ? recap.average_rating : 0
  const countedRated = useCountUp(totalRated)
  const countedAverage = useCountUp(averageRating)
  const shownRated = Math.round(countedRated)
  const shownAverage = countedAverage.toFixed(1)

  return (
    <button
      type="button"
      className={`mx-auto flex w-full max-w-sm overflow-hidden rounded-2xl border border-(--tgui--divider_color) text-left ${className}`.trim()}
      aria-label={`Открыть ${title}`}
      onClick={() => {
        navigateWithViewTransition(navigate, href)
      }}
    >
      <div className="relative h-24 w-16 shrink-0 bg-[linear-gradient(145deg,color-mix(in_srgb,var(--filmony-teal,#3d9b8f)_28%,#0c1218)_0%,#070a0f_46%,color-mix(in_srgb,var(--filmony-amber,#e8b86d)_22%,#0a0e14)_100%)]">
        <span className="absolute inset-x-0 bottom-2 text-center text-[10px] font-semibold tracking-[0.16em] text-white/90 uppercase">
          Итоги
        </span>
      </div>
      <div className="flex min-w-0 flex-1 flex-col justify-center bg-(--tgui--secondary_bg_color) px-4 py-3">
        <p className="text-sm font-medium text-(--tgui--text_color)">{title}</p>
        <p className="mt-1 text-sm text-(--tgui--hint_color)">
          <span className="tabular-nums">{shownRated}</span> оценок
          {averageRating > 0 ? (
            <>
              {' '}
              · средняя <span className="tabular-nums">{shownAverage}</span>
            </>
          ) : null}
        </p>
      </div>
    </button>
  )
}
