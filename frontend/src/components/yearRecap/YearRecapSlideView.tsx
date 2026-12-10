import { Link } from 'react-router'

import type { YearRecapFilmItem, YearRecapSlide } from '../../api/yearRecapTypes'

type YearRecapSlideViewProps = {
  slide: YearRecapSlide
  isLast: boolean
  reducedMotion: boolean
  readOnly: boolean
  onShare?: () => void
  onExit?: () => void
}

function filmHref(film: YearRecapFilmItem): string {
  if (film.film_id != null) return `/films/${film.film_id}`
  return `/cards/${film.card_id}`
}

function PosterStrip({ films }: { films: YearRecapFilmItem[] }) {
  if (films.length === 0) return null
  return (
    <div className="mt-6 grid grid-cols-5 gap-2">
      {films.slice(0, 5).map((film, index) => (
        <Link
          key={film.card_id}
          to={filmHref(film)}
          className="relative block overflow-hidden rounded-lg border no-underline"
          style={{ borderColor: 'color-mix(in srgb, var(--yr-accent) 45%, transparent)' }}
        >
          {film.poster_url != null ? (
            <img
              src={film.poster_url}
              alt=""
              className="aspect-[2/3] w-full object-cover"
              loading="lazy"
            />
          ) : (
            <div className="flex aspect-[2/3] w-full items-center justify-center bg-(--filmony-surface) text-[10px] text-(--filmony-muted)">
              ?
            </div>
          )}
          <span
            className="absolute left-1 top-1 rounded px-1 text-[10px] font-bold"
            style={{ backgroundColor: 'var(--yr-accent)', color: 'var(--filmony-ink)' }}
          >
            #{index + 1}
          </span>
        </Link>
      ))}
    </div>
  )
}

function MonthlyBars({ bars }: { bars: Array<{ month: number; count: number }> }) {
  const max = Math.max(...bars.map((bar) => bar.count), 1)
  return (
    <div className="mt-6 flex h-32 items-end gap-1.5">
      {bars.map((bar) => (
        <div key={bar.month} className="flex h-full flex-1 flex-col items-center justify-end gap-1">
          <div
            className="w-full rounded-t"
            style={{
              height: `${Math.max(3, (bar.count / max) * 100)}%`,
              backgroundColor:
                bar.count > 0
                  ? 'var(--yr-accent)'
                  : 'color-mix(in srgb, var(--yr-accent) 12%, transparent)',
            }}
          />
          <span className="text-[9px] text-(--filmony-muted)">{bar.month}</span>
        </div>
      ))}
    </div>
  )
}

function Donut({ items }: { items: Array<{ label: string; count: number }> }) {
  const total = items.reduce((acc, item) => acc + item.count, 0)
  if (total <= 0) return null
  const stops = items.map((item, index) => {
    const before = items.slice(0, index).reduce((acc, prev) => acc + prev.count, 0)
    const start = (before / total) * 100
    const end = ((before + item.count) / total) * 100
    const hue = `color-mix(in srgb, var(--yr-accent) ${Math.max(30, 100 - index * 12)}%, var(--yr-accent-secondary))`
    return `${hue} ${start}% ${end}%`
  })
  return (
    <div className="mt-6 flex items-center gap-4">
      <div
        className="relative size-28 shrink-0 rounded-full"
        style={{ background: `conic-gradient(${stops.join(', ')})` }}
      >
        <div className="absolute inset-3 flex items-center justify-center rounded-full bg-(--filmony-void)">
          <span className="text-lg font-bold tabular-nums">{total}</span>
        </div>
      </div>
      <ul className="min-w-0 flex-1 space-y-1 text-xs">
        {items.slice(0, 5).map((item) => (
          <li key={item.label} className="flex justify-between gap-2">
            <span className="truncate text-(--filmony-muted)">{item.label}</span>
            <span className="tabular-nums">{item.count}</span>
          </li>
        ))}
      </ul>
    </div>
  )
}

