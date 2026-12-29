import type { ReactNode } from 'react'
import { Link } from 'react-router'

import type { MonthlyRecap, MonthlyRecapTopFilm } from '../../api/profileTypes'
import {
  buildMonthCalendarGrid,
  filmsWord,
  formatSignedDelta,
  monthlyRecapMonthLabel,
  type MonthlyRecapSlide,
  mosaicPosterUrls,
  tastePosterFan,
  topDecadeLabel,
  topFilmsForFinale,
} from '../../lib/monthlyRecapSlides'

type MonthlyRecapSlideViewProps = {
  slide: MonthlyRecapSlide
  recap: MonthlyRecap
  reducedMotion: boolean
  shareUserId: string | null
  onShare: () => void
  onCopyLink: () => void
  shareBusy: boolean
}

function SlideShell({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
      <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-4 px-4 py-2">{children}</div>
    </div>
  )
}

function PosterTile({ url, className }: { url: string | null; className?: string }) {
  if (url != null && url !== '') {
    return <img src={url} alt="" className={className} />
  }
  return (
    <div
      className={`flex items-center justify-center bg-(--filmony-surface)/60 text-(--filmony-muted) ${className ?? ''}`}
    >
      ?
    </div>
  )
}

function GenreShareRing({
  genreCount,
  totalRated,
}: {
  genreCount: number
  totalRated: number
}) {
  const share = totalRated > 0 ? genreCount / totalRated : 0
  const pct = Math.round(share * 100)
  const ringStyle = {
    background: `conic-gradient(var(--mr-accent) ${pct * 3.6}deg, color-mix(in srgb, var(--mr-accent) 12%, transparent) 0)`,
  }
  return (
    <div className="flex items-center gap-4 px-4">
      <div
        className="relative flex size-32 items-center justify-center rounded-full p-1 sm:size-36"
        style={ringStyle}
      >
        <div className="flex size-full items-center justify-center rounded-full bg-(--filmony-void)">
          <span
            className="yr-display text-2xl leading-none font-black tracking-tight tabular-nums sm:text-3xl"
            style={{ color: 'var(--mr-accent)' }}
          >
            {pct}%
          </span>
        </div>
      </div>
      <p className="text-lg font-semibold text-(--filmony-text) tabular-nums">
        {genreCount} из {totalRated}
      </p>
    </div>
  )
}

function MonthCalendar({ recap }: { recap: MonthlyRecap }) {
  const cells = buildMonthCalendarGrid(recap.year, recap.month, recap)
  const maxCount = Math.max(1, ...cells.map((c) => c.count))

  return (
    <div className="grid w-full max-w-xs grid-cols-7 gap-1">
      {['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'].map((label) => (
        <span key={label} className="text-center text-[9px] text-(--filmony-muted)">
          {label}
        </span>
      ))}
      {cells.map((cell, index) => {
        if (cell.day == null) {
          return <span key={`empty-${index}`} className="aspect-square" />
        }
        const intensity = cell.count > 0 ? 0.25 + (cell.count / maxCount) * 0.75 : 0.08
        return (
          <div
            key={cell.date ?? index}
            className="relative flex aspect-square items-center justify-center rounded-md text-[10px] font-semibold tabular-nums"
            style={{
              backgroundColor: `color-mix(in srgb, var(--mr-accent) ${Math.round(intensity * 100)}%, transparent)`,
              color: cell.count > 0 ? 'var(--filmony-text)' : 'var(--filmony-muted)',
              ...(cell.isPeak ? { boxShadow: '0 0 0 2px var(--mr-accent)' } : {}),
            }}
          >
            {cell.day}
          </div>
        )
      })}
    </div>
  )
}

function PosterMosaic({ urls, reducedMotion }: { urls: (string | null)[]; reducedMotion: boolean }) {
  if (urls.length === 0) return null
  const rise = reducedMotion ? '' : 'mr-tile-rise'
  return (
    <div className="grid w-full max-w-xs grid-cols-3 gap-1.5">
      {urls.map((url, index) => (
        <PosterTile
          key={`${url ?? 'x'}-${index}`}
          url={url}
          className={`aspect-2/3 w-full rounded-lg object-cover ${rise}`}
        />
      ))}
    </div>
  )
}

