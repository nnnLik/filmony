import { useEffect, useMemo, useRef, useState } from 'react'

import type { RatingSpectrumBucket } from '../../../lib/ratingSpectrumBuckets'
import { RATING_SPECTRUM_BUCKET_VALUES } from '../../../lib/ratingSpectrumBuckets'
import { copy } from '../../../lib/copy/ru'

import './ProfileRatingSpectrum.css'

export type ProfileRatingSpectrumProps = {
  counts: readonly number[]
  selectedBucket: RatingSpectrumBucket | ''
  onBucketChange: (bucket: RatingSpectrumBucket | '') => void
  totalCount: number
  className?: string
}

const SLOT_HEIGHT_PX = 108
const SHRINK_DISTANCE_PX = 56

function maxCount(counts: readonly number[]): number {
  let max = 1
  for (const n of counts) {
    if (n > max) max = n
  }
  return max
}

export function ProfileRatingSpectrum({
  counts,
  selectedBucket,
  onBucketChange,
  totalCount,
  className = '',
}: ProfileRatingSpectrumProps) {
  const hostRef = useRef<HTMLDivElement>(null)
  const [shrinkT, setShrinkT] = useState(0)
  const normalizedCounts = useMemo(() => {
    if (counts.length === 10) {
      return counts
    }
    return Array.from({ length: 10 }, (_, index) => counts[index] ?? 0)
  }, [counts])
  const barMax = maxCount(normalizedCounts)
  const scale = 1 - shrinkT * 0.14
  const selectedCount =
    selectedBucket === '' ? totalCount : (normalizedCounts[selectedBucket - 1] ?? 0)
  const sideLabel =
    selectedBucket === ''
      ? copy.profile.projector.spectrumAll(totalCount)
      : copy.profile.projector.spectrumFiltered(selectedCount, selectedBucket)

  useEffect(() => {
    const onScroll = () => {
      const el = hostRef.current
      if (el == null) return
      const top = el.getBoundingClientRect().top
      const t = Math.min(1, Math.max(0, (0 - top + SHRINK_DISTANCE_PX) / SHRINK_DISTANCE_PX))
      setShrinkT(t)
    }
    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => window.removeEventListener('scroll', onScroll)
  }, [])

  const toggleBucket = (bucket: RatingSpectrumBucket) => {
    onBucketChange(selectedBucket === bucket ? '' : bucket)
  }

  return (
    <div
      ref={hostRef}
      className={`profile-rating-spectrum ${className}`.trim()}
      style={{ height: SLOT_HEIGHT_PX }}
      aria-label={copy.profile.projector.spectrumAria}
    >
      <div className="profile-rating-spectrum__inner" style={{ transform: `scale(${scale})` }}>
        <div className="profile-rating-spectrum__head">
          <p className="profile-rating-spectrum__title">{copy.profile.projector.spectrumTitle}</p>
          <p className="profile-rating-spectrum__meta">{sideLabel}</p>
        </div>
        <div className="profile-rating-spectrum__bars" role="group">
          {RATING_SPECTRUM_BUCKET_VALUES.map((bucket, index) => {
            const count = normalizedCounts[index] ?? 0
            const height = count <= 0 ? 4 : Math.max(8, Math.round((count / barMax) * 44))
            const pressed = selectedBucket === bucket
            return (
              <button
                key={bucket}
                type="button"
                className={`profile-rating-spectrum__bar${pressed ? ' profile-rating-spectrum__bar--selected' : ''}`}
                aria-pressed={pressed}
                aria-label={copy.profile.projector.spectrumBucketAria(bucket, count)}
                onClick={() => toggleBucket(bucket)}
              >
                <span className="profile-rating-spectrum__fill" style={{ height: `${height}px` }} />
                <span className="profile-rating-spectrum__bucket">{bucket}</span>
              </button>
            )
          })}
        </div>
      </div>
    </div>
  )
}
