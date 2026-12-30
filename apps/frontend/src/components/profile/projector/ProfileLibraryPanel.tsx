import { useMemo, type RefObject } from 'react'

import type { MovieCard } from '../../../api/profileTypes'
import { copy } from '../../../lib/copy/ru'
import { movieCardPrimaryPoster, movieCardPrimaryTitle } from '../../../lib/movieCardDisplay'
import { formatRating } from '../../../lib/ratingDisplay'
import { readFilmPalette } from '../../../lib/filmPalette'
import {
  isYearRecapLibraryCard,
  yearRecapLibraryCardHref,
} from '../../../lib/yearRecapLibraryCard'
import { PROFILE_YEAR_RECAP_CARD_ID } from '../../../lib/yearRecapSeason'
import { YearRecapProfileGridCard } from '../../yearRecap/YearRecapProfileGridCard'
import { PosterImage } from '../../ui/PosterImage'
import { ListErrorState } from '../../ui/ListErrorState'
import { TabEmptyState } from '../../ui/TabEmptyState'

import './ProfileLibraryPanel.css'

export type ProfileLibraryPanelProps = {
  profileUserId: string
  viewerUserId: string | null
  cards: { items: MovieCard[]; next_cursor: string | null } | null
  loading: boolean
  error: string | null
  canLoadMore: boolean
  isFetchingNextPage: boolean
  loadMoreRef: RefObject<HTMLDivElement | null>
  onRetry?: () => void
  onCardOpen: (card: MovieCard) => void
  dealKey?: string
  emptyFallback?: string
  filteredEmptyFallback?: string
  filtered?: boolean
  yearRecapHighlight?: boolean
}

export function ProfileLibraryPanel({
  profileUserId,
  viewerUserId,
  cards,
  loading,
  error,
  canLoadMore,
  isFetchingNextPage,
  loadMoreRef,
  onRetry,
  onCardOpen,
  dealKey = '',
  emptyFallback = copy.profile.ratedEmpty,
  filteredEmptyFallback = copy.profile.ratedFilteredEmpty,
  filtered = false,
  yearRecapHighlight = false,
}: ProfileLibraryPanelProps) {
  const isOwnProfile =
    viewerUserId != null && viewerUserId !== '' && viewerUserId === profileUserId
  const items = cards?.items ?? []

  const ownProfileYearRecapScrollCardId = useMemo(() => {
    if (!isOwnProfile) {
      return null
    }
    const list = cards?.items ?? []
    const pinnedCard = list.find((c) => isYearRecapLibraryCard(c) && c.year_recap_pinned === true)
    if (pinnedCard != null) {
      return pinnedCard.id
    }
    const first = list.find((c) => isYearRecapLibraryCard(c))
    return first?.id ?? null
  }, [isOwnProfile, cards?.items])

  if (error != null && items.length === 0) {
    return <ListErrorState message={error} onRetry={onRetry} />
  }

  if (loading && items.length === 0) {
    return <p className="profile-library-panel__status">{copy.profile.projector.libraryLoading}</p>
  }

  if (!loading && items.length === 0) {
    return <TabEmptyState fallback={filtered ? filteredEmptyFallback : emptyFallback} />
  }

  return (
    <div className="profile-library-panel">
      <div key={dealKey} className="profile-library-panel__grid">
        {items.map((card, index) => {
          const animationStyle = { animationDelay: `${Math.min(index, 12) * 28}ms` }

          if (isYearRecapLibraryCard(card)) {
            const year = card.year_recap_year ?? 0
            const isScrollTarget = isOwnProfile && card.id === ownProfileYearRecapScrollCardId
            return (
              <div
                key={card.id}
                className="profile-library-panel__recap"
                style={animationStyle}
              >
                <YearRecapProfileGridCard
                  year={year}
                  href={yearRecapLibraryCardHref(card, { profileUserId, viewerUserId })}
                  deckProgressUserKey={isOwnProfile ? 'me' : profileUserId}
                  domId={isScrollTarget ? PROFILE_YEAR_RECAP_CARD_ID : undefined}
                  highlight={yearRecapHighlight && isScrollTarget}
                />
              </div>
            )
          }

          const title = movieCardPrimaryTitle(card)
          const poster = movieCardPrimaryPoster(card)
          const filmPalette = readFilmPalette(card)
          const posterPalette =
            filmPalette != null
              ? { dominant: filmPalette.dominant, muted: filmPalette.muted, primary: filmPalette.dominant }
              : null
          return (
            <button
              key={card.id}
              type="button"
              className="profile-library-panel__cell"
              style={animationStyle}
              aria-label={title}
              onClick={() => onCardOpen(card)}
            >
              {poster != null ? (
                <PosterImage
                  src={poster}
                  alt=""
                  palette={posterPalette}
                  className="profile-library-panel__poster"
                />
              ) : (
                <span
                  className="profile-library-panel__placeholder"
                  style={{
                    background:
                      filmPalette != null
                        ? `linear-gradient(160deg, ${filmPalette.dominant}, ${filmPalette.muted})`
                        : '#1a2233',
                  }}
                >
                  {title}
                </span>
              )}
              <span className="profile-library-panel__rating">{formatRating(card.rating)}</span>
            </button>
          )
        })}
      </div>
      {canLoadMore ? (
        <div ref={loadMoreRef} className="profile-library-panel__more">
          {isFetchingNextPage ? copy.profile.projector.libraryLoading : null}
        </div>
      ) : null}
    </div>
  )
}
