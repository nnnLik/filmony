import type { RefObject } from 'react'

import type { MovieCard } from '../../../api/profileTypes'
import { copy } from '../../../lib/copy/ru'
import { movieCardPrimaryPoster, movieCardPrimaryTitle } from '../../../lib/movieCardDisplay'
import { formatRating } from '../../../lib/ratingDisplay'
import { readFilmPalette } from '../../../lib/filmPalette'
import { PosterImage } from '../../ui/PosterImage'
import { ListErrorState } from '../../ui/ListErrorState'
import { TabEmptyState } from '../../ui/TabEmptyState'

import './ProfileLibraryPanel.css'

export type ProfileLibraryPanelProps = {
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
}

export function ProfileLibraryPanel({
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
}: ProfileLibraryPanelProps) {
  const items = cards?.items ?? []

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
              style={{ animationDelay: `${Math.min(index, 12) * 28}ms` }}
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
