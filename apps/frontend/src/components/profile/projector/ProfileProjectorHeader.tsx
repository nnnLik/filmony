import { IconButton } from '@telegram-apps/telegram-ui'
import { Settings, Share2 } from 'lucide-react'
import type { CSSProperties } from 'react'

import type { MovieCard, MyProfile } from '../../../api/profileTypes'
import { useProfilePalette } from '../../../hooks/useProfilePalette'
import { copy } from '../../../lib/copy/ru'
import { displayNameFromProfile, profileInitials } from '../../../lib/profileDisplay'
import { OwnProfileAvatar } from '../OwnProfileAvatar'

import './ProfileProjectorHeader.css'

const AVATAR_SIZE = 40

export type ProfileProjectorHeaderProps = {
  profile: MyProfile
  favoritePaletteItems?: readonly MovieCard[]
  onShare: () => void
  onSettings: () => void
  className?: string
}

export function ProfileProjectorHeader({
  profile,
  favoritePaletteItems = [],
  onShare,
  onSettings,
  className = '',
}: ProfileProjectorHeaderProps) {
  const palette = useProfilePalette(favoritePaletteItems)
  const name = displayNameFromProfile(profile)
  const filmsLabel = copy.profile.projector.filmsInRelease(profile.cards_count)

  return (
    <header className={`profile-projector-header ${className}`.trim()}>
      <div
        className="profile-projector-header__reel"
        style={{ '--projector-ring-color': palette.primary } as CSSProperties}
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
      <div className="profile-projector-header__identity">
        <h1 className="profile-projector-header__name filmony-display">{name}</h1>
        <p className="profile-projector-header__count">{filmsLabel}</p>
      </div>
      <div className="profile-projector-header__actions">
        <IconButton size="s" mode="gray" aria-label={copy.profile.projector.share} onClick={onShare}>
          <Share2 className="relative z-1 block size-[18px] shrink-0" aria-hidden />
        </IconButton>
        <IconButton size="s" mode="gray" aria-label={copy.profile.projector.settings} onClick={onSettings}>
          <Settings className="relative z-1 block size-[18px] shrink-0" aria-hidden />
        </IconButton>
      </div>
    </header>
  )
}
