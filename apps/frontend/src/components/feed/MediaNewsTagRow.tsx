import { mediaNewsDisplayTags } from '../../lib/mediaNewsTags'

export type MediaNewsTagRowProps = {
  sourceSlug: string
  title: string
}

export function MediaNewsTagRow({ sourceSlug, title }: MediaNewsTagRowProps) {
  const tags = mediaNewsDisplayTags(sourceSlug, title)
  return (
    <div className="flex min-w-0 flex-1 flex-wrap items-center gap-0.5">
      {tags.map((tag) => (
        <span
          key={tag}
          className="max-w-[140px] truncate rounded-md border border-(--tgui--divider_color) bg-(--tgui--section_bg_color) px-1.5 py-0.5 text-[10px] lowercase text-(--tgui--hint_color)"
        >
          {tag}
        </span>
      ))}
    </div>
  )
}
