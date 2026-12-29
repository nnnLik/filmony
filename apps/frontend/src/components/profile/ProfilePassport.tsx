import { Button } from '@telegram-apps/telegram-ui'
import { useEffect, useRef, type PointerEvent as ReactPointerEvent } from 'react'

import type { MovieCard, MyProfile } from '../../api/profileTypes'
import type { StreakBatchItem } from '../../api/streaksTypes'
import { useProfilePalette } from '../../hooks/useProfilePalette'
import { copyTextToClipboard } from '../../lib/copyTextToClipboard'
import { displayNameFromProfile, profileInitials } from '../../lib/profileDisplay'
import { openTelegramShareUrl } from '../../lib/telegramShare'
import { RatingStreakAuthorBadge } from '../streaks/RatingStreakAuthorBadge'
import { OwnProfileAvatar } from './OwnProfileAvatar'
import { ProfileSurface } from './ProfileSurface'
import './ProfilePassport.css'

const MAX_TILT_DEG = 8
const TILT_LERP = 0.14
const AVATAR_SIZE = 88

type MetricItem = {
  key: string
  value: number | undefined
  label: string
  onClick?: () => void
}

export type ProfilePassportProps = {
  profile: MyProfile
  favoriteStripItems?: readonly MovieCard[]
  streakByUserId?: Record<string, StreakBatchItem>
  onOpenCredits: () => void
  onRatedClick?: () => void
  onWatchlistClick?: () => void
  onFavoritesClick?: () => void
  className?: string
}

function shownCount(value: number | undefined): string {
  return typeof value === 'number' ? String(value) : '0'
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value))
}

function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return false
  }
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function orientationPermissionRequest(): (() => Promise<string>) | null {
  if (typeof window === 'undefined') {
    return null
  }
  const ctor: unknown = window.DeviceOrientationEvent
  if (typeof ctor !== 'function') {
    return null
  }
  if (!('requestPermission' in ctor)) {
    return null
  }
  const requestPermission = ctor.requestPermission
  if (typeof requestPermission !== 'function') {
    return null
  }
  return () => {
    const result: unknown = requestPermission.call(ctor)
    if (result instanceof Promise) {
      return result.then((value: unknown) => (typeof value === 'string' ? value : 'denied'))
    }
    return Promise.resolve('denied')
  }
}

function publicProfileUrl(userId: string): string {
  const path = `/u/${encodeURIComponent(userId)}`
  if (typeof window === 'undefined') {
    return path
  }
  return new URL(path, window.location.origin).href
}

async function sharePublicProfile(userId: string, title: string): Promise<void> {
  const url = publicProfileUrl(userId)
  const canNativeShare = typeof navigator !== 'undefined' && typeof navigator.share === 'function'
  if (canNativeShare) {
    try {
      await navigator.share({ url, title })
      return
    } catch {
      await copyTextToClipboard(url)
      return
    }
  }
  openTelegramShareUrl(url, title)
  await copyTextToClipboard(url)
}

function MetricCell({ item }: { item: MetricItem }) {
  const body = (
    <>
      <span className="text-base font-bold text-(--tgui--text_color) tabular-nums">{shownCount(item.value)}</span>
      <span className="text-[11px] font-medium text-(--filmony-muted,#a8bdd0)">{item.label}</span>
    </>
  )

  if (item.onClick != null) {
    return (
      <button
        type="button"
        className="flex flex-col items-center justify-center gap-0.5 px-1 py-2.5 text-center transition-opacity outline-none focus-visible:ring-2 focus-visible:ring-(--tgui--link_color) focus-visible:ring-inset active:opacity-80"
        onClick={item.onClick}
        aria-label={`${item.label}: ${shownCount(item.value)}`}
      >
        {body}
      </button>
    )
  }

  return (
    <div
      className="flex flex-col items-center justify-center gap-0.5 px-1 py-2.5 text-center"
      aria-label={`${item.label}: ${shownCount(item.value)}`}
    >
      {body}
    </div>
  )
}

