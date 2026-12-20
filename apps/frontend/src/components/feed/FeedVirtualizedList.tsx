import { useVirtualizer } from '@tanstack/react-virtual'
import { type RefObject } from 'react'

import type { FeedMovieCardPage } from '../../api/feedListPageTypes'

export type FeedVirtualizedListProps = {
  scrollRef: RefObject<HTMLElement | null>
  items: FeedMovieCardPage['items']
  renderItem: (entry: FeedMovieCardPage['items'][number], index: number) => React.ReactNode
}

const ESTIMATE_ROW_PX = 420

export function FeedVirtualizedList({ scrollRef, items, renderItem }: FeedVirtualizedListProps) {
  const virtualizer = useVirtualizer({
    count: items.length,
    getScrollElement: () => scrollRef.current,
    estimateSize: () => ESTIMATE_ROW_PX,
    overscan: 4,
    getItemKey: (index) => {
      const entry = items[index]
      if (entry == null) {
        return index
      }
      if (entry.kind === 'media_news') {
        return `news-${entry.id}`
      }
      return entry.kind === 'feed_post' ? `post-${entry.id}` : `card-${entry.id}`
    },
  })

  return (
    <div className="relative w-full" style={{ height: `${virtualizer.getTotalSize()}px` }}>
      {virtualizer.getVirtualItems().map((virtualRow) => {
        const entry = items[virtualRow.index]
        if (entry == null) {
          return null
        }
        return (
          <div
            key={virtualRow.key}
            data-index={virtualRow.index}
            ref={virtualizer.measureElement}
            className="absolute left-0 top-0 w-full pb-5"
            style={{ transform: `translateY(${virtualRow.start}px)` }}
          >
            {renderItem(entry, virtualRow.index)}
          </div>
        )
      })}
    </div>
  )
}
