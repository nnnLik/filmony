import { useState } from 'react'
import { useParams } from 'react-router'

import { CollectionDetailHeader } from '../components/collections/CollectionDetailHeader'
import { CollectionFilmsList } from '../components/collections/CollectionFilmsList'
import { CollectionRouteMap } from '../components/collections/CollectionRouteMap'
import { collectionPercent } from '../components/collections/collectionListShared'
import { CatalogPageShell } from '../components/layout/CatalogPageShell'
import { DetailPageSkeleton } from '../components/ui/DetailPageSkeleton'
import { InlineLoadingState } from '../components/ui/InlineLoadingState'
import { ListErrorState } from '../components/ui/ListErrorState'
import { LoadMoreButton } from '../components/ui/LoadMoreButton'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { SegmentedControl } from '../components/ui/SegmentedControl'
import { useAuthReadyGate } from '../hooks/useAuthReadyGate'
import { useCollectionDetail } from '../hooks/useCollectionDetail'
import { useCollectionFilmsInfinite } from '../hooks/useCollectionFilmsInfinite'
import { collectionsIndexBackHref } from '../lib/collectionsCatalogSource'
import { formatQueryError } from '../lib/formatQueryError'

type CollectionFilmsView = 'list' | 'route'

export function CollectionDetailPage() {
  const { isAuthPending } = useAuthReadyGate()
  const { slug: rawSlug } = useParams<{ slug: string }>()
  const slug = rawSlug?.trim() ?? ''
  const [filmsView, setFilmsView] = useState<CollectionFilmsView>('list')

  const summaryQuery = useCollectionDetail(slug)
  const filmsQuery = useCollectionFilmsInfinite(slug, {
    enabled: summaryQuery.isSuccess,
  })

  const collection = summaryQuery.data

  if (isAuthPending) {
    return <PageLoadingState authPending className="bg-(--tgui--bg_color)" />
  }

  if (slug === '') {
    return (
      <PageErrorState message="Некорректная ссылка на коллекцию" className="bg-(--tgui--bg_color)" />
    )
  }

  const summaryErr = formatQueryError(summaryQuery.error, 'Не удалось загрузить коллекцию')
  const filmsErr = formatQueryError(filmsQuery.error, 'Не удалось загрузить фильмы')

  const backHref = collection != null ? collectionsIndexBackHref(collection) : '/collections'

  const progressPercent =
    collection != null
      ? (collectionPercent(collection.viewer_progress) ?? undefined)
      : undefined

  return (
    <CatalogPageShell
      headerTitle="Коллекция"
      backHref={backHref}
      mainClassName="mx-auto max-w-md space-y-4 px-4 pt-4"
    >
      {summaryQuery.isPending ? <DetailPageSkeleton /> : null}

      {summaryErr != null ? (
        <ListErrorState
          message={summaryErr}
          onRetry={() => {
            void summaryQuery.refetch()
          }}
        />
      ) : null}

      {collection != null ? (
        <>
          <CollectionDetailHeader collection={collection} />

          <SegmentedControl
            value={filmsView}
            onChange={setFilmsView}
            ariaLabel="Вид списка фильмов коллекции"
            segments={[
              { value: 'list', label: 'Список' },
              { value: 'route', label: 'Маршрут' },
            ]}
          />

          {filmsView === 'list' ? (
            <CollectionFilmsList
              collectionSlug={collection.slug}
              films={filmsQuery.films}
              isPending={filmsQuery.isPending}
              errorMessage={filmsErr}
              onRetry={() => {
                void filmsQuery.refetch()
              }}
              hasNextPage={filmsQuery.hasNextPage ?? false}
              isFetchingNextPage={filmsQuery.isFetchingNextPage}
              onLoadMore={() => {
                void filmsQuery.fetchNextPage()
              }}
            />
          ) : (
            <>
              {filmsErr != null ? (
                <ListErrorState
                  message={filmsErr}
                  onRetry={() => {
                    void filmsQuery.refetch()
                  }}
                />
              ) : null}

              {filmsErr == null && filmsQuery.isPending ? (
                <InlineLoadingState message="Загрузка фильмов…" />
              ) : null}

              {filmsErr == null && !filmsQuery.isPending && filmsQuery.films.length === 0 ? (
                <p className="filmony-text-panel py-6 text-center text-sm text-(--tgui--hint_color)">
                  В коллекции пока нет фильмов.
                </p>
              ) : null}

              {filmsErr == null && filmsQuery.films.length > 0 ? (
                <>
                  <CollectionRouteMap
                    films={filmsQuery.films}
                    collectionSlug={collection.slug}
                    progressPercent={progressPercent}
                  />
                  {filmsQuery.hasNextPage ? (
                    <div className="px-2 pb-4">
                      <LoadMoreButton
                        busy={filmsQuery.isFetchingNextPage}
                        onClick={() => {
                          void filmsQuery.fetchNextPage()
                        }}
                      />
                    </div>
                  ) : null}
                </>
              ) : null}
            </>
          )}
        </>
      ) : null}
    </CatalogPageShell>
  )
}
