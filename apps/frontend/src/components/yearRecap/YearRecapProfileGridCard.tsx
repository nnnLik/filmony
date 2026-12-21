import { Link } from 'react-router'

import { unlockYearRecapAutoplay } from '../../lib/yearRecapAutoplay'
import { clearYearRecapDeckIndex } from '../../lib/yearRecapDeckStorage'
type YearRecapProfileGridCardProps = {
  year: number
  href: string
  /** Session storage key for deck position (`me` or public user id). */
  deckProgressUserKey: string
  highlight?: boolean
  pinned?: boolean
  domId?: string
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
  pinned = false,
  domId,
}: YearRecapProfileGridCardProps) {
  const digits = yearDigits(year)
  const shellClass = `yr-profile-recap-card relative block overflow-hidden rounded-xl border ${
    highlight ? 'yr-profile-recap-card--highlight' : ''
  }`

  return (
    <Link
      id={domId}
      to={href}
      aria-label={`Открыть итоги года ${year}`}
      onPointerDown={() => {
        unlockYearRecapAutoplay()
      }}
      onClick={() => {
        clearYearRecapDeckIndex(deckProgressUserKey, year)
      }}
      className={shellClass}
      style={{
        borderColor: 'color-mix(in srgb, var(--filmony-teal, #3d9b8f) 55%, var(--tgui--divider_color))',
      }}
    >
      {pinned ? (
        <span className="absolute top-1.5 left-1.5 z-10 rounded-md bg-(--filmony-amber,#e8b86d) px-1.5 py-0.5 text-[9px] font-bold tracking-wide text-(--filmony-ink,#0a0e14) uppercase">
          Закреплено
        </span>
      ) : null}
      <div className="yr-profile-recap-card__shine pointer-events-none absolute inset-0" aria-hidden />
      <div className="relative aspect-2/3 w-full bg-[linear-gradient(145deg,color-mix(in_srgb,var(--filmony-teal,#3d9b8f)_22%,#0c1218)_0%,#070a0f_48%,color-mix(in_srgb,var(--filmony-amber,#e8b86d)_18%,#0a0e14)_100%)]">
        <div className="absolute inset-0 flex flex-col items-center justify-center gap-0.5">
          <span className="yr-profile-recap-card__year-top text-[2.35rem] leading-none font-black tracking-tight text-white">
            {digits.top}
          </span>
          <span className="yr-profile-recap-card__year-bottom text-[2.35rem] leading-none font-black tracking-tight text-(--filmony-teal,#3d9b8f)">
            {digits.bottom}
          </span>
        </div>
        <p className="absolute inset-x-0 bottom-0 bg-linear-to-t from-black/80 to-transparent px-2 pt-6 pb-2 text-center text-[10px] font-semibold tracking-[0.18em] text-white/90 uppercase">
          Итоги
        </p>
      </div>
    </Link>
  )
}
