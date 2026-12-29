import { Link } from 'react-router'

import { useYearRecapProfileCard } from '../../../hooks/useYearRecapProfileCard'
import { copy } from '../../../lib/copy/ru'
import { unlockYearRecapAutoplay } from '../../../lib/yearRecapAutoplay'
import { clearYearRecapDeckIndex } from '../../../lib/yearRecapDeckStorage'

import './ProfileYearRecapPlaque.css'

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
      id="profile-year-recap-card"
      className={`profile-year-recap-plaque ${className}`.trim()}
      aria-label={copy.profile.projector.yearRecapAria(recap.year)}
      onPointerDown={() => {
        unlockYearRecapAutoplay()
      }}
      onClick={() => {
        clearYearRecapDeckIndex(deckKey, recap.year)
      }}
    >
      <span className="profile-year-recap-plaque__year" aria-hidden>
        <span>{digits.top}</span>
        <span>{digits.bottom}</span>
      </span>
      <span className="profile-year-recap-plaque__copy">
        <span className="profile-year-recap-plaque__label">{copy.profile.projector.yearRecapLabel}</span>
        <span className="profile-year-recap-plaque__hint">{copy.profile.projector.yearRecapHint}</span>
      </span>
    </Link>
  )
}
