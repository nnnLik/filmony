import { useCallback, type CSSProperties } from 'react'

function collectionsListItemEnterStyle(index: number): CSSProperties {
  return { '--motion-enter-delay': `${Math.min(index, 7) * 40}ms` } as CSSProperties
}
import { useSearchParams } from 'react-router'

import { CollectionListItem } from '../components/collections/CollectionListItem'
import { CollectionsSourceTabs } from '../components/collections/CollectionsSourceTabs'
import { DirectorCollectionListItem } from '../components/collections/DirectorCollectionListItem'
import { PageHeader } from '../components/layout/PageHeader'
import { PageLoadingState } from '../components/ui/PageLoadingState'
import { EmptyState, ErrorState, LoadingState } from '../components/ui/states'
import { useAuthReadyGate } from '../hooks/useAuthReadyGate'
import { useCollectionsList } from '../hooks/useCollectionsList'
import {
  applyCollectionsCatalogSourceToSearchParams,
  collectionKindForCatalogSource,
  collectionsCatalogEmptyMessage,
  collectionsCatalogSourceFromSearchParams,
  collectionsCatalogSubtitle,
  type CollectionsCatalogSource,
} from '../lib/collectionsCatalogSource'
import { copy } from '../lib/copy/ru'
import { formatQueryError } from '../lib/formatQueryError'
import { usePullToRefresh } from '../hooks/usePullToRefresh'
import { useNativeBackButton } from '../lib/telegram/nativeControls'

export function CollectionsIndexPage() {
  useNativeBackButton(undefined, false)
  const { isAuthPending } = useAuthReadyGate()
  const [searchParams, setSearchParams] = useSearchParams()
  const source = collectionsCatalogSourceFromSearchParams(searchParams)
  const kind = collectionKindForCatalogSource(source)
  const collectionsQuery = useCollectionsList(kind)

  const handleSourceChange = useCallback(
    (next: CollectionsCatalogSource) => {
      setSearchParams((prev) => applyCollectionsCatalogSourceToSearchParams(prev, next), {
        replace: true,
      })
    },
    [setSearchParams],
  )

  const listErr = formatQueryError(collectionsQuery.error, 'Не удалось загрузить коллекции')
  const items = collectionsQuery.data?.items ?? []

  const handlePullRefresh = useCallback(async () => {
    await collectionsQuery.refetch()
  }, [collectionsQuery])

  const { setPullTarget, pullDistance, refreshing } = usePullToRefresh({
    onRefresh: handlePullRefresh,
    disabled: isAuthPending,
  })

  if (isAuthPending) {
    return <PageLoadingState authPending className="bg-(--tgui--bg_color)" />
  }

  return (
    <div className="min-h-full bg-(--tgui--bg_color) text-(--tgui--text_color)">
      <PageHeader
        title="Коллекции"
        tabs={<CollectionsSourceTabs value={source} onChange={handleSourceChange} />}
        subtitle={
          <p className="mt-2 text-[12px] leading-snug text-(--tgui--hint_color)">
            {collectionsCatalogSubtitle(source)}
          </p>
        }
      />
      <main ref={setPullTarget} className="mx-auto max-w-md space-y-4 px-4 pt-4 pb-6">
        {pullDistance > 0 || refreshing ? (
          <p className="pointer-events-none text-center text-xs text-(--tgui--hint_color)">
            {refreshing ? 'Обновляем…' : 'Потяните, чтобы обновить'}
          </p>
        ) : null}
        {collectionsQuery.isPending ? (
          <LoadingState rows={4} layout="rows" aria-label={copy.loading.collections} />
        ) : null}

        {listErr != null ? (
          <ErrorState
            message={listErr}
            onRetry={() => {
              void collectionsQuery.refetch()
            }}
          />
        ) : null}

        {!collectionsQuery.isPending && listErr == null && items.length === 0 ? (
          <EmptyState title={collectionsCatalogEmptyMessage(source)} className="py-8" />
        ) : null}

        {items.length > 0 ? (
          <ul className="space-y-3">
            {items.map((collection, index) => {
              const motionProps = {
                className: 'motion-enter',
                style: collectionsListItemEnterStyle(index),
              }
              return source === 'directors' ? (
                <DirectorCollectionListItem
                  key={collection.slug}
                  collection={collection}
                  {...motionProps}
                />
              ) : (
                <CollectionListItem key={collection.slug} collection={collection} {...motionProps} />
              )
            })}
          </ul>
        ) : null}
      </main>
    </div>
  )
}