function PosterFan({ urls, reducedMotion }: { urls: string[]; reducedMotion: boolean }) {
  if (urls.length === 0) return null
  const rotations = [-14, -6, 0, 6, 12]
  const rise = reducedMotion ? '' : 'mr-tile-rise'
  return (
    <div className="relative flex h-40 w-full max-w-xs items-center justify-center">
      {urls.map((url, index) => {
        const offset = (index - (urls.length - 1) / 2) * 36
        return (
          <img
            key={url}
            src={url}
            alt=""
            className={`absolute aspect-2/3 w-20 rounded-lg object-cover shadow-lg ${rise}`}
            style={{
              transform: `translateX(${offset}px) rotate(${rotations[index % rotations.length]}deg)`,
              zIndex: index,
            }}
          />
        )
      })}
    </div>
  )
}

function TopFilmRow({
  film,
  rank,
  layout,
  reducedMotion,
}: {
  film: MonthlyRecapTopFilm
  rank: number
  layout: 'hero' | 'row'
  reducedMotion: boolean
}) {
  const to = film.film_id != null ? `/films/${film.film_id}` : `/cards/${film.card_id}`
  const rise = reducedMotion ? '' : 'mr-tile-rise'
  if (layout === 'hero') {
    return (
      <Link
        to={to}
        className="flex w-full flex-col items-center gap-1 no-underline"
        onClick={(e) => e.stopPropagation()}
      >
        <span className="text-xs font-bold text-(--mr-accent)">#{rank}</span>
        <PosterTile
          url={film.poster_url}
          className={`aspect-2/3 w-40 rounded-xl object-cover ${rise}`}
        />
        <span className="max-w-full truncate text-center text-sm text-(--filmony-text)">{film.title}</span>
        <span className="text-base font-semibold text-(--mr-accent) tabular-nums">{film.rating.toFixed(1)}</span>
      </Link>
    )
  }
  return (
    <Link
      to={to}
      className="flex w-full max-w-xs items-center gap-3 rounded-xl border border-(--filmony-surface)/80 bg-(--filmony-surface)/30 p-2 no-underline"
      onClick={(e) => e.stopPropagation()}
    >
      <span className="w-6 shrink-0 text-xs font-bold text-(--mr-accent) tabular-nums">#{rank}</span>
      <PosterTile url={film.poster_url} className={`aspect-2/3 w-14 shrink-0 rounded-lg object-cover ${rise}`} />
      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="truncate text-sm font-medium text-(--filmony-text)">{film.title}</span>
        <span className="text-base font-semibold text-(--mr-accent) tabular-nums">{film.rating.toFixed(1)}</span>
      </div>
    </Link>
  )
}

function PersonBlock({
  label,
  name,
  count,
  href,
}: {
  label: string
  name: string | null
  count: number
  href: string | null
}) {
  if (name == null || count <= 0) return null
  const body = (
    <>
      <p className="text-[11px] text-(--filmony-muted)">{label}</p>
      <p className="text-lg font-semibold text-(--filmony-text)">{name}</p>
      <p className="text-sm text-(--filmony-muted)">
        {count} {filmsWord(count)}
      </p>
    </>
  )
  const className =
    'w-full max-w-xs rounded-2xl border border-(--filmony-surface) bg-(--filmony-surface)/40 p-4'
  if (href != null) {
    return (
      <Link to={href} className={`${className} block no-underline`} onClick={(e) => e.stopPropagation()}>
        {body}
      </Link>
    )
  }
  return <div className={className}>{body}</div>
}

