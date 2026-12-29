import type { MyProfile } from '../../../api/profileTypes'
import { ProfileCompactMetrics } from '../ProfileCompactMetrics'

export type ProfileProjectorMetricsProps = {
  profile: Pick<MyProfile, 'cards_count' | 'watchlist_count' | 'favorites_count'>
  onRatedClick?: () => void
  onWatchlistClick?: () => void
  onFavoritesClick?: () => void
  className?: string
}

export function ProfileProjectorMetrics({
  profile,
  onRatedClick,
  onWatchlistClick,
  onFavoritesClick,
  className = '',
}: ProfileProjectorMetricsProps) {
  return (
    <ProfileCompactMetrics
      className={`profile-projector-metrics ${className}`.trim()}
      cards_count={profile.cards_count}
      watchlist_count={profile.watchlist_count}
      favorites_count={profile.favorites_count}
      onRatedClick={onRatedClick}
      onWatchlistClick={onWatchlistClick}
      onFavoritesClick={onFavoritesClick}
    />
  )
}
