import { IconButton } from '@telegram-apps/telegram-ui'
import { Heart, Share2 } from 'lucide-react'

import { formatRating } from '../../lib/ratingDisplay'

export type FilmDetailStickyBarProps = {
  visible: boolean
  title: string
  rating?: number | null
  onShare?: () => void
  onFavoriteToggle?: () => void
  favoriteActive?: boolean
  favoriteAriaLabel?: string
}

export function FilmDetailStickyBar({
  visible,
  title,
  rating,
  onShare,
  onFavoriteToggle,
  favoriteActive = false,
  favoriteAriaLabel = 'В избранное',
}: FilmDetailStickyBarProps) {
  if (!visible) {
    return null
  }

  const ratingLabel =
    rating != null && rating >= 1 ? formatRating(rating) : null

  return (
    <div
      role="banner"
      aria-label="Краткая шапка фильма"
      className="sticky top-0 z-20 flex items-center gap-2 border-b border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--bg_color)_92%,transparent)] px-3 py-2 backdrop-blur-md"
    >
      <p className="min-w-0 flex-1 truncate text-sm font-semibold text-(--tgui--text_color)">{title}</p>
      {ratingLabel != null ? (
        <span
          className="shrink-0 rounded-lg bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_14%,transparent)] px-2 py-0.5 text-xs font-bold text-(--tgui--text_color) tabular-nums"
          aria-label={`Ваша оценка ${ratingLabel}`}
        >
          {ratingLabel}
        </span>
      ) : null}
      {onFavoriteToggle != null ? (
        <IconButton
          size="s"
          mode="plain"
          aria-label={favoriteAriaLabel}
          onClick={onFavoriteToggle}
          className={favoriteActive ? 'text-(--tgui--link_color)' : undefined}
        >
          <Heart className="block size-[18px]" fill={favoriteActive ? 'currentColor' : 'none'} />
        </IconButton>
      ) : null}
      {onShare != null ? (
        <IconButton size="s" mode="plain" aria-label="Поделиться" onClick={onShare}>
          <Share2 className="block size-[18px]" />
        </IconButton>
      ) : null}
    </div>
  )
}
