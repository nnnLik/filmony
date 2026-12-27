import {
  mediaNewsPrimaryTypeLabel,
  mediaNewsSourceDisplayLabel,
} from '../../lib/mediaNewsTags'

export type MediaNewsTagRowProps = {
  sourceSlug: string
  title: string
  sourceLabel?: string | null
}

export function MediaNewsTagRow({ sourceSlug, title, sourceLabel }: MediaNewsTagRowProps) {
  const typeLabel = mediaNewsPrimaryTypeLabel(title)
  const source = mediaNewsSourceDisplayLabel(sourceSlug, sourceLabel)

  return (
    <p className="min-w-0 flex-1 truncate text-xs text-(--tgui--hint_color)">
      <span className="font-semibold text-(--tgui--text_color)">{typeLabel}</span>
      <span aria-hidden> · </span>
      <span className="text-(--tgui--hint_color)">{source}</span>
    </p>
  )
}
