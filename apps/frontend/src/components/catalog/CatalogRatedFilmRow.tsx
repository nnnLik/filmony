import { Avatar } from '@telegram-apps/telegram-ui'
import { useCallback, useMemo, useRef, useState, type CSSProperties } from 'react'

function catalogRowEnterStyle(index: number): CSSProperties {
  return { '--motion-enter-delay': `${Math.min(index, 7) * 40}ms` } as CSSProperties
}
import { Link } from 'react-router'

import type { CatalogFollowingRaterPreview } from '../../api/catalogApi'
import { formatRating } from '../feed/feedCardUtils'
import { OscarReleaseYearLabel } from '../films/OscarReleaseYearLabel'
import { FilmGenreChips } from '../films/FilmGenreChips'
import { formatRatingsCount } from '../../lib/formatRuPlural'
import { primaryFilmAwardBadge, releaseYearLabel } from '../../lib/filmAwardBadgeDisplay'
import type { FilmAwardBadge } from '../../api/profileTypes'
import { profileInitials } from '../../lib/profileDisplay'
import { userPhotoSrc } from '../../lib/userPhotoSrc'
import { useWatchlistQuickAdd } from '../../hooks/useWatchlistQuickAdd'
import { filmPaletteWash, readFilmPalette } from '../../lib/filmPalette'
import { PosterImage } from '../ui/PosterImage'
import { watchlistBindingFromFilmId } from '../../lib/watchlistBinding'

import { CatalogWatchlistQuickSheet } from './CatalogWatchlistQuickSheet'

const LONG_PRESS_MS = 500

export type CatalogRatedFilm = {
  film_id: number
  title: string
  year: number | null
  poster_url: string | null
  palette_dominant?: string | null
  palette_accent?: string | null
  palette_muted?: string | null
  genres: string[]
  community_avg_rating: number | null
  ratings_count: number
  award_badges?: FilmAwardBadge[]
  following_raters_preview?: CatalogFollowingRaterPreview[]
}

type CatalogRatedFilmRowProps = {
  film: CatalogRatedFilm
  enableWatchlistLongPress?: boolean
  motionEnterIndex?: number
}

function FollowingRatersAvatars({ items }: { items: CatalogFollowingRaterPreview[] }) {
  const preview = items.slice(0, 3)
  if (preview.length === 0) {
    return null
  }
  return (
    <ul className="mt-1.5 flex list-none items-center -space-x-2 p-0" aria-label="Друзья оценили">
      {preview.map((rater) => (
        <li key={rater.user_id} className="ring-2 ring-(--tgui--bg_color)">
          <Avatar
            size={22}
            src={userPhotoSrc(rater.photo_url)}
            acronym={profileInitials({ username: null, first_name: null, display_name: null })}
          />
        </li>
      ))}
    </ul>
  )
}

