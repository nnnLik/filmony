import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router'

import type { CollectionFilmItem } from '../../api/collectionsTypes'
import { getNewlyCrossedMilestones } from '../../lib/collectionMilestones'
import { resolveApiMediaUrl } from '../../lib/resolveApiMediaUrl'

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

type CollectionWallProps = {
  films: CollectionFilmItem[]
  progressPercent?: number | null
}

export function CollectionWall({ films, progressPercent }: CollectionWallProps) {
  const prevRatedRef = useRef<Map<number, boolean | null>>(new Map())
  const [developingIds, setDevelopingIds] = useState<Set<number>>(() => new Set())
  const crossedMilestonesRef = useRef<Set<number>>(new Set())
  const prevPercentRef = useRef<number | null>(null)
  const [milestoneBanner, setMilestoneBanner] = useState<number | null>(null)
  const [wallFlash, setWallFlash] = useState(false)

  useEffect(() => {
    const newlyDeveloping = new Set<number>()
    for (const film of films) {
      const prev = prevRatedRef.current.get(film.film_id)
      const rated = film.viewer_has_rated === true
      if (prev !== true && rated) {
        newlyDeveloping.add(film.film_id)
      }
      prevRatedRef.current.set(film.film_id, film.viewer_has_rated)
    }
    if (newlyDeveloping.size > 0) {
      queueMicrotask(() => {
        setDevelopingIds((prev) => {
          const next = new Set(prev)
          for (const id of newlyDeveloping) {
            next.add(id)
          }
          return next
        })
      })
    }
  }, [films])

  useEffect(() => {
    if (progressPercent == null || !Number.isFinite(progressPercent)) {
      return
    }
    if (prevPercentRef.current === null) {
      prevPercentRef.current = progressPercent
      return
    }
    const prev = prevPercentRef.current
    const crossed = getNewlyCrossedMilestones(prev, progressPercent, crossedMilestonesRef.current)
    prevPercentRef.current = progressPercent
    if (crossed.length === 0) {
      return
    }
    const latest = crossed[crossed.length - 1]
    queueMicrotask(() => {
      setMilestoneBanner(latest)
      setWallFlash(true)
    })
    const bannerTimer = window.setTimeout(() => {
      setMilestoneBanner(null)
    }, 3000)
    const flashTimer = window.setTimeout(() => {
      setWallFlash(false)
    }, 3000)
    return () => {
      window.clearTimeout(bannerTimer)
      window.clearTimeout(flashTimer)
    }
  }, [progressPercent])

  const clearDeveloping = (filmId: number) => {
    setDevelopingIds((prev) => {
      if (!prev.has(filmId)) return prev
      const next = new Set(prev)
      next.delete(filmId)
      return next
    })
  }

  if (films.length === 0) {
    return null
  }

  return (
    <div className="relative space-y-3">
      {milestoneBanner != null ? (
        <div
          className="rounded-xl border border-[color-mix(in_srgb,var(--filmony-mint)_35%,transparent)] bg-[color-mix(in_srgb,var(--filmony-mint)_12%,var(--tgui--secondary_bg_color))] px-4 py-2.5 text-center text-sm font-semibold text-(--filmony-mint)"
          role="status"
        >
          Плёнка проявлена на {milestoneBanner}%
        </div>
      ) : null}

      <div
        className={`rounded-2xl p-2 ${wallFlash ? 'collection-wall--milestone-flash' : ''}`}
        role="list"
        aria-label="Проявочная коллекции"
      >
        <div className="mx-auto grid w-full max-w-95 grid-cols-3 gap-2 min-[400px]:max-w-none min-[400px]:grid-cols-4">
          {films.map((film) => {
            const watched = film.viewer_has_rated === true
            const poster = posterSrc(film.poster_url)
            const developing = developingIds.has(film.film_id)

            return (
              <Link
                key={film.film_id}
                to={`/films/${film.film_id}`}
                title={film.title}
                role="listitem"
                className={`group block no-underline outline-none focus-visible:ring-2 focus-visible:ring-(--tgui--link_color) ${
                  watched
                    ? 'rounded-lg shadow-[0_0_0_2px_var(--filmony-mint),0_8px_20px_-8px_color-mix(in_srgb,var(--filmony-mint)_45%,transparent)]'
                    : 'rounded-lg'
                }`}
              >
                <div
                  className={`relative aspect-2/3 w-full overflow-hidden rounded-lg bg-(--tgui--secondary_bg_color) [content-visibility:auto] ${
                    developing ? 'collection-tile--developing' : watched ? '' : 'brightness-[0.55] grayscale'
                  }`}
                  onAnimationEnd={() => {
                    if (developing) clearDeveloping(film.film_id)
                  }}
                >
                  {poster != null ? (
                    <img
                      src={poster}
                      alt=""
                      className="group-active:scale-0.97 size-full object-cover transition-transform"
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
            )
          })}
        </div>
      </div>
    </div>
  )
}