function SlideBody({ slide }: { slide: YearRecapSlide }) {
  const data = slide.data

  if (slide.kind === 'hero_number') {
    const bars = (data.monthly_bars as Array<{ month: number; count: number }> | undefined) ?? []
    return <MonthlyBars bars={bars} />
  }

  if (slide.kind === 'top_list') {
    const items = (data.items as YearRecapFilmItem[] | undefined) ?? []
    return <PosterStrip films={items} />
  }

  if (slide.kind === 'donut') {
    const genres = (data.genres as Array<{ label: string; count: number }> | undefined) ?? []
    return <Donut items={genres} />
  }

  if (slide.kind === 'timeline') {
    const oldest = data.oldest as YearRecapFilmItem | null | undefined
    const newest = data.newest as YearRecapFilmItem | null | undefined
    return (
      <div className="mt-6 flex items-center justify-between gap-3 text-xs">
        <div className="min-w-0">
          <p className="text-(--filmony-muted)">Самое старое</p>
          <p className="truncate font-medium">{oldest?.title ?? '—'}</p>
        </div>
        <span className="text-(--yr-accent)">→</span>
        <div className="min-w-0 text-right">
          <p className="text-(--filmony-muted)">Самое новое</p>
          <p className="truncate font-medium">{newest?.title ?? '—'}</p>
        </div>
      </div>
    )
  }

  if (slide.kind === 'firsts') {
    const first = data.first_card_ever as YearRecapFilmItem | null | undefined
    const firstTen = data.first_rating_10 as YearRecapFilmItem | null | undefined
    return (
      <div className="mt-6 space-y-2 text-xs">
        {first != null ? (
          <div className="flex items-center gap-3 rounded-xl border px-3 py-2" style={{ borderColor: 'color-mix(in srgb, var(--yr-accent) 30%, transparent)' }}>
            {first.poster_url != null ? (
              <img src={first.poster_url} alt="" className="h-14 w-10 rounded object-cover" />
            ) : null}
            <div className="min-w-0">
              <p className="text-(--filmony-muted)">Первая карточка</p>
              <p className="truncate font-medium">{first.title}</p>
            </div>
          </div>
        ) : null}
        {firstTen != null ? (
          <div className="flex items-center gap-3 rounded-xl border px-3 py-2" style={{ borderColor: 'color-mix(in srgb, var(--yr-accent) 30%, transparent)' }}>
            {firstTen.poster_url != null ? (
              <img src={firstTen.poster_url} alt="" className="h-14 w-10 rounded object-cover" />
            ) : null}
            <div className="min-w-0">
              <p className="text-(--filmony-muted)">Первая десятка</p>
              <p className="truncate font-medium">{firstTen.title}</p>
            </div>
          </div>
        ) : null}
        {data.first_country != null || data.first_director != null ? (
          <p className="text-(--filmony-muted)">
            {data.first_country != null ? `Первая страна — ${data.first_country as string}` : ''}
            {data.first_country != null && data.first_director != null ? ' · ' : ''}
            {data.first_director != null
              ? `Первый режиссёр — ${data.first_director as string}`
              : ''}
          </p>
        ) : null}
      </div>
    )
  }

  if (slide.kind === 'media_mix') {
    const games = Number(data.games ?? 0)
    const youtube = Number(data.youtube ?? 0)
    const manual = Number(data.manual ?? 0)
    return (
      <div className="mt-6 grid grid-cols-3 gap-2 text-center">
        {[
          ['Игры', games],
          ['Видео', youtube],
          ['Другое', manual],
        ].map(([label, value]) => (
          <div
            key={String(label)}
            className="rounded-xl border px-2 py-3"
            style={{ borderColor: 'color-mix(in srgb, var(--yr-accent) 30%, transparent)' }}
          >
            <p className="text-lg font-bold tabular-nums">{value}</p>
            <p className="text-[10px] text-(--filmony-muted)">{label}</p>
          </div>
        ))}
      </div>
    )
  }

  return null
}

export function YearRecapSlideView({
  slide,
  isLast,
  reducedMotion,
  readOnly,
  onShare,
  onExit,
}: YearRecapSlideViewProps) {
  const animation = reducedMotion ? '' : 'animate-[filmony-detail-fade-in_0.25s_ease-out_both]'
  const isArchetype = slide.kind === 'archetype'

  return (
    <div className={`flex flex-1 flex-col justify-end px-5 pb-2 pt-6 ${animation}`}>
      <div className="flex-1" />

      <p className="text-[11px] font-semibold uppercase tracking-[0.22em] text-(--filmony-muted)">
        {slide.eyebrow}
      </p>

      <p
        className={`mt-3 break-words font-black leading-[0.95] tabular-nums ${
          isArchetype ? 'text-4xl sm:text-5xl' : 'text-5xl sm:text-6xl'
        }`}
        style={{ color: 'var(--yr-accent)' }}
      >
        {slide.big_value}
      </p>

      <p className="mt-4 text-lg font-semibold leading-snug">{slide.headline}</p>
      <p className="mt-2 text-sm leading-relaxed text-(--filmony-muted)">{slide.twist}</p>

      <SlideBody slide={slide} />

      {isLast ? (
        <div className="mt-8 flex flex-col gap-2">
          {!readOnly && onShare != null ? (
            <button
              type="button"
              className="rounded-xl px-4 py-3 text-sm font-semibold"
              style={{ backgroundColor: 'var(--yr-accent)', color: 'var(--filmony-ink)' }}
              onClick={onShare}
            >
              Поделиться итогами
            </button>
          ) : null}
          <Link to="/cards/new" className="no-underline">
            <button
              type="button"
              className="w-full rounded-xl border px-4 py-3 text-sm font-semibold text-(--filmony-text)"
              style={{ borderColor: 'color-mix(in srgb, var(--yr-accent) 45%, transparent)' }}
            >
              Создать карточку
            </button>
          </Link>
          {onExit != null ? (
            <button
              type="button"
              className="rounded-xl px-4 py-2 text-sm text-(--filmony-muted)"
              onClick={onExit}
            >
              Закрыть
            </button>
          ) : null}
        </div>
      ) : null}
    </div>
  )
}
