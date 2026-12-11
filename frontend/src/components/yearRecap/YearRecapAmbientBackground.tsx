import { useMemo } from 'react'

import type { YearRecapFilmItem, YearRecapSlide } from '../../api/yearRecapTypes'

type YearRecapAmbientBackgroundProps = {
  slide: YearRecapSlide
  /** Cover mosaic reused when a slide has no posters of its own. */
  deckPosters?: string[]
  reducedMotion: boolean
}

const ORB_LAYOUT = [
  { top: '8%', left: '-12%', size: '52vw', opacity: 0.35, dx: '8px', dy: '-14px', delay: '0s' },
  { top: '38%', left: '68%', size: '44vw', opacity: 0.28, dx: '-12px', dy: '10px', delay: '1.2s' },
  { top: '62%', left: '10%', size: '38vw', opacity: 0.22, dx: '10px', dy: '8px', delay: '2.4s' },
  { top: '18%', left: '42%', size: '28vw', opacity: 0.18, dx: '-6px', dy: '12px', delay: '0.8s' },
  { top: '72%', left: '55%', size: '32vw', opacity: 0.2, dx: '6px', dy: '-8px', delay: '1.8s' },
] as const

function stringPosterUrls(data: Record<string, unknown>, key: string): string[] {
  const raw = data[key]
  if (!Array.isArray(raw)) return []
  return raw.filter((item): item is string => typeof item === 'string' && item.length > 0)
}

function filmPosterUrls(films: YearRecapFilmItem[]): string[] {
  return films
    .map((film) => film.poster_url)
    .filter((url): url is string => url != null && url.length > 0)
}

function ghostPosterUrls(slide: YearRecapSlide, deckPosters: string[]): string[] {
  const data = slide.data
  const fromMosaic = stringPosterUrls(data, 'mosaic_posters')
  if (fromMosaic.length > 0) return fromMosaic

  const spotlight = stringPosterUrls(data, 'spotlight_posters')
  if (spotlight.length > 0) return spotlight

  if (deckPosters.length > 0) return deckPosters

  const fromGenre = stringPosterUrls(data, 'genre_posters')
  if (fromGenre.length > 0) return fromGenre

  const items = data.items as YearRecapFilmItem[] | undefined
  if (items != null) {
    const fromItems = filmPosterUrls(items)
    if (fromItems.length > 0) return fromItems
  }

  const oldest = data.oldest as YearRecapFilmItem | null | undefined
  const newest = data.newest as YearRecapFilmItem | null | undefined
  const timelineUrls = filmPosterUrls(
    [oldest, newest].filter((film): film is YearRecapFilmItem => film != null),
  )
  if (timelineUrls.length > 0) return timelineUrls

  return []
}

const GHOST_LAYOUT = [
  { top: '6%', left: '4%', rotate: '-12deg', scale: 1.05 },
  { top: '12%', left: '58%', rotate: '8deg', scale: 0.95 },
  { top: '48%', left: '-8%', rotate: '6deg', scale: 1.1 },
  { top: '44%', left: '72%', rotate: '-10deg', scale: 0.9 },
  { top: '70%', left: '22%', rotate: '-6deg', scale: 1 },
  { top: '68%', left: '52%', rotate: '14deg', scale: 0.85 },
] as const

export function YearRecapAmbientBackground({
  slide,
  deckPosters = [],
  reducedMotion,
}: YearRecapAmbientBackgroundProps) {
  const posters = useMemo(
    () => ghostPosterUrls(slide, deckPosters).slice(0, 8),
    [deckPosters, slide],
  )

  return (
    <div
      className="yr-parallax-layer yr-parallax-backdrop pointer-events-none absolute overflow-hidden"
      style={{ inset: '-18%' }}
      aria-hidden
    >
      <div
        className="absolute inset-x-0 top-0 h-[55%]"
        style={{
          background:
            'radial-gradient(80% 70% at 50% 0%, color-mix(in srgb, var(--yr-accent) 32%, transparent) 0%, transparent 72%)',
        }}
      />
      {ORB_LAYOUT.map((orb, index) => (
        <div
          key={`orb-${index}`}
          className={reducedMotion ? undefined : 'yr-float-orb'}
          style={{
            position: 'absolute',
            top: orb.top,
            left: orb.left,
            width: orb.size,
            height: orb.size,
            borderRadius: '50%',
            opacity: orb.opacity,
            background:
              'radial-gradient(circle at 40% 40%, color-mix(in srgb, var(--yr-accent) 55%, transparent), transparent 70%)',
            filter: 'blur(40px)',
            ['--yr-dx' as string]: orb.dx,
            ['--yr-dy' as string]: orb.dy,
            animationDelay: orb.delay,
          }}
        />
      ))}

      {posters.map((url, index) => {
        const layout = GHOST_LAYOUT[index % GHOST_LAYOUT.length]
        return (
          <div
            key={`ghost-${url}-${index}`}
            className={`absolute overflow-hidden rounded-2xl opacity-[0.17] ${reducedMotion ? '' : 'yr-float-orb'}`}
            style={{
              top: layout.top,
              left: layout.left,
              width: '22vw',
              maxWidth: '120px',
              aspectRatio: '2 / 3',
              transform: `rotate(${layout.rotate}) scale(${layout.scale})`,
              filter: 'blur(2px)',
              animationDelay: `${index * 0.35}s`,
              ['--yr-dx' as string]: index % 2 === 0 ? '6px' : '-6px',
              ['--yr-dy' as string]: index % 2 === 0 ? '-10px' : '8px',
            }}
          >
            <img src={url} alt="" className="size-full object-cover" loading="lazy" />
          </div>
        )
      })}
    </div>
  )
}