export function CatalogRatedFilmRow({
  film,
  enableWatchlistLongPress = false,
  motionEnterIndex,
}: CatalogRatedFilmRowProps) {
  const oscarBadge = primaryFilmAwardBadge(film.award_badges)
  const quickAdd = useWatchlistQuickAdd()
  const [sheetOpen, setSheetOpen] = useState(false)
  const [sheetErr, setSheetErr] = useState<string | null>(null)
  const pressTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const longPressFired = useRef(false)

  const clearPressTimer = useCallback(() => {
    if (pressTimer.current != null) {
      clearTimeout(pressTimer.current)
      pressTimer.current = null
    }
  }, [])

  const onPointerDown = useCallback(() => {
    if (!enableWatchlistLongPress) return
    longPressFired.current = false
    clearPressTimer()
    pressTimer.current = setTimeout(() => {
      longPressFired.current = true
      setSheetOpen(true)
      setSheetErr(null)
    }, LONG_PRESS_MS)
  }, [clearPressTimer, enableWatchlistLongPress])

  const onPointerUp = useCallback(() => {
    clearPressTimer()
  }, [clearPressTimer])

  const onConfirmWatchlist = useCallback(async () => {
    setSheetErr(null)
    const result = await quickAdd.add(await watchlistBindingFromFilmId(film.film_id))
    if (!result.ok) {
      setSheetErr(result.error)
      return
    }
    setSheetOpen(false)
  }, [film.film_id, quickAdd])

  const filmPalette = useMemo(
    () =>
      readFilmPalette({
        palette_dominant: film.palette_dominant,
        palette_accent: film.palette_accent,
        palette_muted: film.palette_muted,
      }),
    [film.palette_accent, film.palette_dominant, film.palette_muted],
  )
  const paletteOverlayStyle = useMemo((): CSSProperties | undefined => {
    if (filmPalette == null) {
      return undefined
    }
    return { background: filmPaletteWash(filmPalette) }
  }, [filmPalette])
  const posterPalette = useMemo(
    () =>
      filmPalette != null
        ? { dominant: filmPalette.dominant, muted: filmPalette.muted, primary: filmPalette.dominant }
        : null,
    [filmPalette],
  )

  const motionEnter =
    motionEnterIndex != null
      ? {
          className: 'motion-enter',
          style: catalogRowEnterStyle(motionEnterIndex),
        }
      : { className: undefined, style: undefined }

  return (
    <li className={motionEnter.className} style={motionEnter.style}>
      <Link
        to={`/films/${film.film_id}`}
        className="relative flex overflow-hidden p-3 no-underline transition-[background-color] outline-none focus-visible:ring-2 focus-visible:ring-(--tgui--link_color) focus-visible:ring-inset active:bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_88%,transparent)]"
        onClick={(e) => {
          if (longPressFired.current) {
            e.preventDefault()
            longPressFired.current = false
          }
        }}
        onPointerDown={onPointerDown}
        onPointerUp={onPointerUp}
        onPointerLeave={onPointerUp}
        onPointerCancel={onPointerUp}
      >
        {film.poster_url ? (
          <PosterImage
            src={film.poster_url}
            alt=""
            palette={posterPalette}
            aspect="auto"
            className="pointer-events-none absolute inset-0 size-full scale-110 opacity-40 blur-2xl"
          />
        ) : null}
        {paletteOverlayStyle != null ? (
          <div
            className="pointer-events-none absolute inset-0"
            style={paletteOverlayStyle}
            aria-hidden
          />
        ) : null}
        <div className="relative z-10 flex min-w-0 flex-1 gap-3">
          <div className="h-18 w-12 shrink-0 overflow-hidden rounded-lg bg-(--tgui--secondary_bg_color)">
            {film.poster_url ? (
              <PosterImage src={film.poster_url} alt="" palette={posterPalette} className="size-full h-full" />
            ) : null}
          </div>
          <div className="min-w-0 flex-1">
            <p className="line-clamp-2 text-sm font-medium text-(--tgui--text_color)">{film.title}</p>
            <div className="mt-0.5 flex flex-wrap items-center gap-1.5">
              <OscarReleaseYearLabel
                label={releaseYearLabel(film.year)}
                badge={oscarBadge}
                releaseYear={film.year}
                variant="compact"
              />
            </div>
            <FilmGenreChips genres={film.genres} maxVisible={2} className="mt-1.5" />
            <p className="mt-1 text-xs text-(--tgui--hint_color) tabular-nums">
              {film.community_avg_rating != null ? (
                <>
                  <span className="font-semibold text-(--tgui--text_color)">
                    {formatRating(film.community_avg_rating)}
                  </span>
                  {' · '}
                </>
              ) : null}
              {formatRatingsCount(film.ratings_count)}
            </p>
            <FollowingRatersAvatars items={film.following_raters_preview ?? []} />
          </div>
        </div>
      </Link>
      {sheetOpen ? (
        <>
          <CatalogWatchlistQuickSheet
            title={film.title}
            busy={quickAdd.busy}
            onClose={() => setSheetOpen(false)}
            onConfirm={() => void onConfirmWatchlist()}
          />
          {sheetErr != null ? (
            <p className="px-3 text-xs text-(--tgui--destructive_text_color)">{sheetErr}</p>
          ) : null}
        </>
      ) : null}
    </li>
  )
}
