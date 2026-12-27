import { Button, Section } from '@telegram-apps/telegram-ui'

import { CatalogRatedFilmRow, type CatalogRatedFilm } from './CatalogRatedFilmRow'

type CatalogFilmsSectionProps = {
  films: CatalogRatedFilm[]
  isPending: boolean
  emptyMessage: string
  sectionHeader?: string
  hasNextPage: boolean
  isFetchingNextPage: boolean
  onLoadMore: () => void
  enableWatchlistLongPress?: boolean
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
}: CatalogFilmsSectionProps) {
  return (
    <Section header={sectionHeader}>
      {films.length === 0 && !isPending ? (
        <p className="px-3 py-4 text-sm text-(--tgui--hint_color)">{emptyMessage}</p>
      ) : (
        <ul className="divide-y divide-(--tgui--divider_color)">
          {films.map((film) => (
            <CatalogRatedFilmRow
              key={film.film_id}
              film={film}
              enableWatchlistLongPress={enableWatchlistLongPress}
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
