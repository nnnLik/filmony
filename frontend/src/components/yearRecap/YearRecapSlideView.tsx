import { Link } from 'react-router'

import type {
  YearRecapFilmItem,
  YearRecapPayload,
  YearRecapSlide,
} from '../../api/yearRecapTypes'

type YearRecapSlideViewProps = {
  slide: YearRecapSlide
  payload: YearRecapPayload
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
    <div className="mt-6 flex h-24 items-end gap-1">
      {bars.map((bar) => (
        <div key={bar.month} className="flex flex-1 flex-col items-center gap-1">
          <div
            className="w-full rounded-t"
            style={{
              height: `${Math.max(4, (bar.count / max) * 100)}%`,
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

function Donut({
  items,
}: {
  items: Array<{ label: string; count: number }>
}) {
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
  payload,
  isLast,
  reducedMotion,
  readOnly,
  onShare,
  onExit,
}: YearRecapSlideViewProps) {
  const animation = reducedMotion ? '' : 'animate-[filmony-detail-fade-in_0.25s_ease-out_both]'

  return (
    <div className={`flex flex-1 flex-col justify-center px-5 py-6 ${animation}`}>
      <p className="text-[11px] font-semibold uppercase tracking-[0.18em] text-(--filmony-muted)">
        {slide.eyebrow}
      </p>

      <p
        className="mt-3 break-words text-5xl font-black leading-none tabular-nums sm:text-6xl"
        style={{ color: 'var(--yr-accent)' }}
      >
        {slide.big_value}
      </p>

      <p className="mt-4 text-lg font-semibold leading-snug">{slide.headline}</p>
      <p className="mt-2 text-sm leading-relaxed text-(--filmony-muted)">{slide.twist}</p>

      <SlideBody slide={slide} />

      {slide.kind === 'archetype' ? (
        <div className="mt-6 rounded-2xl border px-4 py-3" style={{ borderColor: 'var(--yr-accent)' }}>
          <p className="text-xs text-(--filmony-muted)">Твой архетип</p>
          <p className="mt-1 text-xl font-bold" style={{ color: 'var(--yr-accent)' }}>
            {payload.archetype.title}
          </p>
        </div>
      ) : null}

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