function usePassportTilt(tiltRef: { current: HTMLElement | null }): {
  onPassportPointerDown: () => void
} {
  const targetX = useRef(0)
  const targetY = useRef(0)
  const currentX = useRef(0)
  const currentY = useRef(0)
  const usingGyro = useRef(false)
  const originBeta = useRef<number | null>(null)
  const originGamma = useRef<number | null>(null)
  const permissionAsked = useRef(false)
  const orientationBound = useRef(false)
  const bindOrientationRef = useRef<(() => void) | null>(null)

  useEffect(() => {
    const node = tiltRef.current
    if (node == null) {
      return
    }

    const resetTransform = () => {
      node.style.transform = ''
    }

    if (prefersReducedMotion()) {
      resetTransform()
      return
    }

    let raf = 0
    const tick = () => {
      currentX.current += (targetX.current - currentX.current) * TILT_LERP
      currentY.current += (targetY.current - currentY.current) * TILT_LERP
      node.style.transform = `rotateX(${currentY.current.toFixed(2)}deg) rotateY(${currentX.current.toFixed(2)}deg)`
      raf = window.requestAnimationFrame(tick)
    }
    raf = window.requestAnimationFrame(tick)

    const onOrientation = (event: DeviceOrientationEvent) => {
      const beta = event.beta
      const gamma = event.gamma
      if (beta == null && gamma == null) {
        return
      }
      usingGyro.current = true
      if (originBeta.current == null) {
        originBeta.current = beta ?? 0
      }
      if (originGamma.current == null) {
        originGamma.current = gamma ?? 0
      }
      const deltaGamma = (gamma ?? 0) - (originGamma.current ?? 0)
      const deltaBeta = (beta ?? 0) - (originBeta.current ?? 0)
      targetX.current = clamp((deltaGamma / 35) * MAX_TILT_DEG, -MAX_TILT_DEG, MAX_TILT_DEG)
      targetY.current = clamp((deltaBeta / 35) * MAX_TILT_DEG, -MAX_TILT_DEG, MAX_TILT_DEG)
    }

    const bindOrientation = () => {
      if (orientationBound.current) {
        return
      }
      orientationBound.current = true
      window.addEventListener('deviceorientation', onOrientation)
    }
    bindOrientationRef.current = bindOrientation

    if (orientationPermissionRequest() == null) {
      bindOrientation()
    }

    const onPointerMove = (event: PointerEvent) => {
      if (usingGyro.current) {
        return
      }
      const rect = node.getBoundingClientRect()
      if (rect.width <= 0 || rect.height <= 0) {
        return
      }
      const nx = (event.clientX - rect.left) / rect.width - 0.5
      const ny = (event.clientY - rect.top) / rect.height - 0.5
      targetX.current = clamp(nx * 2 * MAX_TILT_DEG, -MAX_TILT_DEG, MAX_TILT_DEG)
      targetY.current = clamp(-ny * 2 * MAX_TILT_DEG, -MAX_TILT_DEG, MAX_TILT_DEG)
    }

    const onPointerLeave = () => {
      if (usingGyro.current) {
        return
      }
      targetX.current = 0
      targetY.current = 0
    }

    node.addEventListener('pointermove', onPointerMove)
    node.addEventListener('pointerleave', onPointerLeave)

    return () => {
      window.cancelAnimationFrame(raf)
      if (orientationBound.current) {
        window.removeEventListener('deviceorientation', onOrientation)
        orientationBound.current = false
      }
      bindOrientationRef.current = null
      node.removeEventListener('pointermove', onPointerMove)
      node.removeEventListener('pointerleave', onPointerLeave)
      resetTransform()
    }
  }, [tiltRef])

  const onPassportPointerDown = () => {
    if (permissionAsked.current || prefersReducedMotion()) {
      return
    }
    const requestPermission = orientationPermissionRequest()
    if (requestPermission == null) {
      return
    }
    permissionAsked.current = true
    void requestPermission().then((state) => {
      if (state === 'granted') {
        bindOrientationRef.current?.()
      }
    })
  }

  return { onPassportPointerDown }
}

export function ProfilePassport({
  profile,
  favoriteStripItems = [],
  streakByUserId = {},
  onOpenCredits,
  onRatedClick,
  onWatchlistClick,
  onFavoritesClick,
  className = '',
}: ProfilePassportProps) {
  const tiltRef = useRef<HTMLDivElement>(null)
  const { onPassportPointerDown } = usePassportTilt(tiltRef)
  const palette = useProfilePalette(favoriteStripItems)
  const name = displayNameFromProfile(profile)
  const wash = `linear-gradient(160deg, ${palette.primary} 0%, transparent 70%)`

  const libraryItems: MetricItem[] = [
    { key: 'rated', value: profile.cards_count, label: 'Оценено', onClick: onRatedClick },
    { key: 'later', value: profile.watchlist_count, label: 'Позже', onClick: onWatchlistClick },
    { key: 'favorites', value: profile.favorites_count, label: 'Любимые', onClick: onFavoritesClick },
  ]

  const onShare = () => {
    void sharePublicProfile(profile.id, name)
  }

  const onTiltPointerDown = (_event: ReactPointerEvent<HTMLDivElement>) => {
    onPassportPointerDown()
  }

  return (
    <div className={`profile-passport ${className}`.trim()}>
      <div className="profile-passport__stage">
        <div
          ref={tiltRef}
          className="profile-passport__tilt"
          onPointerDown={onTiltPointerDown}
        >
          <div className="profile-passport__card">
            <div className="profile-passport__wash" style={{ background: wash }} aria-hidden />
            <div className="profile-passport__identity">
              <div className="profile-passport__avatar">
                <OwnProfileAvatar
                  photoUrl={profile.photo_url}
                  acronym={profileInitials(profile)}
                  size={AVATAR_SIZE}
                />
              </div>
              <h1 className="profile-passport__name filmony-display">{name}</h1>
              <p className="profile-passport__slug">@{profile.profile_slug}</p>
              <div className="profile-passport__badge">
                <RatingStreakAuthorBadge streakByUserId={streakByUserId} authorId={profile.id} />
              </div>
            </div>
            <ProfileSurface
              padded={false}
              role="list"
              aria-label="Сводка профиля"
              className="profile-passport__metrics grid grid-cols-3 divide-x divide-(--tgui--divider_color) overflow-hidden"
            >
              {libraryItems.map((item) => (
                <div key={item.key} role="listitem" className="min-w-0">
                  <MetricCell item={item} />
                </div>
              ))}
            </ProfileSurface>
          </div>
        </div>
      </div>
      <div className="profile-passport__actions">
        <div className="profile-passport__action">
          <Button size="s" mode="gray" stretched onClick={onOpenCredits}>
            Титры
          </Button>
        </div>
        <div className="profile-passport__action">
          <Button size="s" stretched onClick={onShare}>
            Поделиться
          </Button>
        </div>
      </div>
    </div>
  )
}
