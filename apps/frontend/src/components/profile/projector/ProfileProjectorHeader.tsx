import { IconButton } from '@telegram-apps/telegram-ui'
import { Settings, Share2 } from 'lucide-react'
import type { CSSProperties } from 'react'

import type { MovieCard, MyProfile } from '../../../api/profileTypes'
import type { StreakBatchItem } from '../../../api/streaksTypes'
import { useProfilePalette } from '../../../hooks/useProfilePalette'
import { copy } from '../../../lib/copy/ru'
import { displayNameFromProfile, profileInitials } from '../../../lib/profileDisplay'
import { RatingStreakAuthorBadge } from '../../streaks/RatingStreakAuthorBadge'
import { OwnProfileAvatar } from '../OwnProfileAvatar'
import { ProfileProjectorMetrics } from './ProfileProjectorMetrics'

import './ProfileProjectorHeader.css'

const AVATAR_SIZE = 88

export type ProfileProjectorHeaderProps = {
  profile: MyProfile
  favoritePaletteItems?: readonly MovieCard[]
  streakByUserId?: Record<string, StreakBatchItem>
  onShare: () => void
  onSettings: () => void
  onRatedClick?: () => void
  onWatchlistClick?: () => void
  onFavoritesClick?: () => void
  className?: string
}

export function ProfileProjectorHeader({
  profile,
  favoritePaletteItems = [],
  streakByUserId = {},
  onShare,
  onSettings,
  onRatedClick,
  onWatchlistClick,
  onFavoritesClick,
  className = '',
}: ProfileProjectorHeaderProps) {
  const palette = useProfilePalette(favoritePaletteItems)
  const name = displayNameFromProfile(profile)
  const showMetrics =
    onRatedClick != null || onWatchlistClick != null || onFavoritesClick != null
  const ratingsLabel = copy.profile.projector.ratingsCount(profile.cards_count)

  return (
    <header className={`profile-projector-header ${className}`.trim()}>
      <div className="profile-projector-header__toolbar">
        <IconButton size="s" mode="gray" aria-label={copy.profile.projector.share} onClick={onShare}>
          <Share2 className="block size-[18px]" aria-hidden />
        </IconButton>
        <IconButton size="s" mode="gray" aria-label={copy.profile.projector.settings} onClick={onSettings}>
          <Settings className="block size-[18px]" aria-hidden />
        </IconButton>
      </div>
      <div className="profile-projector-header__identity">
        <div
          className="profile-projector-header__ring-wrap"
          style={
            {
              '--projector-ring-color': palette.primary,
            } as CSSProperties
          }
        >
          <div className="profile-projector-header__ring" aria-hidden />
          <div className="profile-projector-header__avatar">
            <OwnProfileAvatar
              photoUrl={profile.photo_url}
              acronym={profileInitials(profile)}
              size={AVATAR_SIZE}
            />
          </div>
        </div>
        <h1 className="profile-projector-header__name filmony-display">{name}</h1>
        {showMetrics ? null : <p className="profile-projector-header__count">{ratingsLabel}</p>}
        <div className="profile-projector-header__badge">
          <RatingStreakAuthorBadge streakByUserId={streakByUserId} authorId={profile.id} />
        </div>
        {showMetrics ? (
          <ProfileProjectorMetrics
            profile={profile}
            onRatedClick={onRatedClick}
            onWatchlistClick={onWatchlistClick}
            onFavoritesClick={onFavoritesClick}
            className="profile-projector-header__metrics"
          />
        ) : null}
      </div>
    </header>
  )
}
