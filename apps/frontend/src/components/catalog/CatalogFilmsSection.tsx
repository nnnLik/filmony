import { Button, Section } from '@telegram-apps/telegram-ui'

import { CatalogRatedFilmRow, type CatalogRatedFilm } from './CatalogRatedFilmRow'

function CatalogFilmsSectionSkeleton() {
  return (
    <ul className="divide-y divide-(--tgui--divider_color)" aria-hidden>
      {Array.from({ length: 4 }, (_, i) => (
        <li key={i} className="flex animate-pulse gap-3 p-3">
          <div className="h-18 w-12 shrink-0 rounded-lg bg-[color-mix(in_srgb,var(--tgui--hint_color)_14%,transparent)]" />
          <div className="flex min-w-0 flex-1 flex-col justify-center gap-2 py-0.5">
            <div className="h-4 w-3/4 rounded bg-[color-mix(in_srgb,var(--tgui--hint_color)_12%,transparent)]" />
            <div className="h-3 w-1/2 rounded bg-[color-mix(in_srgb,var(--tgui--hint_color)_10%,transparent)]" />
          </div>
        </li>
      ))}
    </ul>
  )
}

type CatalogFilmsSectionProps = {
  films: CatalogRatedFilm[]
  isPending: boolean
  emptyMessage: string
  sectionHeader?: string
  hasNextPage: boolean
  isFetchingNextPage: boolean
  onLoadMore: () => void
  enableWatchlistLongPress?: boolean
  /** Staggered `motion-enter` on each film row (Search catalog). */
  motionEnterList?: boolean
}

export function CatalogFilmsSection({
  films,
  isPending,
  emptyMessage,
  sectionHeader = 'Фильмы в Filmony',
  hasNextPage,
  isFetchingNextPage,
  onLoadMore,
  enableWatchlistLongPress = false,
  motionEnterList = false,
}: CatalogFilmsSectionProps) {
  return (
    <Section header={sectionHeader}>
      {isPending && films.length === 0 ? (
        <CatalogFilmsSectionSkeleton />
      ) : films.length === 0 ? (
        <p className="px-3 py-4 text-sm text-(--tgui--hint_color)">{emptyMessage}</p>
      ) : (
        <ul className="divide-y divide-(--tgui--divider_color)">
          {films.map((film, index) => (
            <CatalogRatedFilmRow
              key={film.film_id}
              film={film}
              enableWatchlistLongPress={enableWatchlistLongPress}
              motionEnterIndex={motionEnterList ? index : undefined}
            />
          ))}
        </ul>
      )}

      {hasNextPage ? (
        <div className="p-3">
          <Button
            stretched
            mode="bezeled"
            disabled={isFetchingNextPage}
            onClick={() => {
              onLoadMore()
            }}
          >
            {isFetchingNextPage ? 'Подгружаем…' : 'Подгрузить ещё'}
          </Button>
        </div>
      ) : null}
    </Section>
  )
}
