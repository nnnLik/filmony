import { lazy, Suspense } from 'react'

import type { RatedCardsListQuery } from '../../lib/ratedCardsListQuery'
const ProfileStatsPanel = lazy(() =>
  import('./ProfileStatsPanel').then((m) => ({ default: m.ProfileStatsPanel })),
)

type ProfileStatsTabProps = {
  userId: string
  cardsQuery: RatedCardsListQuery
  onCardsQueryChange: (next: RatedCardsListQuery) => void
  showTasteQuizTeaser?: boolean
  showAchievements?: boolean
  onDrillToRatedCards?: () => void
  className?: string
}

export function ProfileStatsTab({
  userId,
  cardsQuery,
  onCardsQueryChange,
  showTasteQuizTeaser,
  showAchievements,
  onDrillToRatedCards,
  className,
}: ProfileStatsTabProps) {
  return (
    <div className={className}>
      <Suspense fallback={null}>
        <ProfileStatsPanel
          userId={userId}
          cardsQuery={cardsQuery}
          onCardsQueryChange={onCardsQueryChange}
          showTasteQuizTeaser={showTasteQuizTeaser}
          showAchievements={showAchievements}
          onDrillToRatedCards={onDrillToRatedCards}
        />
      </Suspense>
    </div>
  )
}
