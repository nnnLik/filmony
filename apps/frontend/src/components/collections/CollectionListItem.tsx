import type { CSSProperties } from 'react'
import { Link } from 'react-router'

import type { CollectionSummary } from '../../api/collectionsTypes'
import {
  collectionNextFilm,
  collectionPercent,
  collectionProgressCopy,
  posterThumbSrc,
} from './collectionListShared'
import { CollectionProgressBar } from './CollectionProgressBar'
import { PosterImage } from '../ui/PosterImage'

function descriptionSnippet(description: string | null, maxLen = 120): string | null {
  if (description == null || description.trim() === '') {
    return null
  }
  const trimmed = description.trim()
  if (trimmed.length <= maxLen) {
    return trimmed
  }
  return `${trimmed.slice(0, maxLen - 1).trimEnd()}…`
}

const CARD_SURFACE =
  'rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_88%,transparent)] px-4 py-3.5'

type CollectionListItemProps = {
  collection: CollectionSummary
  className?: string
  style?: CSSProperties
}

export function CollectionListItem({ collection, className, style }: CollectionListItemProps) {
  const snippet = descriptionSnippet(collection.description)
  const percent = collectionPercent(collection.viewer_progress)
  const { remainingLabel, etaLabel } = collectionProgressCopy(collection)
  const previews = collection.next_films_preview ?? []
  const nextFilm = collectionNextFilm(previews)
  const collectionHref = `/collections/${encodeURIComponent(collection.slug)}`

  return (
    <li className={`${CARD_SURFACE}${className != null ? ` ${className}` : ''}`} style={style}>
      <Link
        to={collectionHref}
        className="block no-underline outline-none focus-visible:ring-2 focus-visible:ring-(--tgui--link_color) active:opacity-95"
      >
        <div className="flex items-start justify-between gap-3">
          <div className="min-w-0 flex-1">
            <p className="line-clamp-2 text-[15px] font-semibold text-(--tgui--text_color)">
              {collection.title}
            </p>
            {snippet != null ? (
              <p className="mt-1 line-clamp-2 text-sm text-(--tgui--hint_color)">{snippet}</p>
            ) : null}
            {remainingLabel != null ? (
              <p className="mt-1.5 text-xs font-medium text-(--tgui--text_color)">{remainingLabel}</p>
            ) : null}
            {etaLabel != null ? (
              <p className="mt-0.5 text-[11px] text-(--tgui--hint_color)">{etaLabel}</p>
            ) : null}
          </div>
          {percent != null ? (
            <span className="shrink-0 rounded-full bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_16%,transparent)] px-2 py-0.5 text-xs font-semibold text-(--filmony-mint,#5eead4) tabular-nums">
              {percent}%
            </span>
          ) : null}
        </div>
        {collection.viewer_progress != null ? (
          <CollectionProgressBar progress={collection.viewer_progress} className="mt-3" />
        ) : null}
        {previews.length > 0 ? (
          <div className="mt-3 flex gap-1.5" aria-hidden>
            {previews.slice(0, 3).map((film) => {
              const src = posterThumbSrc(film.poster_url)
              return (
                <div
                  key={film.film_id}
                  className="h-16 w-11 shrink-0 overflow-hidden rounded-md bg-(--tgui--secondary_bg_color)"
                >
                  {src != null ? (
                    <PosterImage src={src} alt="" className="size-full h-full" />
                  ) : null}
                </div>
              )
            })}
          </div>
        ) : null}
      </Link>
      {nextFilm != null ? (
        <Link
          to={`/films/${encodeURIComponent(String(nextFilm.film_id))}`}
          className="mt-3 inline-flex rounded-full bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_14%,transparent)] px-3 py-1.5 text-xs font-semibold text-(--tgui--link_color) no-underline active:opacity-80"
        >
          Следующий в списке
        </Link>
      ) : null}
    </li>
  )
}
