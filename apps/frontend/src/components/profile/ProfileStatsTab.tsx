import { lazy, Suspense } from 'react'

import type { RatedCardsListQuery } from '../../lib/ratedCardsListQuery'
const ProfileStatsPanel = lazy(() =>
  import('./ProfileStatsPanel').then((m) => ({ default: m.ProfileStatsPanel })),
)

type ProfileStatsTabProps = {
  userId: string
  cardsQuery: RatedCardsListQuery
  onCardsQueryChange: (next: RatedCardsListQuery) => void
  showAchievements?: boolean
  onDrillToRatedCards?: () => void
  className?: string
  /** Own profile: taste blocks only, without Обзор / Вкус / Сообщество. */
  tasteOnly?: boolean
}

export function ProfileStatsTab({
  userId,
  cardsQuery,
  onCardsQueryChange,
  showAchievements,
  onDrillToRatedCards,
  className,
  tasteOnly = false,
}: ProfileStatsTabProps) {
  return (
    <div className={className}>
      <Suspense fallback={null}>
        <ProfileStatsPanel
          userId={userId}
          cardsQuery={cardsQuery}
          onCardsQueryChange={onCardsQueryChange}
          showAchievements={showAchievements}
          onDrillToRatedCards={onDrillToRatedCards}
          tasteOnly={tasteOnly}
        />
      </Suspense>
    </div>
  )
}
