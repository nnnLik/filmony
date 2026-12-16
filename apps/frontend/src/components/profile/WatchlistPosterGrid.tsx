import { Users } from 'lucide-react'

import type { WatchlistEntryItem } from '../../api/profileTypes'
import { watchlistEntryOpenPath } from '../../lib/watchlistEntryOpenPath'
import { PosterGrid } from '../cards/PosterGrid'
import { PosterTile } from '../cards/PosterTile'

type WatchlistPosterGridProps = {
  items: WatchlistEntryItem[]
}

function watchlistItemTitle(item: WatchlistEntryItem): string {
  return item.title || item.film_title || 'Untitled'
}

function watchlistItemPoster(item: WatchlistEntryItem): string | null {
  return item.poster_url ?? item.film_poster_url ?? null
}

function WatchlistPosterCell({ item }: { item: WatchlistEntryItem }) {
  const title = watchlistItemTitle(item)
  const poster = watchlistItemPoster(item)
  const href = watchlistEntryOpenPath(item)
  const hasWatchWith =
    (item.watch_with_user_ids != null && item.watch_with_user_ids.length > 0) ||
    (item.watch_with_user_id != null && item.watch_with_user_id !== '')

  const badge = hasWatchWith ? (
    <span
      className="absolute bottom-1.5 left-1.5 flex items-center gap-0.5 rounded-md bg-[color-mix(in_srgb,var(--tgui--bg_color)_82%,transparent)] px-1.5 py-0.5 text-[10px] font-medium text-(--tgui--text_color) shadow-sm backdrop-blur-sm"
      title="Смотреть вместе"
    >
      <Users className="block" size={11} strokeWidth={2} aria-hidden />
      Вместе
    </span>
  ) : null

  return (
    <PosterTile
      posterUrl={poster}
      title={title}
      href={href}
      ariaLabel={href == null ? `«${title}» в списке «Позже»` : `Открыть «${title}»`}
      overlay={badge}
    />
  )
}

export function WatchlistPosterGrid({ items }: WatchlistPosterGridProps) {
  return (
    <PosterGrid>
      {items.map((item) => (
        <WatchlistPosterCell key={item.entry_id} item={item} />
      ))}
    </PosterGrid>
  )
}
