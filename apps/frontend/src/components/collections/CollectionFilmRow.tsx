import { CircleCheck } from 'lucide-react'
import { Link } from 'react-router'

import type { CollectionFilmItem } from '../../api/collectionsTypes'
import { formatRatingsCount } from '../../lib/formatRuPlural'
import { primaryFilmAwardBadge, releaseYearLabel } from '../../lib/filmAwardBadgeDisplay'
import { resolveApiMediaUrl } from '../../lib/resolveApiMediaUrl'
import { formatRating } from '../feed/feedCardUtils'
import { OscarReleaseYearLabel } from '../films/OscarReleaseYearLabel'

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

function CollectionFilmRatings({ film }: { film: CollectionFilmItem }) {
  const rated = film.viewer_has_rated === true
  const viewerRating = film.viewer_rating
  const communityAvg = film.community_avg_rating
  const ratingsCount = film.ratings_count ?? 0
  const hasCommunity = communityAvg != null && ratingsCount > 0

  if (rated && viewerRating != null) {
    return (
      <p className="mt-1 text-xs tabular-nums text-(--tgui--hint_color)">
        <span className="text-(--tgui--text_color)">Твоя: {formatRating(viewerRating)}</span>
        {ratingsCount > 0 && communityAvg != null ? (
          <>
            {' · '}
            <span>
              Filmony: {formatRating(communityAvg)} ({formatRatingsCount(ratingsCount)})
            </span>
          </>
        ) : null}
      </p>
    )
  }

  if (hasCommunity) {
    return (
      <p className="mt-1 text-xs tabular-nums text-(--tgui--hint_color)">
        Filmony: {formatRating(communityAvg)} ({formatRatingsCount(ratingsCount)})
      </p>
    )
  }

  return (
    <p className="mt-1 text-xs text-(--tgui--hint_color)">Пока нет оценок в Filmony</p>
  )
}

type CollectionFilmRowProps = {
  film: CollectionFilmItem
  collectionSlug: string
}

export function CollectionFilmRow({ film, collectionSlug }: CollectionFilmRowProps) {
  const returnTo = `/collections/${collectionSlug}`
  const filmHref = `/films/${film.film_id}?returnTo=${encodeURIComponent(returnTo)}`
  const hasRatedState = film.viewer_has_rated != null
  const rated = film.viewer_has_rated === true
  const poster = posterSrc(film.poster_url)
  const oscarBadge = primaryFilmAwardBadge(film.award_badges)

  return (
    <li>
      <Link
        to={filmHref}
        className={`flex gap-3 px-3 py-3 no-underline outline-none transition-[background-color,opacity] active:bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_88%,transparent)] focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-(--tgui--link_color) ${
          hasRatedState && !rated ? 'opacity-60' : ''
        }`}
      >
        <div className="relative h-[4.5rem] w-12 shrink-0 overflow-hidden rounded-lg bg-(--tgui--secondary_bg_color)">
          {poster != null ? (
            <img
              src={poster}
              alt=""
              className="h-full w-full object-cover"
              loading="lazy"
              decoding="async"
            />
          ) : null}
          {hasRatedState && rated ? (
            <span className="absolute top-1 right-1 flex size-4 items-center justify-center rounded-full bg-[color-mix(in_srgb,var(--tgui--bg_color)_88%,transparent)]">
              <CircleCheck className="block size-4 text-emerald-500" strokeWidth={2.25} aria-hidden />
            </span>
          ) : null}
        </div>
        <div className="min-w-0 flex-1">
          <p className="line-clamp-2 text-sm font-medium text-(--tgui--text_color)">{film.title}</p>
          <div className="mt-0.5">
            <OscarReleaseYearLabel
              label={releaseYearLabel(film.year)}
              badge={oscarBadge}
              releaseYear={film.year}
              variant="compact"
            />
          </div>
          <CollectionFilmRatings film={film} />
        </div>
      </Link>
    </li>
  )
}
