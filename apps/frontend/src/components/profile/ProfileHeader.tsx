import { Avatar, Title } from '@telegram-apps/telegram-ui'

import type { PublicProfile } from '../../api/profileTypes'
import type { StreakBatchItem } from '../../api/streaksTypes'
import { displayNameFromProfile, profileInitials } from '../../lib/profileDisplay'
import { userPhotoSrc } from '../../lib/userPhotoSrc'
import { RatingStreakAuthorBadge } from '../streaks/RatingStreakAuthorBadge'
import { OwnProfileAvatar } from './OwnProfileAvatar'

function profileHeaderAccentWash(accentColor: string): string {
  return `linear-gradient(180deg, color-mix(in srgb, ${accentColor} 22%, var(--tgui--bg_color)) 0%, color-mix(in srgb, ${accentColor} 8%, var(--tgui--bg_color)) 65%, transparent 100%)`
}

type ProfileHeaderProps = {
  profile: PublicProfile
  subtitle?: string
  streakByUserId?: Record<string, StreakBatchItem>
  avatarSize?: number
  avatarEditable?: boolean
  accentColor?: string | null
  className?: string
}

export function ProfileHeader({
  profile,
  subtitle,
  streakByUserId = {},
  avatarSize = 76,
  avatarEditable = false,
  accentColor = null,
  className = '',
}: ProfileHeaderProps) {
  const name = displayNameFromProfile(profile)
  const showAccentWash = accentColor != null && accentColor !== ''

  return (
    <div className={`relative ${className}`.trim()}>
      {showAccentWash ? (
        <div
          aria-hidden
          className="pointer-events-none absolute inset-0 -mx-4 rounded-2xl"
          style={{ background: profileHeaderAccentWash(accentColor) }}
        />
      ) : null}
      <div className="relative flex items-start gap-3.5 py-2">
        <div className="shrink-0">
          {avatarEditable ? (
            <OwnProfileAvatar
              photoUrl={profile.photo_url}
              acronym={profileInitials(profile)}
              size={avatarSize}
            />
          ) : (
            <Avatar
              src={userPhotoSrc(profile.photo_url)}
              acronym={profileInitials(profile)}
              size={avatarSize}
            />
          )}
        </div>
        <div className="min-w-0 flex-1 text-left">
          <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5">
            <Title level="2" weight="2">
              {name}
            </Title>
            <RatingStreakAuthorBadge streakByUserId={streakByUserId} authorId={profile.id} />
          </div>
          {subtitle != null && subtitle !== '' ? (
            <p className="filmony-text-panel mt-1 max-w-full text-sm text-(--tgui--hint_color,#94a3b8)">{subtitle}</p>
          ) : null}
          <p className="mt-0.5 font-mono text-xs text-(--tgui--hint_color,#94a3b8)">@{profile.profile_slug}</p>
        </div>
      </div>
    </div>
  )
}
