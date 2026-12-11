import { useEffect } from 'react'

import type { YearRecapSlide } from '../../api/yearRecapTypes'

function num(value: unknown): number | null {
  return typeof value === 'number' && Number.isFinite(value) ? value : null
}

function posterUrls(data: Record<string, unknown>): string[] {
  const raw = data.spotlight_posters ?? data.mosaic_posters
  if (!Array.isArray(raw)) return []
  return raw.filter((u): u is string => typeof u === 'string' && u.length > 0).slice(0, 5)
}

type YearRecapContrastHeroProps = {
  slide: YearRecapSlide
  reducedMotion: boolean
  onReveal?: () => void
}

export function YearRecapContrastHero({ slide, reducedMotion, onReveal }: YearRecapContrastHeroProps) {
  const data = slide.data
  const avgUser = num(data.avg_user)
  const avgKp = num(data.avg_kinopoisk)
  const delta =
    avgUser != null && avgKp != null
      ? avgUser - avgKp
      : Number.parseFloat(slide.big_value.replace(',', '.')) || 0
  const stricter = delta < 0
  const posters = posterUrls(data)
  const userHeight = avgUser != null ? Math.min(100, Math.max(12, (avgUser / 10) * 100)) : 62
  const kpHeight = avgKp != null ? Math.min(100, Math.max(12, (avgKp / 10) * 100)) : 68

  useEffect(() => {
    if (onReveal == null) return
    const id = window.setTimeout(() => onReveal(), reducedMotion ? 80 : 720)
    return () => window.clearTimeout(id)
  }, [onReveal, reducedMotion])

  return (
    <div className="relative flex size-full max-w-md flex-col items-center justify-center gap-4 px-2">
      {posters.length > 0 ? (
        <div className="pointer-events-none absolute inset-0 overflow-hidden" aria-hidden>
          {posters.map((url, index) => (
            <div
              key={`${url}-${index}`}
              className={`absolute w-[22%] max-w-[4.5rem] overflow-hidden rounded-lg opacity-35 shadow-lg ${reducedMotion ? '' : 'yr-float-orb'}`}
              style={{
                left: `${8 + index * 18}%`,
                top: `${6 + (index % 2) * 10}%`,
                aspectRatio: '2 / 3',
                rotate: index % 2 === 0 ? '-10deg' : '8deg',
                animationDelay: `${index * 0.25}s`,
                ['--yr-dx' as string]: index % 2 === 0 ? '5px' : '-5px',
                ['--yr-dy' as string]: '-7px',
              }}
            >
              <img src={url} alt="" className="size-full object-cover" loading="lazy" />
            </div>
          ))}
        </div>
      ) : null}

      <ContrastDeltaBadge delta={delta} stricter={stricter} reducedMotion={reducedMotion} />

      <div className="relative z-10 flex w-full max-w-[17rem] items-end justify-center gap-5">
        <RatingBar
          label="Ты"
          value={avgUser}
          heightPct={userHeight}
          accent="var(--yr-accent)"
          reducedMotion={reducedMotion}
          delayMs={120}
        />
        <RatingBar
          label="КП"
          value={avgKp}
          heightPct={kpHeight}
          accent="color-mix(in srgb, var(--filmony-mint) 85%, white)"
          reducedMotion={reducedMotion}
          delayMs={220}
        />
      </div>

      <p className="relative z-10 text-center text-[11px] uppercase tracking-[0.18em] text-(--filmony-muted)">
        {stricter ? 'средняя оценка · строже агрегата' : 'средняя оценка · щедрее агрегата'}
      </p>
    </div>
  )
}

function ContrastDeltaBadge({
  delta,
  stricter,
  reducedMotion,
}: {
  delta: number
  stricter: boolean
  reducedMotion: boolean
}) {
  const label = `${delta >= 0 ? '+' : ''}${delta.toFixed(1)}`
  return (
    <div
      className={`relative z-10 flex size-32 items-center justify-center rounded-full border-4 sm:size-36 ${reducedMotion ? '' : 'yr-contrast-delta-pop'}`}
      style={{
        borderColor: 'color-mix(in srgb, var(--yr-accent) 55%, transparent)',
        boxShadow: `0 0 48px color-mix(in srgb, var(--yr-accent) ${stricter ? '22%' : '32%'}, transparent)`,
      }}
    >
      <span
        className="yr-display text-3xl font-black tabular-nums tracking-tight sm:text-4xl"
        style={{ color: 'var(--yr-accent)' }}
      >
        {label}
      </span>
    </div>
  )
}

function RatingBar({
  label,
  value,
  heightPct,
  accent,
  reducedMotion,
  delayMs,
}: {
  label: string
  value: number | null
  heightPct: number
  accent: string
  reducedMotion: boolean
  delayMs: number
}) {
  return (
    <div className="flex w-[4.25rem] flex-col items-center gap-2">
      <div className="relative flex h-28 w-full items-end justify-center overflow-hidden rounded-2xl bg-(--filmony-surface)/60 sm:h-32">
        <div
          className={reducedMotion ? 'w-full' : 'yr-contrast-bar-grow w-full'}
          style={{
            height: `${heightPct}%`,
            background: `linear-gradient(to top, color-mix(in srgb, ${accent} 22%, transparent), ${accent})`,
            animationDelay: reducedMotion ? undefined : `${delayMs}ms`,
            borderRadius: '0.75rem 0.75rem 0.25rem 0.25rem',
            boxShadow: `0 -8px 28px color-mix(in srgb, ${accent} 35%, transparent)`,
          }}
        />
      </div>
      <span className="text-xs font-semibold uppercase tracking-wide text-(--filmony-muted)">{label}</span>
      <span className="yr-display text-lg font-black tabular-nums text-(--filmony-text)">
        {value != null ? value.toFixed(1) : '—'}
      </span>
    </div>
  )
}
