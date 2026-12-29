import { useState, type ReactNode } from 'react'

import type { MovieCard } from '../../api/profileTypes'
import { movieCardPrimaryPoster, movieCardPrimaryTitle } from '../../lib/movieCardDisplay'
import {
  isYearRecapLibraryCard,
  yearRecapLibraryCardHref,
} from '../../lib/yearRecapLibraryCard'
import { PROFILE_YEAR_RECAP_CARD_ID } from '../../lib/yearRecapSeason'
import { YearRecapProfileGridCard } from '../yearRecap/YearRecapProfileGridCard'
import { FeedRatingRing } from '../feed/FeedRatingRing'
import { FavoriteCardHeartButton } from '../cards/FavoriteCardHeartButton'
import { ContrarianBadge } from '../gamification/ContrarianBadge'
import { filmPosterViewTransitionNameIfKnown } from '../../lib/viewTransitionNavigate'
import { PosterGrid } from '../cards/PosterGrid'
import { PosterTile } from '../cards/PosterTile'

type MoviePosterGridProps = {
  lead?: ReactNode
  profileUserId?: string
  viewerUserId?: string | null
  items: MovieCard[]
  /** Показывать сердце и переключать избранное (только на своём профиле) */
  showFavoriteToggle?: boolean
  /** Показывать бейдж «контр-культ» (только на своём профиле) */
  showContrarianBadge?: boolean
  onFavoriteToggled?: (cardId: number, nextFavorite: boolean) => void
}

export function MoviePosterGrid({
  lead,
  profileUserId = '',
  viewerUserId = null,
  items,
  showFavoriteToggle = false,
  showContrarianBadge = false,
  onFavoriteToggled,
}: MoviePosterGridProps) {
  return (
    <PosterGrid>
      {lead}
      {items.map((card) =>
        isYearRecapLibraryCard(card) ? (
          <YearRecapLibraryPosterCell
            key={card.id}
            card={card}
            profileUserId={profileUserId}
            viewerUserId={viewerUserId}
          />
        ) : (
          <PosterCell
            key={card.id}
            card={card}
            showFavoriteToggle={showFavoriteToggle}
            showContrarianBadge={showContrarianBadge}
            onFavoriteToggled={onFavoriteToggled}
          />
        ),
      )}
    </PosterGrid>
  )
}

function YearRecapLibraryPosterCell({
  card,
  profileUserId,
  viewerUserId,
}: {
  card: MovieCard
  profileUserId: string
  viewerUserId: string | null
}) {
  const year = card.year_recap_year ?? 0
  const isOwn = viewerUserId != null && viewerUserId === profileUserId
  return (
    <YearRecapProfileGridCard
      year={year}
      href={yearRecapLibraryCardHref(card, { profileUserId, viewerUserId })}
      deckProgressUserKey={isOwn ? 'me' : profileUserId}
      highlight={false}
      pinned={card.year_recap_pinned === true}
      domId={card.year_recap_pinned === true ? PROFILE_YEAR_RECAP_CARD_ID : undefined}
    />
  )
}

function PosterCell({
  card,
  showFavoriteToggle,
  showContrarianBadge,
  onFavoriteToggled,
}: {
  card: MovieCard
  showFavoriteToggle: boolean
  showContrarianBadge: boolean
  onFavoriteToggled?: (cardId: number, nextFavorite: boolean) => void
}) {
  const primaryTitle = movieCardPrimaryTitle(card)
  const primaryPoster = movieCardPrimaryPoster(card)
  const [favoriteSync, setFavoriteSync] = useState(() => ({
    cardId: card.id,
    isFavorite: card.is_favorite ?? false,
  }))
  const [fav, setFav] = useState(() => card.is_favorite ?? false)
  if (favoriteSync.cardId !== card.id || favoriteSync.isFavorite !== (card.is_favorite ?? false)) {
    const nextFavorite = card.is_favorite ?? false
    setFavoriteSync({ cardId: card.id, isFavorite: nextFavorite })
    setFav(nextFavorite)
  }

  return (
    <PosterTile
      posterUrl={primaryPoster}
      title={primaryTitle}
      href={`/cards/${card.id}`}
      viewTransitionName={filmPosterViewTransitionNameIfKnown(card.film_id)}
      ariaLabel={`Открыть карточку «${primaryTitle}»`}
      overlay={
        <>
          {showContrarianBadge ? (
            <div className="absolute top-1 left-1 z-3">
              <ContrarianBadge
                rating={card.rating}
                communityAvgRating={card.community_avg_rating}
                isContrarian={card.is_contrarian}
              />
            </div>
          ) : null}
          <FeedRatingRing
            rating={card.rating}
            positionClassName="absolute right-1 top-1 z-[2] sm:right-1.5 sm:top-1.5"
          />
          {showFavoriteToggle ? (
            <div
              className="absolute top-1 right-1 z-1"
              onClick={(e) => {
                e.preventDefault()
                e.stopPropagation()
              }}
              onKeyDown={(e) => e.stopPropagation()}
              role="presentation"
            >
              <FavoriteCardHeartButton
                cardId={card.id}
                isFavorite={fav}
                onFavoriteChange={(next) => {
                  setFav(next)
                  onFavoriteToggled?.(card.id, next)
                }}
              />
            </div>
          ) : null}
        </>
      }
    />
  )
}
