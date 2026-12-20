import type { ReactNode } from 'react'

/** Единый layout чипов в ленте (без сжатия во flex). */
export const feedMetaTagChipClassName =
  'inline-flex max-w-[140px] shrink-0 items-center truncate rounded-md border px-1.5 py-0.5 text-[10px] font-medium leading-none'

export type FeedMetaTagChipProps = {
  children: ReactNode
  title?: string
  className?: string
}

/** Нейтральный тег: свои теги карточки, тип новости, источник СМИ. */
export function FeedMetaTagChip({ children, title, className }: FeedMetaTagChipProps) {
  return (
    <span
      title={title}
      className={[
        feedMetaTagChipClassName,
        'border-(--tgui--divider_color) bg-(--tgui--section_bg_color) text-(--tgui--hint_color)',
        className,
      ]
        .filter(Boolean)
        .join(' ')}
    >
      {children}
    </span>
  )
}
