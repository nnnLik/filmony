import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'

import { getCollectionNextFilm } from '../../api/collectionsApi'
import type { CollectionSummary } from '../../api/collectionsTypes'
import { collectionProgressPercent } from '../../lib/collectionProgress'

export type FilmCollectionsStripProps = {
  items: CollectionSummary[] | null
  className?: string
}

function FilmCollectionsSkeleton() {
  return (
    <div className="mt-3 flex gap-2 overflow-hidden" aria-hidden>
      {[0, 1, 2].map((i) => (
        <div
          key={i}
          className="h-20 w-full max-w-xs shrink-0 animate-pulse rounded-xl bg-[color-mix(in_srgb,var(--tgui--hint_color)_14%,transparent)]"
        />
      ))}
    </div>
  )
}

function CollectionNextLink({ slug }: { slug: string }) {
  const nextQuery = useQuery({
    queryKey: ['collection-next-film', slug],
    queryFn: () => getCollectionNextFilm(slug),
    staleTime: 60_000,
  })
  const next = nextQuery.data
  if (next == null) {
    return null
  }
  return (
    <Link
      to={`/films/${encodeURIComponent(String(next.film_id))}`}
      className="mt-2 inline-flex text-xs font-semibold text-(--tgui--link_color) no-underline"
      onClick={(e) => e.stopPropagation()}
    >
      Следующий в списке
    </Link>
  )
}

export function FilmCollectionsStrip({ items, className = '' }: FilmCollectionsStripProps) {
  if (items != null && items.length === 0) {
    return null
  }

  return (
    <section
      className={`rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_94%,transparent)] p-3.5 shadow-[inset_0_1px_0_rgba(255,255,255,0.04)] sm:p-4 ${className}`.trim()}
    >
      <p className="text-[10px] font-semibold tracking-[0.2em] text-(--tgui--hint_color) uppercase">
        В коллекциях
      </p>
      {items == null ? (
        <FilmCollectionsSkeleton />
      ) : (
        <ul className="mt-3 list-none space-y-2 p-0">
          {items.map((collection) => {
            const percent = collectionProgressPercent(collection.viewer_progress)
            return (
              <li key={collection.slug}>
                <div className="rounded-xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_88%,transparent)] px-3 py-2.5">
                  <Link
                    to={`/collections/${encodeURIComponent(collection.slug)}`}
                    className="block no-underline active:opacity-90"
                  >
                    <div className="flex items-center justify-between gap-2">
                      <span className="min-w-0 truncate text-sm font-semibold text-(--tgui--text_color)">
                        {collection.title}
                      </span>
                      {percent != null ? (
                        <span className="shrink-0 text-xs font-semibold text-(--filmony-mint,#5eead4) tabular-nums">
                          {percent}%
                        </span>
                      ) : null}
                    </div>
                  </Link>
                  <CollectionNextLink slug={collection.slug} />
                </div>
              </li>
            )
          })}
        </ul>
      )}
    </section>
  )
}
