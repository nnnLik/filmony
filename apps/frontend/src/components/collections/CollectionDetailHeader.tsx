import { Button } from '@telegram-apps/telegram-ui'

import type { CollectionSummary } from '../../api/collectionsTypes'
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

type CollectionDetailHeaderProps = {
  collection: CollectionSummary
  className?: string
  onOpenTicket?: () => void
}

export function CollectionDetailHeader({ collection, className, onOpenTicket }: CollectionDetailHeaderProps) {
  const isDirector = collection.kind === 'director'
  const cover = isDirector ? coverSrc(collection.cover_url) : undefined
  const description = collection.description?.trim() ?? ''
  const showFilmographySubtitle = isDirector && description === ''

  return (
    <div
      className={`rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) p-4 ${className ?? ''}`}
    >
      <div className="flex items-start gap-3">
        {isDirector && cover != null ? (
          <div className="size-14 shrink-0 overflow-hidden rounded-full bg-[color-mix(in_srgb,var(--tgui--bg_color)_88%,transparent)]">
            <img
              src={cover}
              alt=""
              className="size-full object-cover"
              loading="lazy"
              decoding="async"
            />
          </div>
        ) : null}
        <div className="min-w-0 flex-1">
          <div className="flex items-start gap-2">
            <h1 className="min-w-0 flex-1 text-lg font-semibold text-(--tgui--text_color)">
              {collection.title}
            </h1>
            {onOpenTicket != null ? (
              <Button mode="gray" size="s" className="shrink-0" onClick={onOpenTicket}>
                Билет
              </Button>
            ) : null}
          </div>
          {description !== '' ? (
            <p className="filmony-text-panel mt-2 text-sm leading-relaxed text-(--tgui--hint_color)">
              {description}
            </p>
          ) : showFilmographySubtitle ? (
            <p className="mt-1 text-sm text-(--tgui--hint_color)">Фильмография</p>
          ) : null}
        </div>
      </div>
      <CollectionProgressBar progress={collection.viewer_progress} className="mt-4" />
    </div>
  )
}
