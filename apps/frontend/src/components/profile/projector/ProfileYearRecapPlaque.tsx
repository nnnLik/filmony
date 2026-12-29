import { Link } from 'react-router'

import { useYearRecapProfileCard } from '../../../hooks/useYearRecapProfileCard'
import { copy } from '../../../lib/copy/ru'
import { unlockYearRecapAutoplay } from '../../../lib/yearRecapAutoplay'
import { clearYearRecapDeckIndex } from '../../../lib/yearRecapDeckStorage'

export type ProfileYearRecapPlaqueProps = {
  profileUserId: string
  className?: string
}

function yearDigits(year: number): { top: string; bottom: string } {
  const text = String(year)
  if (text.length >= 4) {
    return { top: text.slice(0, 2), bottom: text.slice(2) }
  }
  return { top: text, bottom: '' }
}

export function ProfileYearRecapPlaque({ profileUserId, className = '' }: ProfileYearRecapPlaqueProps) {
  const recap = useYearRecapProfileCard({ variant: 'own', profileUserId })
  if (!recap.visible) {
    return null
  }

  const digits = yearDigits(recap.year)
  const deckKey = 'me'

  return (
    <Link
      to={recap.href}
      className={`yr-profile-recap-card relative block overflow-hidden rounded-xl border ${className}`.trim()}
      aria-label={copy.profile.projector.yearRecapAria(recap.year)}
      style={{
        borderColor: 'color-mix(in srgb, var(--filmony-teal, #3d9b8f) 55%, var(--tgui--divider_color))',
      }}
      onPointerDown={() => {
        unlockYearRecapAutoplay()
      }}
      onClick={() => {
        clearYearRecapDeckIndex(deckKey, recap.year)
      }}
    >
      <div className="yr-profile-recap-card__shine pointer-events-none absolute inset-0" aria-hidden />
      <div className="relative aspect-2/3 w-full max-w-35 bg-[linear-gradient(145deg,color-mix(in_srgb,var(--filmony-teal,#3d9b8f)_22%,#0c1218)_0%,#070a0f_48%,color-mix(in_srgb,var(--filmony-amber,#e8b86d)_18%,#0a0e14)_100%)]">
        <div className="absolute inset-0 flex flex-col items-center justify-center gap-0.5">
          <span className="yr-profile-recap-card__year-top text-[2rem] leading-none font-black tracking-tight text-white">
            {digits.top}
          </span>
          <span className="yr-profile-recap-card__year-bottom text-[2rem] leading-none font-black tracking-tight text-(--filmony-teal,#3d9b8f)">
            {digits.bottom}
          </span>
        </div>
        <p className="absolute inset-x-0 bottom-0 bg-linear-to-t from-black/80 to-transparent px-2 pt-6 pb-2 text-center text-[10px] font-semibold tracking-[0.18em] text-white/90 uppercase">
          {copy.profile.projector.yearRecapLabel}
        </p>
      </div>
    </Link>
  )
}
