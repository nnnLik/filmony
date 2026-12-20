import type { UserCardCategorySnippet } from '../../api/profileTypes'

import { feedMetaTagChipClassName } from '../feed/FeedMetaTagChip'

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
  const base = `${feedMetaTagChipClassName} max-w-full border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_40%,transparent)] bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_12%,transparent)] text-(--tgui--text_color)`
  return (
    <span className={[base, className].filter(Boolean).join(' ')} title="Полка">
      {raw}
    </span>
  )
}