export function MonthlyRecapSlideView({
  slide,
  recap,
  reducedMotion,
  shareUserId,
  onShare,
  onCopyLink,
  shareBusy,
}: MonthlyRecapSlideViewProps) {
  const kind = slide.kind

  if (kind === 'cover') {
    const posters = mosaicPosterUrls(recap)
    return (
      <SlideShell>
        <p
          className="yr-display text-center text-5xl leading-none font-black tracking-tight"
          style={{ color: 'var(--mr-accent)' }}
        >
          {recap.month_label ?? monthlyRecapMonthLabel(recap.month)}
        </p>
        <p className="text-center text-2xl font-semibold text-(--filmony-muted) tabular-nums">{recap.year}</p>
        <p className="text-center text-sm text-(--filmony-muted)">
          {recap.total_rated} {filmsWord(recap.total_rated)}
        </p>
        <PosterMosaic urls={posters} reducedMotion={reducedMotion} />
      </SlideShell>
    )
  }

  if (kind === 'volume') {
    return (
      <SlideShell>
        <p className="text-center text-[11px] tracking-[0.18em] text-(--filmony-muted) uppercase">Объём</p>
        <p
          className="yr-display text-center text-6xl leading-none font-black tabular-nums"
          style={{ color: 'var(--mr-accent)' }}
        >
          {recap.total_rated}
        </p>
        <p className="text-center text-sm text-(--filmony-muted)">
          Средняя {recap.average_rating.toFixed(1)}
          {recap.vs_previous_total_rated != null ? (
            <span className="ml-2 text-(--filmony-text)">
              {formatSignedDelta(recap.vs_previous_total_rated)} к прошлому месяцу
            </span>
          ) : null}
        </p>
        <MonthCalendar recap={recap} />
      </SlideShell>
    )
  }

  if (kind === 'top') {
    const [first, second, third] = recap.top_films
    return (
      <SlideShell>
        <p className="text-center text-[11px] tracking-[0.18em] text-(--filmony-muted) uppercase">Топ месяца</p>
        <div className="flex w-full max-w-xs flex-col items-center gap-3">
          {first != null ? <TopFilmRow film={first} rank={1} layout="hero" reducedMotion={reducedMotion} /> : null}
          {second != null ? <TopFilmRow film={second} rank={2} layout="row" reducedMotion={reducedMotion} /> : null}
          {third != null ? <TopFilmRow film={third} rank={3} layout="row" reducedMotion={reducedMotion} /> : null}
        </div>
      </SlideShell>
    )
  }

  if (kind === 'taste') {
    const fan = tastePosterFan(recap)
    const decade = topDecadeLabel(recap)
    const country = recap.top_country ?? null
    const metaLine = [country, decade].filter(Boolean).join(' · ')
    return (
      <SlideShell>
        <p className="text-center text-[11px] tracking-[0.18em] text-(--filmony-muted) uppercase">Вкус</p>
        {recap.genre_of_month != null ? (
          <p
            className="yr-display max-w-xs text-center text-3xl leading-tight font-black"
            style={{ color: 'var(--mr-accent)' }}
          >
            {recap.genre_of_month}
          </p>
        ) : null}
        <PosterFan urls={fan} reducedMotion={reducedMotion} />
        {recap.genre_of_month_count != null && recap.genre_of_month_count > 0 && recap.total_rated > 0 ? (
          <GenreShareRing genreCount={recap.genre_of_month_count} totalRated={recap.total_rated} />
        ) : null}
        {metaLine !== '' ? <p className="text-center text-sm text-(--filmony-muted)">{metaLine}</p> : null}
      </SlideShell>
    )
  }

  if (kind === 'people') {
    return (
      <SlideShell>
        <p className="text-center text-[11px] tracking-[0.18em] text-(--filmony-muted) uppercase">Люди</p>
        <PersonBlock
          label="Режиссёр"
          name={recap.top_director_name ?? null}
          count={recap.top_director_count ?? 0}
          href={
            recap.top_director_kinopoisk_id != null
              ? `/directors/${recap.top_director_kinopoisk_id}`
              : null
          }
        />
        <PersonBlock
          label="Актёр"
          name={recap.top_actor_name ?? null}
          count={recap.top_actor_count ?? 0}
          href={recap.top_actor_kinopoisk_id != null ? `/actors/${recap.top_actor_kinopoisk_id}` : null}
        />
      </SlideShell>
    )
  }

  const finaleFilms = topFilmsForFinale(recap)
  return (
    <SlideShell>
      <div className="flex w-full max-w-sm items-end justify-center gap-2 px-2">
        {finaleFilms.map((film) => (
          <PosterTile
            key={film.card_id}
            url={film.poster_url}
            className="aspect-2/3 w-[28%] max-w-28 rounded-xl object-cover shadow-[0_8px_24px_rgba(0,0,0,0.45)]"
          />
        ))}
      </div>
      <p
        className="yr-display text-center text-4xl font-black tabular-nums"
        style={{ color: 'var(--mr-accent)' }}
      >
        {recap.total_rated} {filmsWord(recap.total_rated)}
      </p>
      <p className="text-center text-lg text-(--filmony-muted)">средняя {recap.average_rating.toFixed(1)}</p>
      <div className="mt-2 flex flex-col items-center gap-3">
        <button
          type="button"
          disabled={shareBusy || shareUserId == null}
          className="rounded-full border-2 px-6 py-2.5 text-sm font-semibold disabled:opacity-40"
          style={{ borderColor: 'var(--mr-accent)', color: 'var(--mr-accent)' }}
          onClick={(e) => {
            e.stopPropagation()
            onShare()
          }}
        >
          Поделиться
        </button>
        {shareUserId != null ? (
          <button
            type="button"
            className="text-sm text-(--filmony-muted) underline-offset-2 hover:underline"
            onClick={(e) => {
              e.stopPropagation()
              onCopyLink()
            }}
          >
            Скопировать ссылку
          </button>
        ) : null}
      </div>
    </SlideShell>
  )
}
