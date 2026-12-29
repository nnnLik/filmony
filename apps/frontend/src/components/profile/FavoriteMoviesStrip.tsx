import { Link } from 'react-router'

import type { MovieCard } from '../../api/profileTypes'
import { movieCardPrimaryPoster, movieCardPrimaryTitle } from '../../lib/movieCardDisplay'
import { FeedRatingRing } from '../feed/FeedRatingRing'

import './favoriteShelf3d.css'

export type FavoriteMoviesStripProps = {
  items: MovieCard[]
}

export function FavoriteMoviesStrip({ items }: FavoriteMoviesStripProps) {
  if (items.length === 0) {
    return null
  }
  return (
    <div className="favorite-shelf-3d mb-5">
      <p className="mb-2 px-1 text-sm font-semibold text-(--tgui--text_color)">Любимое</p>
      <div className="favorite-shelf-3d__stage">
        <div className="favorite-shelf-3d__scroller flex scrollbar-none gap-2.5 overflow-x-auto overflow-y-hidden px-1 pt-0.5 pb-1 [-ms-overflow-style:none] [&::-webkit-scrollbar]:hidden">
          {items.map((card) => {
            const primaryTitle = movieCardPrimaryTitle(card)
            const primaryPoster = movieCardPrimaryPoster(card)
            return (
              <Link
                key={card.id}
                to={`/cards/${card.id}`}
                className="favorite-shelf-3d__card w-21 shrink-0 overflow-hidden rounded-xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) no-underline ring-1 ring-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_20%,transparent)]"
                aria-label={`Открыть карточку «${primaryTitle}»`}
              >
                <div className="relative aspect-2/3 w-full">
                  {primaryPoster ? (
                    <img src={primaryPoster} alt="" className="size-full object-cover" />
                  ) : (
                    <div className="flex h-full min-h-22 items-center justify-center px-1 text-center text-[10px] text-(--tgui--hint_color)">
                      Нет постера
                    </div>
                  )}
                  <FeedRatingRing
                    rating={card.rating}
                    compact
                    positionClassName="absolute right-0.5 top-0.5 z-[2] sm:right-1 sm:top-1"
                  />
                </div>
              </Link>
            )
          })}
        </div>
      </div>
    </div>
  )
}
