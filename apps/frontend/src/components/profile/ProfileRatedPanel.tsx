import type { ReactNode, RefObject } from 'react'

import type { ShelfPhysicsMode } from '../../api/gamificationTypes'
import type { MovieCard } from '../../api/profileTypes'
import { isDefaultRatedCardsQuery, type RatedCardsListQuery } from '../../lib/ratedCardsListQuery'
import { FavoritesCoverflow } from './FavoritesCoverflow'
import { ProfileShelfPhysics } from './gamification/ProfileShelfPhysics'
import { MoviePosterGrid } from './MoviePosterGrid'
import { ProfileRatedCardsFilters } from './ProfileRatedCardsFilters'
import { PROFILE_FAVORITE_STRIP_ID } from '../../lib/profileStatLinks'
import { ProfileTabSkeleton } from './ProfileTabSkeleton'
import { ListErrorState } from '../ui/ListErrorState'
import { copy } from '../../lib/copy/ru'
import { TabEmptyState } from '../ui/TabEmptyState'

type ProfileRatedPanelProps = {
  profileUserId: string
  viewerUserId: string | null
  ratedQuery: RatedCardsListQuery
  onRatedQueryChange: (next: RatedCardsListQuery) => void
  enableCategoryFilter?: boolean
  favoriteStripItems: MovieCard[]
  cards: { items: MovieCard[]; next_cursor: string | null } | null
  loading: boolean
  error: string | null
  canLoadMore: boolean
  isFetchingNextPage: boolean
  loadMoreRef: RefObject<HTMLDivElement | null>
  emptyUserId?: string | null
  emptyFallback?: string
  filteredEmptyFallback?: string
  showRateFilmCta?: boolean
  onRetry?: () => void
  showFavoriteToggle?: boolean
  showContrarianBadge?: boolean
  onFavoriteToggled?: (cardId: number, nextFavorite: boolean) => void
  filtersClassName?: string
  gridClassName?: string
  errorClassName?: string
  refreshingClassName?: string
  emptyClassName?: string
  loadMoreClassName?: string
  shelfPhysicsMode?: ShelfPhysicsMode
  gridLead?: ReactNode
  /** When false, hides the favorites coverflow strip (own projector profile). */
  showFavoriteStrip?: boolean
}

export function ProfileRatedPanel({
  profileUserId,
  viewerUserId,
  ratedQuery,
  onRatedQueryChange,
  enableCategoryFilter,
  favoriteStripItems,
  cards,
  loading,
  error,
  canLoadMore,
  isFetchingNextPage,
  loadMoreRef,
  emptyUserId,
  emptyFallback = copy.profile.ratedEmpty,
  filteredEmptyFallback = copy.profile.ratedFilteredEmpty,
  showRateFilmCta = false,
  onRetry,
  showFavoriteToggle = false,
  showContrarianBadge = false,
  onFavoriteToggled,
  filtersClassName,
  gridClassName = 'px-1',
  errorClassName: _errorClassName = 'filmony-text-panel mb-2 text-center text-sm text-(--tgui--destructive_text_color)',
  refreshingClassName = 'filmony-text-panel mb-2 text-center text-xs text-(--tgui--hint_color)',
  emptyClassName,
  loadMoreClassName,
  shelfPhysicsMode,
  gridLead,
  showFavoriteStrip = true,
}: ProfileRatedPanelProps) {
  const hasGridItems = (cards?.items.length ?? 0) > 0 || gridLead != null
  const grid = (
    <MoviePosterGrid
      lead={gridLead}
      profileUserId={profileUserId}
      viewerUserId={viewerUserId}
      items={cards?.items ?? []}
      showFavoriteToggle={showFavoriteToggle}
      showContrarianBadge={showContrarianBadge}
      onFavoriteToggled={onFavoriteToggled}
    />
  )

  return (
    <>
      {showFavoriteStrip ? (
        <div id={PROFILE_FAVORITE_STRIP_ID}>
          <FavoritesCoverflow items={favoriteStripItems} />
        </div>
      ) : null}
      <div className={filtersClassName}>
        <ProfileRatedCardsFilters
          profileUserId={profileUserId}
          viewerUserId={viewerUserId}
          cardsQuery={ratedQuery}
          onChange={onRatedQueryChange}
          enableCategoryFilter={enableCategoryFilter}
        />
      </div>
      {cards == null && loading ? <ProfileTabSkeleton /> : null}
      {loading && cards != null ? (
        <p className={refreshingClassName}>Обновляем список…</p>
      ) : null}
      {error != null ? (
        <div className="mx-4 my-2">
          <ListErrorState message={error} onRetry={onRetry} />
        </div>
      ) : null}
      {cards != null && cards.items.length === 0 && !loading ? (
        isDefaultRatedCardsQuery(ratedQuery) ? (
          <TabEmptyState
            poolKey="profile_cards_empty"
            fallback={emptyFallback}
            userId={emptyUserId ?? viewerUserId}
            className={emptyClassName}
            action={
              showRateFilmCta
                ? { label: copy.profile.rateFilm, href: '/cards/new' }
                : undefined
            }
          />
        ) : (
          <TabEmptyState
            fallback={filteredEmptyFallback}
            userId={emptyUserId ?? viewerUserId}
            className={emptyClassName}
          />
        )
      ) : null}
      {cards != null && hasGridItems ? (
        <div className={gridClassName}>
          {shelfPhysicsMode != null ? (
            <ProfileShelfPhysics mode={shelfPhysicsMode}>
              {grid}
            </ProfileShelfPhysics>
          ) : (
            grid
          )}
        </div>
      ) : null}
      {canLoadMore ? (
        <div className={loadMoreClassName}>
          <div ref={loadMoreRef} className="mt-2 h-1 w-full shrink-0" aria-hidden />
          {isFetchingNextPage ? (
            <p className="mt-2 text-center text-xs text-(--tgui--hint_color)">Подгружаем карточки…</p>
          ) : null}
        </div>
      ) : null}
    </>
  )
}
