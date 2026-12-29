import { useEffect, useMemo, useState, type CSSProperties } from 'react'
import { Link } from 'react-router'

import type { CollectionFilmItem } from '../../api/collectionsTypes'
import { resolveApiMediaUrl } from '../../lib/resolveApiMediaUrl'

const MILESTONE_THRESHOLDS = [25, 50, 75, 100] as const

type MilestoneThreshold = (typeof MILESTONE_THRESHOLDS)[number]

type CollectionRouteMapProps = {
  films: CollectionFilmItem[]
  collectionSlug: string
  progressPercent?: number | null
}

function posterSrc(url: string | null): string | undefined {
  if (url == null || url.trim() === '') {
    return undefined
  }
  const trimmed = url.trim()
  if (trimmed.startsWith('http://') || trimmed.startsWith('https://')) {
    return trimmed
  }
  return resolveApiMediaUrl(trimmed)
}

function milestoneStorageKey(collectionSlug: string, threshold: MilestoneThreshold): string {
  return `filmony.collectionMilestone.${collectionSlug}.${threshold}`
}

function milestoneFilmIndex(filmCount: number, threshold: MilestoneThreshold): number | null {
  if (filmCount <= 0) {
    return null
  }
  const index = Math.ceil((threshold / 100) * filmCount) - 1
  return Math.max(0, Math.min(filmCount - 1, index))
}

function MilestoneBurstOverlay({
  threshold,
  onDone,
}: {
  threshold: MilestoneThreshold
  onDone: () => void
}) {
  const particles = useMemo(
    () =>
      Array.from({ length: 12 }, (_, i) => ({
        id: i,
        angle: (i / 12) * 360,
        delay: `${(i % 4) * 40}ms`,
      })),
    [],
  )

  return (
    <div
      className="pointer-events-none absolute inset-0 z-20 flex items-center justify-center"
      aria-hidden
      onAnimationEnd={onDone}
    >
      <div className="relative size-16 animate-[collection-milestone-pop_650ms_ease-out_forwards]">
        <span className="absolute inset-0 rounded-full bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_35%,transparent)] blur-sm" />
        <span className="absolute inset-2 flex items-center justify-center rounded-full bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_22%,var(--tgui--bg_color))] text-xs font-bold text-(--filmony-mint,#5eead4) tabular-nums shadow-sm">
          {threshold}%
        </span>
        {particles.map((p) => (
          <span
            key={p.id}
            className="absolute top-1/2 left-1/2 size-1.5 animate-[collection-milestone-particle_650ms_ease-out_forwards] rounded-full bg-(--filmony-mint,#5eead4) opacity-0"
            style={
              {
                '--burst-angle': `${p.angle}deg`,
                animationDelay: p.delay,
              } as CSSProperties
            }
          />
        ))}
      </div>
      <style>{`
        @keyframes collection-milestone-pop {
          0% { transform: scale(0.4); opacity: 0; }
          35% { transform: scale(1.08); opacity: 1; }
          100% { transform: scale(1); opacity: 0; }
        }
        @keyframes collection-milestone-particle {
          0% {
            opacity: 0;
            transform: translate(-50%, -50%) rotate(var(--burst-angle)) translateY(0);
          }
          25% { opacity: 1; }
          100% {
            opacity: 0;
            transform: translate(-50%, -50%) rotate(var(--burst-angle)) translateY(-2.75rem);
          }
        }
      `}</style>
    </div>
  )
}

