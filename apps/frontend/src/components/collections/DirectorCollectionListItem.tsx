import { Link } from 'react-router'

import type { CollectionSummary, UserCollectionProgress } from '../../api/collectionsTypes'
import { formatFilmsCount } from '../../lib/formatRuPlural'
import { resolveApiMediaUrl } from '../../lib/resolveApiMediaUrl'

import { CollectionProgressBar } from './CollectionProgressBar'

function coverSrc(url: string | null): string | undefined {
  if (url == null || url.trim() === '') {
    return undefined
  }
  const trimmed = url.trim()
  if (trimmed.startsWith('http://') || trimmed.startsWith('https://')) {
    return trimmed
  }
  return resolveApiMediaUrl(trimmed)
}

function progressPercent(progress: UserCollectionProgress): number {
  if (progress.total_count <= 0) {
    return 0
  }
  return Math.min(100, Math.round((progress.rated_count / progress.total_count) * 100))
}

type DirectorCollectionListItemProps = {
  collection: CollectionSummary
}

export function DirectorCollectionListItem({ collection }: DirectorCollectionListItemProps) {
  const cover = coverSrc(collection.cover_url)
  const percent =
    collection.viewer_progress != null ? progressPercent(collection.viewer_progress) : null
  const initial = collection.title.trim().slice(0, 1).toUpperCase() || '?'

  return (
    <li>
      <Link
        to={`/collections/${encodeURIComponent(collection.slug)}`}
        className="block rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_88%,transparent)] px-4 py-3.5 no-underline outline-none transition-[background-color,border-color] active:bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_96%,transparent)] focus-visible:ring-2 focus-visible:ring-(--tgui--link_color)"
      >
        <div className="flex items-start gap-3">
          <div className="size-12 shrink-0 overflow-hidden rounded-full bg-(--tgui--secondary_bg_color)">
            {cover != null ? (
              <img
                src={cover}
                alt=""
                className="size-full object-cover"
                loading="lazy"
                decoding="async"
              />
            ) : (
              <div className="flex size-full items-center justify-center text-base font-semibold text-(--tgui--hint_color)">
                {initial}
              </div>
            )}
          </div>
          <div className="flex min-w-0 flex-1 items-start justify-between gap-3">
            <div className="min-w-0 flex-1">
              <p className="line-clamp-2 text-[15px] font-semibold text-(--tgui--text_color)">
                {collection.title}
              </p>
              <p className="mt-1.5 text-xs text-(--tgui--hint_color)">
                {formatFilmsCount(collection.film_count)}
              </p>
            </div>
            {percent != null ? (
              <span className="shrink-0 rounded-full bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_16%,transparent)] px-2 py-0.5 text-xs font-semibold tabular-nums text-(--filmony-mint,#5eead4)">
                {percent}%
              </span>
            ) : null}
          </div>
        </div>
        {collection.viewer_progress != null ? (
          <CollectionProgressBar progress={collection.viewer_progress} className="mt-3" />
        ) : null}
      </Link>
    </li>
  )
}
