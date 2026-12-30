import { copy } from '../../../lib/copy/ru'

import './ProfileStatsCreditsEntry.css'

export type ProfileStatsCreditsEntryProps = {
  onOpen: () => void
  className?: string
}

export function ProfileStatsCreditsEntry({ onOpen, className = '' }: ProfileStatsCreditsEntryProps) {
  return (
    <button
      type="button"
      className={`profile-stats-credits-entry ${className}`.trim()}
      onClick={onOpen}
      aria-label={copy.profile.projector.openStatsAndCredits}
    >
      {copy.profile.projector.statsAndCredits}
    </button>
  )
}
