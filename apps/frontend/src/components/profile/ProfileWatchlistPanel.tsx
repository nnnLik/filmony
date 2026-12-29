import { Button } from '@telegram-apps/telegram-ui'
import type { RefObject } from 'react'
import { Link } from 'react-router'

import type { WatchlistEntryItem } from '../../api/profileTypes'
import { ProfileTabSkeleton } from './ProfileTabSkeleton'
import { copy } from '../../lib/copy/ru'
import { WatchlistPosterGrid } from './WatchlistPosterGrid'

type ProfileWatchlistPanelProps = {
  watchlist: { items: WatchlistEntryItem[]; next_cursor: string | null } | null
  error: string | null
  loading?: boolean
  canLoadMore: boolean
  isFetchingNextPage: boolean
  loadMoreRef: RefObject<HTMLDivElement | null>
  /** Own profile only: shows the «+ Добавить» entry point above the grid. */
  showAdd?: boolean
  errorClassName?: string
  emptyClassName?: string
  gridClassName?: string
  loadMoreClassName?: string
}

export function ProfileWatchlistPanel({
  watchlist,
  error,
  loading = false,
  canLoadMore,
  isFetchingNextPage,
  loadMoreRef,
  showAdd = false,
  errorClassName = 'filmony-text-panel mb-2 text-center text-sm text-(--tgui--destructive_text_color)',
  emptyClassName,
  gridClassName = 'px-1',
  loadMoreClassName,
}: ProfileWatchlistPanelProps) {
  const isEmpty = watchlist != null && watchlist.items.length === 0

  return (
    <>
      {error != null ? <p className={errorClassName}>{error}</p> : null}
      {loading ? <ProfileTabSkeleton /> : null}
      {!loading && showAdd && !isEmpty ? (
        <div className="mb-3 flex justify-end px-1">
          <Link to="/watchlist/new" className="no-underline">
            <Button size="s" mode="gray">
              + Добавить
            </Button>
          </Link>
        </div>
      ) : null}
      {!loading && isEmpty ? (
        showAdd ? (
          <div className={`filmony-text-panel flex flex-col items-center gap-4 py-8 text-center ${emptyClassName ?? ''}`}>
            <p className="text-sm text-(--tgui--hint_color)">{copy.profile.watchlistEmpty}</p>
            <Link to="/watchlist/new" className="w-full max-w-xs no-underline">
              <Button stretched>{copy.profile.watchlistAdd}</Button>
            </Link>
            <p className="max-w-xs text-xs leading-snug text-(--tgui--hint_color)">
              {copy.profile.watchlistHint}
            </p>
          </div>
        ) : (
          <p
            className={`filmony-text-panel text-center text-sm text-(--tgui--hint_color) ${emptyClassName ?? 'm-4'}`}
          >
            {copy.profile.watchlistEmptyGuest}
          </p>
        )
      ) : null}
      {!loading && watchlist != null && watchlist.items.length > 0 ? (
        <div className={gridClassName}>
          <WatchlistPosterGrid items={watchlist.items} />
        </div>
      ) : null}
      {canLoadMore ? (
        <div className={loadMoreClassName}>
          <div ref={loadMoreRef} className="mt-2 h-1 w-full shrink-0" aria-hidden />
          {isFetchingNextPage ? (
            <p className="mt-2 text-center text-xs text-(--tgui--hint_color)">Подгружаем список…</p>
          ) : null}
        </div>
      ) : null}
    </>
  )
}
