import { useEffect } from 'react'

import type { YearRecapSlide } from '../../api/yearRecapTypes'

function parseShareStats(slide: YearRecapSlide): [number, number, number] {
  const data = slide.data
  const cards = typeof data.total_cards === 'number' ? data.total_cards : null
  const countries = typeof data.country_count === 'number' ? data.country_count : null
  const decades = typeof data.decade_count === 'number' ? data.decade_count : null
  if (cards != null && countries != null && decades != null) {
    return [cards, countries, decades]
  }
  const parts = slide.big_value.split('/').map((chunk) => Number.parseInt(chunk.trim(), 10))
  if (parts.length === 3 && parts.every((n) => Number.isFinite(n))) return [parts[0], parts[1], parts[2]]
  return [0, 0, 0]
}

function posterUrls(data: Record<string, unknown>): string[] {
  const raw = data.mosaic_posters
  if (!Array.isArray(raw)) return []
  return raw.filter((u): u is string => typeof u === 'string' && u.length > 0).slice(0, 8)
}

const LABELS = ['карточек', 'стран', 'десятилетий'] as const

type YearRecapShareHeroProps = {
  slide: YearRecapSlide
  reducedMotion: boolean
  onReveal?: () => void
}

export function YearRecapShareHero({ slide, reducedMotion, onReveal }: YearRecapShareHeroProps) {
  const [cards, countries, decades] = parseShareStats(slide)
  const values = [cards, countries, decades]
  const posters = posterUrls(slide.data)

  useEffect(() => {
    if (onReveal == null) return
    const id = window.setTimeout(() => onReveal(), reducedMotion ? 80 : 900)
    return () => window.clearTimeout(id)
  }, [onReveal, reducedMotion])

  return (
    <div className="relative flex size-full max-w-md flex-col items-center justify-center gap-5 px-2">
      {posters.length > 0 ? (
        <div
          className={`pointer-events-none absolute left-1/2 top-[6%] size-[min(72vw,16.5rem)] -translate-x-1/2 ${reducedMotion ? '' : 'yr-share-orbit'}`}
          aria-hidden
        >
          {posters.map((url, index) => {
            const angle = (index / posters.length) * 360
            return (
              <div
                key={`${url}-${index}`}
                className="absolute left-1/2 top-1/2 w-[23%] max-w-[4.25rem] -translate-x-1/2 -translate-y-1/2"
                style={{
                  transform: `translate(-50%, -50%) rotate(${angle}deg) translateY(-118%) rotate(-${angle}deg)`,
                }}
              >
                <div className="overflow-hidden rounded-lg shadow-lg ring-1 ring-white/10">
                  <img src={url} alt="" className="aspect-[2/3] w-full object-cover" loading="lazy" />
                </div>
              </div>
            )
          })}
        </div>
      ) : null}

      <div className="relative z-10 grid w-full max-w-[20rem] grid-cols-3 gap-2">
        {values.map((value, index) => (
          <div
            key={LABELS[index]}
            className={`flex flex-col items-center gap-1 rounded-2xl border border-(--filmony-surface) bg-(--filmony-surface)/55 px-2 py-3 backdrop-blur-sm ${reducedMotion ? '' : 'yr-share-stat-pop'}`}
            style={{
              animationDelay: reducedMotion ? undefined : `${index * 110}ms`,
            }}
          >
            <span
              className="yr-display text-2xl font-black tabular-nums leading-none tracking-tight sm:text-3xl"
              style={{ color: 'var(--yr-accent)' }}
            >
              {value}
            </span>
            <span className="text-center text-[10px] font-semibold uppercase leading-tight tracking-wide text-(--filmony-muted)">
              {LABELS[index]}
            </span>
          </div>
        ))}
      </div>
    </div>
  )
}