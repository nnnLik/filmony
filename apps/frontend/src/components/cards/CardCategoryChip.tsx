import type { UserCardCategorySnippet } from '../../api/profileTypes'

import { feedMetaTagChipClassName, feedTagChipCardAccentClassName } from '../feed/FeedMetaTagChip'

/** Small shelf label derived from GET card payload (`category`). */
export function CardCategoryChip({
  category,
  className,
}: {
  category?: UserCardCategorySnippet | null | undefined
  /** Extra Tailwind classes (layout like `max-w-*`, `truncate`). */
  className?: string
}) {
  const raw = typeof category?.name === 'string' ? category.name.trim() : ''
  if (raw === '') return null
  const base = `${feedMetaTagChipClassName} max-w-full ${feedTagChipCardAccentClassName}`
  return (
    <span className={[base, className].filter(Boolean).join(' ')} title="Полка">
      {raw}
    </span>
  )
}
