import { useCallback, useState } from 'react'
import { useNavigate, useParams } from 'react-router'

import { CollectionDetailHeader } from '../components/collections/CollectionDetailHeader'
import { CollectionTicketSheet } from '../components/collections/CollectionTicketSheet'
import { CollectionTonightCard } from '../components/collections/CollectionTonightCard'
import { CollectionWall } from '../components/collections/CollectionWall'
import { collectionPercent } from '../components/collections/collectionListShared'
import { CatalogPageShell } from '../components/layout/CatalogPageShell'
import { DetailPageSkeleton } from '../components/ui/DetailPageSkeleton'
import { InlineLoadingState } from '../components/ui/InlineLoadingState'
import { ListErrorState } from '../components/ui/ListErrorState'
import { LoadMoreButton } from '../components/ui/LoadMoreButton'
import { PageErrorState } from '../components/ui/PageErrorState'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { useAuthReadyGate } from '../hooks/useAuthReadyGate'
import { useCollectionDetail } from '../hooks/useCollectionDetail'
import { useCollectionFilmsInfinite } from '../hooks/useCollectionFilmsInfinite'
import { collectionsIndexBackHref } from '../lib/collectionsCatalogSource'
import { formatQueryError } from '../lib/formatQueryError'
import { useNativeBackButton } from '../lib/telegram/nativeControls'

export function CollectionDetailPage() {
  const navigate = useNavigate()
  const { isAuthPending } = useAuthReadyGate()
  const { slug: rawSlug } = useParams<{ slug: string }>()
  const slug = rawSlug?.trim() ?? ''
  const [ticketOpen, setTicketOpen] = useState(false)

  const summaryQuery = useCollectionDetail(slug)
  const filmsQuery = useCollectionFilmsInfinite(slug, {
    enabled: summaryQuery.isSuccess,
  })

  const collection = summaryQuery.data
  const backHref = collection != null ? collectionsIndexBackHref(collection) : '/collections'
  const handleNavigateBack = useCallback(() => {
    void navigate(backHref)
  }, [backHref, navigate])
  useNativeBackButton(handleNavigateBack)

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

  const progressPercent =
    collection != null
      ? (collectionPercent(collection.viewer_progress) ?? undefined)
      : undefined

  const openTicket = () => {
    setTicketOpen(true)
  }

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
          <CollectionDetailHeader collection={collection} onOpenTicket={openTicket} />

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
              <CollectionTonightCard
                collection={collection}
                films={filmsQuery.films}
                onOpenTicket={openTicket}
              />
              <CollectionWall films={filmsQuery.films} progressPercent={progressPercent} />
              {filmsQuery.hasNextPage ? (
                <LoadMoreButton
                  busy={filmsQuery.isFetchingNextPage}
                  onClick={() => {
                    void filmsQuery.fetchNextPage()
                  }}
                />
              ) : null}
            </>
          ) : null}

          {ticketOpen ? (
            <CollectionTicketSheet
              collection={collection}
              films={filmsQuery.films}
              onClose={() => {
                setTicketOpen(false)
              }}
            />
          ) : null}
        </>
      ) : null}
    </CatalogPageShell>
  )
}