export function CollectionRouteMap({ films, collectionSlug, progressPercent }: CollectionRouteMapProps) {
  const [burstThresholds, setBurstThresholds] = useState<MilestoneThreshold[]>([])

  const milestoneIndices = useMemo(() => {
    const map = new Map<number, MilestoneThreshold>()
    for (const threshold of MILESTONE_THRESHOLDS) {
      const idx = milestoneFilmIndex(films.length, threshold)
      if (idx != null) {
        map.set(idx, threshold)
      }
    }
    return map
  }, [films.length])

  useEffect(() => {
    if (progressPercent == null || !Number.isFinite(progressPercent)) {
      return
    }
    const pct = Math.min(100, Math.max(0, progressPercent))
    const unlocked: MilestoneThreshold[] = []
    for (const threshold of MILESTONE_THRESHOLDS) {
      if (pct < threshold) {
        continue
      }
      try {
        const key = milestoneStorageKey(collectionSlug, threshold)
        if (localStorage.getItem(key) === '1') {
          continue
        }
        localStorage.setItem(key, '1')
        unlocked.push(threshold)
      } catch {
        // ignore private mode / storage errors
      }
    }
    if (unlocked.length === 0) {
      return
    }
    queueMicrotask(() => {
      setBurstThresholds((prev) => {
        const next = [...prev]
        for (const t of unlocked) {
          if (!next.includes(t)) {
            next.push(t)
          }
        }
        return next
      })
    })
  }, [progressPercent, collectionSlug])

  const dismissBurst = (threshold: MilestoneThreshold) => {
    queueMicrotask(() => {
      setBurstThresholds((prev) => prev.filter((t) => t !== threshold))
    })
  }

  if (films.length === 0) {
    return null
  }

  return (
    <div className="relative px-2 py-4" role="list" aria-label="Маршрут коллекции">
      <div
        className="pointer-events-none absolute inset-y-6 left-1/2 w-px -translate-x-1/2 bg-[color-mix(in_srgb,var(--tgui--hint_color)_28%,transparent)]"
        aria-hidden
      />
      <ol className="relative m-0 flex list-none flex-col gap-8 p-0">
        {films.map((film, index) => {
          const watched = film.viewer_has_rated === true
          const poster = posterSrc(film.poster_url)
          const alignRight = index % 2 === 1
          const milestone = milestoneIndices.get(index)

          return (
            <li
              key={film.film_id}
              role="listitem"
              className={`relative flex w-full ${alignRight ? 'justify-end' : 'justify-start'}`}
            >
              {milestone != null ? (
                <div
                  className={`pointer-events-none absolute top-1/2 z-10 -translate-y-1/2 ${
                    alignRight ? 'right-[calc(50%+3.25rem)]' : 'left-[calc(50%+3.25rem)]'
                  }`}
                  aria-hidden
                >
                  <span className="flex size-7 items-center justify-center rounded-full border border-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_45%,transparent)] bg-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_12%,var(--tgui--bg_color))] text-[10px] font-semibold text-(--filmony-mint,#5eead4) tabular-nums">
                    {milestone}
                  </span>
                </div>
              ) : null}

              <Link
                to={`/films/${film.film_id}`}
                title={film.title}
                className={`group relative block w-18 shrink-0 no-underline outline-none focus-visible:ring-2 focus-visible:ring-(--tgui--link_color) ${
                  watched
                    ? 'rounded-lg opacity-100 ring-2 ring-(--filmony-mint,#5eead4) ring-offset-2 ring-offset-(--tgui--bg_color)'
                    : 'rounded-lg opacity-45 grayscale'
                }`}
              >
                <div className="group-active:scale-0.97 relative aspect-2/3 w-full overflow-hidden rounded-lg bg-(--tgui--secondary_bg_color) shadow-sm transition-transform">
                  {poster != null ? (
                    <img
                      src={poster}
                      alt=""
                      className="size-full object-cover"
                      loading="lazy"
                      decoding="async"
                    />
                  ) : (
                    <span className="flex size-full items-center justify-center px-1 text-center text-[10px] leading-tight text-(--tgui--hint_color)">
                      {film.title}
                    </span>
                  )}
                </div>
              </Link>
            </li>
          )
        })}
      </ol>

      {burstThresholds.map((threshold) => (
        <MilestoneBurstOverlay
          key={threshold}
          threshold={threshold}
          onDone={() => {
            dismissBurst(threshold)
          }}
        />
      ))}
    </div>
  )
}
