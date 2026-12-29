import type { CSSProperties } from 'react'

import type { UserCollectionProgress } from '../../api/collectionsTypes'
import { collectionProgressPercent } from '../../lib/collectionProgress'

type CollectionProgressBarProps = {
  progress: UserCollectionProgress | null | undefined
  className?: string
}

function progressPercent(progress: UserCollectionProgress | null | undefined): number {
  return collectionProgressPercent(progress) ?? 0
}

const PERFORATION_EDGE: CSSProperties = {
  backgroundImage:
    'repeating-radial-gradient(circle at 50% 50%, color-mix(in srgb, var(--tgui--bg_color) 90%, #000) 0 1px, transparent 1px 4px)',
  backgroundSize: '6px 6px',
  backgroundRepeat: 'repeat-x',
  backgroundPosition: 'center',
}

export function CollectionProgressBar({ progress, className }: CollectionProgressBarProps) {
  if (progress == null) {
    return null
  }

  const rated = progress.rated_count
  const total = progress.total_count
  const percent = progressPercent(progress)

  return (
    <div className={className}>
      <div className="text-xs text-(--tgui--hint_color) tabular-nums">
        {rated} / {total}
      </div>
      <div className="relative mt-1.5 flex h-1.5 items-stretch gap-px" role="presentation">
        <div className="h-full w-1 shrink-0 opacity-70" style={PERFORATION_EDGE} aria-hidden />
        <div
          className="relative min-w-0 flex-1 overflow-hidden rounded-sm bg-(--tgui--secondary_bg_color)"
          role="progressbar"
          aria-valuenow={percent}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-label={`Прогресс: ${rated} из ${total}`}
        >
          <div
            className="absolute inset-y-0 left-0 bg-(--filmony-mint) transition-[width]"
            style={{ width: `${percent}%` }}
          />
        </div>
        <div className="h-full w-1 shrink-0 opacity-70" style={PERFORATION_EDGE} aria-hidden />
      </div>
    </div>
  )
}
