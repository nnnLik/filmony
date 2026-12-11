import { Link } from 'react-router'

import { clearYearRecapDeckIndex } from '../../lib/yearRecapDeckStorage'
import { PROFILE_YEAR_RECAP_CARD_ID } from '../../lib/yearRecapSeason'

type YearRecapProfileGridCardProps = {
  year: number
  href: string
  /** Session storage key for deck position (`me` or public user id). */
  deckProgressUserKey: string
  highlight?: boolean
}

function yearDigits(year: number): { top: string; bottom: string } {
  const text = String(year)
  if (text.length >= 4) {
    return { top: text.slice(0, 2), bottom: text.slice(2) }
  }
  return { top: text, bottom: '' }
}

export function YearRecapProfileGridCard({
  year,
  href,
  deckProgressUserKey,
  highlight = false,
}: YearRecapProfileGridCardProps) {
  const digits = yearDigits(year)
  const shellClass = `yr-profile-recap-card relative block overflow-hidden rounded-xl border ${
    highlight ? 'yr-profile-recap-card--highlight' : ''
  }`

  return (
    <Link
      id={PROFILE_YEAR_RECAP_CARD_ID}
      to={href}
      aria-label={`Открыть итоги года ${year}`}
      onClick={() => {
        clearYearRecapDeckIndex(deckProgressUserKey, year)
      }}
      className={shellClass}
      style={{
        borderColor: 'color-mix(in srgb, var(--filmony-teal, #3d9b8f) 55%, var(--tgui--divider_color))',
      }}
    >
      <div className="yr-profile-recap-card__shine pointer-events-none absolute inset-0" aria-hidden />
      <div className="relative aspect-2/3 w-full bg-[linear-gradient(145deg,color-mix(in_srgb,var(--filmony-teal,#3d9b8f)_22%,#0c1218)_0%,#070a0f_48%,color-mix(in_srgb,var(--filmony-amber,#e8b86d)_18%,#0a0e14)_100%)]">
        <div className="absolute inset-0 flex flex-col items-center justify-center gap-0.5">
          <span className="yr-profile-recap-card__year-top text-[2.35rem] font-black leading-none tracking-tight text-white">
            {digits.top}
          </span>
          <span className="yr-profile-recap-card__year-bottom text-[2.35rem] font-black leading-none tracking-tight text-(--filmony-teal,#3d9b8f)">
            {digits.bottom}
          </span>
        </div>
        <p className="absolute inset-x-0 bottom-0 bg-linear-to-t from-black/80 to-transparent px-2 pb-2 pt-6 text-center text-[10px] font-semibold uppercase tracking-[0.18em] text-white/90">
          Итоги
        </p>
      </div>
    </Link>
  )
}