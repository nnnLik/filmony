import type { ReactNode } from 'react'

/** Единый layout чипов в ленте (без сжатия во flex). */
export const feedMetaTagChipClassName =
  'inline-flex max-w-[140px] shrink-0 items-center truncate rounded-md border px-1.5 py-0.5 text-[10px] font-medium leading-none'

/** Как бейдж «Публичное» / полка на карточке фильма. */
export const feedTagChipCardAccentClassName =
  'border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_38%,transparent)] bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_10%,transparent)] text-(--tgui--text_color)'

/** Как бейдж источника на текстовом посте. */
export const feedTagChipPostAccentClassName =
  'border-[color-mix(in_srgb,var(--filmony-amber,#e8b86d)_42%,transparent)] bg-[color-mix(in_srgb,var(--filmony-amber,#e8b86d)_12%,transparent)] text-(--tgui--text_color)'

export const feedTagChipNeutralClassName =
  'border-(--tgui--divider_color) bg-(--tgui--section_bg_color) text-(--tgui--hint_color)'

export type FeedMetaTagChipVariant = 'neutral' | 'card' | 'post'

const VARIANT_CLASS: Record<FeedMetaTagChipVariant, string> = {
  neutral: feedTagChipNeutralClassName,
  card: feedTagChipCardAccentClassName,
  post: feedTagChipPostAccentClassName,
}

export type FeedMetaTagChipProps = {
  children: ReactNode
  title?: string
  className?: string
  variant?: FeedMetaTagChipVariant
}

export function FeedMetaTagChip({
  children,
  title,
  className,
  variant = 'neutral',
}: FeedMetaTagChipProps) {
  return (
    <span
      title={title}
      className={[feedMetaTagChipClassName, VARIANT_CLASS[variant], className].filter(Boolean).join(' ')}
    >
      {children}
    </span>
  )
}
