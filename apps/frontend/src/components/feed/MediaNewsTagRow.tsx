import { mediaNewsDisplayTags } from '../../lib/mediaNewsTags'

import { FeedMetaTagChip } from './FeedMetaTagChip'

export type MediaNewsTagRowProps = {
  sourceSlug: string
  title: string
}

export function MediaNewsTagRow({ sourceSlug, title }: MediaNewsTagRowProps) {
  const tags = mediaNewsDisplayTags(sourceSlug, title)
  return (
    <div className="flex min-w-0 flex-1 flex-wrap items-center gap-1">
      {tags.map((tag) => (
        <FeedMetaTagChip key={tag} variant="card">
          {tag}
        </FeedMetaTagChip>
      ))}
    </div>
  )
}
