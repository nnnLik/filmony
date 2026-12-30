import { IconButton } from '@telegram-apps/telegram-ui'
import { X } from 'lucide-react'
import { createPortal } from 'react-dom'
import { Link } from 'react-router'

import type { MovieCard } from '../../../api/profileTypes'
import { copy } from '../../../lib/copy/ru'
import { readFilmPalette } from '../../../lib/filmPalette'
import { movieCardPrimaryPoster, movieCardPrimaryTitle } from '../../../lib/movieCardDisplay'
import { formatRating } from '../../../lib/ratingDisplay'
import { PosterImage } from '../../ui/PosterImage'

import './ProfileCardCloseup.css'

export type ProfileCardCloseupProps = {
  card: MovieCard
  onClose: () => void
}

export function ProfileCardCloseup({ card, onClose }: ProfileCardCloseupProps) {
  const title = movieCardPrimaryTitle(card)
  const poster = movieCardPrimaryPoster(card)
  const filmPalette = readFilmPalette(card)
  const posterPalette =
    filmPalette != null
      ? { dominant: filmPalette.dominant, muted: filmPalette.muted, primary: filmPalette.dominant }
      : null

  return createPortal(
    <div className="profile-card-closeup" role="dialog" aria-modal="true" aria-label={title}>
      <button
        type="button"
        className="profile-card-closeup__backdrop"
        aria-label={copy.common.close}
        onClick={onClose}
      />
      <div className="profile-card-closeup__stage">
        <div className="profile-card-closeup__toolbar">
          <IconButton size="s" mode="gray" aria-label={copy.common.close} onClick={onClose}>
            <X className="block size-[18px]" aria-hidden />
          </IconButton>
        </div>
        <div className="profile-card-closeup__poster-wrap">
          {poster != null ? (
            <PosterImage
              src={poster}
              alt=""
              palette={posterPalette}
              className="profile-card-closeup__poster"
              priority
            />
          ) : (
            <div
              className="profile-card-closeup__placeholder"
              style={{
                background:
                  filmPalette != null
                    ? `linear-gradient(160deg, ${filmPalette.dominant}, ${filmPalette.muted})`
                    : '#1a2233',
              }}
            >
              <span>{title}</span>
            </div>
          )}
        </div>
        <h2 className="profile-card-closeup__title filmony-display">{title}</h2>
        <p className="profile-card-closeup__rating">
          {copy.profile.projector.closeupRatingLabel} {formatRating(card.rating)}
        </p>
        <Link to={`/cards/${card.id}`} className="profile-card-closeup__open" onClick={onClose}>
          {copy.profile.projector.closeupOpenCard}
        </Link>
      </div>
    </div>,
    document.body,
  )
}
