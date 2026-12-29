import { Clapperboard, BarChart3 } from 'lucide-react'

import { copy } from '../../../lib/copy/ru'

import './ProfileStatsCreditsEntry.css'

export type ProfileStatsCreditsEntryProps = {
  onOpenStats: () => void
  onOpenCredits: () => void
  className?: string
}

export function ProfileStatsCreditsEntry({
  onOpenStats,
  onOpenCredits,
  className = '',
}: ProfileStatsCreditsEntryProps) {
  return (
    <div className={`profile-stats-credits-entry ${className}`.trim()} role="group">
      <button
        type="button"
        className="profile-stats-credits-entry__action"
        onClick={onOpenStats}
        aria-label={copy.profile.projector.openStats}
      >
        <BarChart3 className="profile-stats-credits-entry__icon" aria-hidden />
        <span className="profile-stats-credits-entry__label">{copy.profile.projector.statsTitle}</span>
      </button>
      <button
        type="button"
        className="profile-stats-credits-entry__action"
        onClick={onOpenCredits}
        aria-label={copy.profile.projector.openCredits}
      >
        <Clapperboard className="profile-stats-credits-entry__icon" aria-hidden />
        <span className="profile-stats-credits-entry__label">{copy.profile.projector.creditsTitle}</span>
      </button>
    </div>
  )
}
