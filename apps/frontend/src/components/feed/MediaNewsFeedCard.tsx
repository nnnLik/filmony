import { Title } from '@telegram-apps/telegram-ui'
import { useCallback, type KeyboardEvent } from 'react'

import type { MediaNewsInFeed } from '../../api/feedListPageTypes'
import { openExternalUrl } from '../../lib/openExternalUrl'

export type MediaNewsFeedCardProps = {
  item: MediaNewsInFeed
}

export function MediaNewsFeedCard({ item }: MediaNewsFeedCardProps) {
  const openArticle = useCallback(() => {
    openExternalUrl(item.link)
  }, [item.link])

  const onKeyDown = useCallback(
    (event: KeyboardEvent<HTMLElement>) => {
      if (event.key === 'Enter' || event.key === ' ') {
        event.preventDefault()
        openArticle()
      }
    },
    [openArticle],
  )

  const imageUrl = item.image_url?.trim() ?? ''
  const hasImage = imageUrl !== ''
  const summary = item.summary.trim()

  return (
    <article
      data-testid={`feed-news-${item.id}`}
      role="button"
      tabIndex={0}
      onClick={openArticle}
      onKeyDown={onKeyDown}
      className="flex max-w-full cursor-pointer flex-col gap-2 overflow-hidden rounded-2xl border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_96%,transparent)] p-2.5 shadow-[0_10px_40px_-14px_rgba(0,0,0,0.45)] transition-opacity hover:opacity-[0.97]"
    >
      <p className="px-0.5 text-[10px] font-medium uppercase tracking-wide text-(--tgui--hint_color)">
        {item.source_label}
      </p>
      {hasImage ? (
        <div className="overflow-hidden rounded-xl bg-(--tgui--divider_color)">
          <img src={imageUrl} alt="" className="block max-h-48 w-full object-cover" />
        </div>
      ) : null}
      <Title level="3" weight="2" className="px-0.5 text-[15px]! leading-snug">
        {item.title}
      </Title>
      {summary !== '' ? (
        <p className="line-clamp-3 px-0.5 text-[13px] leading-relaxed text-(--tgui--text_color)">
          {item.summary}
        </p>
      ) : null}
    </article>
  )
}
