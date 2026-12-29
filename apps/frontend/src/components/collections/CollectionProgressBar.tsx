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

const FILM_STRIP_PERFORATION: CSSProperties = {
  backgroundImage: [
    'repeating-radial-gradient(circle at 50% 3.5px, color-mix(in srgb, var(--tgui--bg_color) 88%, #000) 0 1.75px, transparent 1.75px 3.5px)',
    'repeating-radial-gradient(circle at 50% calc(100% - 3.5px), color-mix(in srgb, var(--tgui--bg_color) 88%, #000) 0 1.75px, transparent 1.75px 3.5px)',
  ].join(', '),
  backgroundSize: '10px 100%, 10px 100%',
  backgroundRepeat: 'repeat-x',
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
      <div
        className="relative mt-1.5 h-3.5 overflow-hidden rounded-sm border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) ring-1 ring-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_14%,transparent)]"
        role="progressbar"
        aria-valuenow={percent}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-label={`Прогресс: ${rated} из ${total}`}
        style={FILM_STRIP_PERFORATION}
      >
        <div
          className="absolute inset-y-0 left-0 bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_62%,var(--tgui--secondary_bg_color))] transition-[width]"
          style={{ width: `${percent}%`, ...FILM_STRIP_PERFORATION }}
        />
      </div>
    </div>
  )
}
