import type { ReactNode } from 'react'
import { Link } from 'react-router'

import type {
  YearRecapDistributionItem,
  YearRecapFilmItem,
  YearRecapPersonItem,
  YearRecapSlide,
} from '../../api/yearRecapTypes'
import { yearRecapMonthShort } from '../../lib/yearRecapMonthLabels'

type YearRecapSlideViewProps = {
  slide: YearRecapSlide
  isLast: boolean
  reducedMotion: boolean
  readOnly: boolean
  onShare?: () => void
  onExit?: () => void
  /** Fires once when a chart or collage finishes its entrance. */
  onChartReveal?: () => void
}

function filmHref(film: YearRecapFilmItem): string {
  if (film.film_id != null) return `/films/${film.film_id}`
  return `/cards/${film.card_id}`
}

function stringPosterUrls(data: Record<string, unknown>, key: string): string[] {
  const raw = data[key]
  if (!Array.isArray(raw)) return []
  return raw.filter((item): item is string => typeof item === 'string' && item.length > 0)
}

function filmsFromData(data: Record<string, unknown>, key: string): YearRecapFilmItem[] {
  const raw = data[key]
  if (!Array.isArray(raw)) return []
  return raw as YearRecapFilmItem[]
}

function peopleFromData(data: Record<string, unknown>, key: string): YearRecapPersonItem[] {
  const raw = data[key]
  if (!Array.isArray(raw)) return []
  return raw as YearRecapPersonItem[]
}

function posterTile(
  url: string | null | undefined,
  className: string,
  rank?: number,
): ReactNode {
  return (
    <div
      className={`relative overflow-hidden border ${className}`}
      style={{ borderColor: 'color-mix(in srgb, var(--yr-accent) 40%, transparent)' }}
    >
      {url != null ? (
        <img src={url} alt="" className="size-full object-cover" loading="lazy" />
      ) : (
        <div className="flex size-full items-center justify-center bg-(--filmony-surface) text-xs text-(--filmony-muted)">
          ?
        </div>
      )}
      {rank != null ? (
        <span
          className="absolute left-1.5 top-1.5 rounded px-1.5 py-0.5 text-[10px] font-bold"
          style={{ backgroundColor: 'var(--yr-accent)', color: 'var(--filmony-ink)' }}
        >
          #{rank}
        </span>
      ) : null}
    </div>
  )
}

function MonthlyBars({
  bars,
  peakMonth,
  reducedMotion,
  onReveal,
}: {
  bars: Array<{ month: number; count: number }>
  peakMonth: number | null | undefined
  reducedMotion: boolean
  onReveal?: () => void
}) {
  const max = Math.max(...bars.map((bar) => bar.count), 1)
  const sorted = [...bars].sort((a, b) => a.month - b.month)
  return (
    <div className="flex h-full min-h-52 w-full max-h-56 items-end gap-1 px-1">
      {sorted.map((bar, index) => {
        const heightPct = Math.max(6, (bar.count / max) * 100)
        const isPeak = peakMonth != null && bar.month === peakMonth && bar.count > 0
        return (
          <div
            key={bar.month}
            className="flex h-full min-w-0 flex-1 flex-col items-center justify-end gap-1.5"
          >
            {isPeak && bar.count > 0 ? (
              <span
                className="text-[8px] font-bold uppercase tracking-wide"
                style={{ color: 'var(--yr-accent)' }}
              >
                пик
              </span>
            ) : (
              <span className="h-3" aria-hidden />
            )}
            <div className="flex w-full flex-1 flex-col justify-end">
              <div
                className={`w-full rounded-t-md ${reducedMotion ? '' : 'yr-bar-grow'}`}
                style={{
                  height: `${heightPct}%`,
                  animationDelay: reducedMotion ? undefined : `${index * 55}ms`,
                  backgroundColor:
                    bar.count > 0
                      ? isPeak
                        ? 'var(--yr-accent)'
                        : 'color-mix(in srgb, var(--yr-accent) 72%, transparent)'
                      : 'color-mix(in srgb, var(--yr-accent) 14%, transparent)',
                  boxShadow: isPeak
                    ? '0 0 18px color-mix(in srgb, var(--yr-accent) 45%, transparent)'
                    : undefined,
                }}
                onAnimationEnd={index === sorted.length - 1 ? onReveal : undefined}
              />
            </div>
            <span
              className={`text-[8px] leading-none ${isPeak ? 'font-bold text-(--filmony-text)' : 'text-(--filmony-muted)'}`}
            >
              {yearRecapMonthShort(bar.month)}
            </span>
          </div>
        )
      })}
    </div>
  )
}

function DonutVisual({
  items,
  reducedMotion,
  onReveal,
}: {
  items: YearRecapDistributionItem[]
  reducedMotion: boolean
  onReveal?: () => void
}) {
  const total = items.reduce((acc, item) => acc + item.count, 0)
  if (total <= 0) return null

  const stops = items.map((item, index) => {
    const before = items.slice(0, index).reduce((acc, prev) => acc + prev.count, 0)
    const start = (before / total) * 100
    const end = ((before + item.count) / total) * 100
    const mix = Math.max(28, 100 - index * 14)
    return `color-mix(in srgb, var(--yr-accent) ${mix}%, var(--yr-accent-secondary)) ${start}% ${end}%`
  })

  return (
    <div
      className={`relative size-32 shrink-0 rounded-full ${reducedMotion ? '' : 'yr-donut-ring'}`}
      style={{ background: `conic-gradient(${stops.join(', ')})` }}
      onAnimationEnd={onReveal}
    >
      <div className="absolute inset-[14%] flex items-center justify-center rounded-full bg-(--filmony-void)">
        <span className="text-xl font-black tabular-nums tracking-tight">{total}</span>
      </div>
    </div>
  )
}

const COVER_SLOTS = [
  { left: '33%', top: '20%', width: '34%', rotate: '-2deg', z: 6 },
  { left: '2%', top: '4%', width: '28%', rotate: '-12deg', z: 3 },
  { left: '66%', top: '2%', width: '28%', rotate: '11deg', z: 3 },
  { left: '6%', top: '46%', width: '26%', rotate: '8deg', z: 2 },
  { left: '68%', top: '44%', width: '26%', rotate: '-9deg', z: 2 },
  { left: '34%', top: '58%', width: '30%', rotate: '4deg', z: 4 },
  { left: '0%', top: '26%', width: '20%', rotate: '-16deg', z: 1 },
  { left: '78%', top: '22%', width: '20%', rotate: '15deg', z: 1 },
  { left: '16%', top: '68%', width: '22%', rotate: '-6deg', z: 2 },
  { left: '60%', top: '66%', width: '24%', rotate: '8deg', z: 2 },
  { left: '40%', top: '0%', width: '20%', rotate: '3deg', z: 1 },
  { left: '22%', top: '36%', width: '18%', rotate: '-5deg', z: 5 },
] as const

function CoverMosaic({
  urls,
  reducedMotion,
  onReveal,
}: {
  urls: string[]
  reducedMotion: boolean
  onReveal?: () => void
}) {
  const posters = urls.slice(0, 12)
  if (posters.length === 0) return null
  return (
    <div className="relative h-full min-h-48 w-full max-w-md">
      {posters.map((url, index) => {
        const slot = COVER_SLOTS[index] ?? COVER_SLOTS[0]
        return (
          <div
            key={`${url}-${index}`}
            className={`absolute ${reducedMotion ? '' : 'yr-cover-tile'}`}
            style={{
              left: slot.left,
              top: slot.top,
              width: slot.width,
              zIndex: slot.z,
              animationDelay: reducedMotion ? undefined : `${index * 50}ms`,
            }}
            onAnimationEnd={index === posters.length - 1 ? onReveal : undefined}
          >
            <div style={{ transform: `rotate(${slot.rotate})` }}>
              {posterTile(url, 'aspect-[2/3] w-full rounded-lg shadow-lg')}
            </div>
          </div>
        )
      })}
    </div>
  )
}

function PosterFan({ urls, reducedMotion }: { urls: string[]; reducedMotion: boolean }) {
  const fan = urls.slice(0, 4)
  if (fan.length === 0) return null
  const offsets = [
    { left: '8%', rotate: '-14deg', z: 1 },
    { left: '28%', rotate: '-6deg', z: 2 },
    { left: '48%', rotate: '6deg', z: 3 },
    { left: '68%', rotate: '14deg', z: 4 },
  ]
  return (
    <div className="relative mx-auto h-36 w-full max-w-[280px]">
      {fan.map((url, index) => {
        const layout = offsets[index] ?? offsets[0]
        return (
          <div
            key={`${url}-${index}`}
            className={`absolute bottom-0 w-[26%] overflow-hidden rounded-lg border shadow-lg ${reducedMotion ? '' : 'yr-fan-card'}`}
            style={{
              left: layout.left,
              zIndex: layout.z,
              ['--yr-rot' as string]: layout.rotate,
              transform: reducedMotion ? `rotate(${layout.rotate})` : undefined,
              animationDelay: reducedMotion ? undefined : `${index * 70}ms`,
              borderColor: 'color-mix(in srgb, var(--yr-accent) 35%, transparent)',
            }}
          >
            <img src={url} alt="" className="aspect-[2/3] w-full object-cover" loading="lazy" />
          </div>
        )
      })}
    </div>
  )
}

function TimelineHero({
  oldest,
  newest,
  rangeLabel,
  reducedMotion,
}: {
  oldest: YearRecapFilmItem | null | undefined
  newest: YearRecapFilmItem | null | undefined
  rangeLabel: string
  reducedMotion: boolean
}) {
  return (
    <div className="flex w-full max-w-md items-end justify-center gap-2 px-1">
      <Link
        to={oldest != null ? filmHref(oldest) : '#'}
        className={`w-[28%] shrink-0 no-underline ${reducedMotion ? '' : 'yr-slide-left'}`}
      >
        {posterTile(oldest?.poster_url, 'aspect-[2/3] w-full rounded-xl shadow-md')}
        <p className="mt-1.5 line-clamp-2 text-center text-[10px] leading-tight text-(--filmony-muted)">
          {oldest?.title ?? '—'}
          {oldest?.year != null ? ` · ${oldest.year}` : ''}
        </p>
      </Link>
      <div className="min-w-0 flex-1 pb-8 text-center">
        <p
          className="yr-display text-2xl font-black leading-none tracking-tight sm:text-3xl"
          style={{ color: 'var(--yr-accent)' }}
        >
          {rangeLabel}
        </p>
        <p className="mt-2 text-[10px] uppercase tracking-[0.18em] text-(--filmony-muted)">
          диапазон архива
        </p>
      </div>
      <Link
        to={newest != null ? filmHref(newest) : '#'}
        className={`w-[28%] shrink-0 no-underline ${reducedMotion ? '' : 'yr-slide-right'}`}
      >
        {posterTile(newest?.poster_url, 'aspect-[2/3] w-full rounded-xl shadow-md')}
        <p className="mt-1.5 line-clamp-2 text-center text-[10px] leading-tight text-(--filmony-muted)">
          {newest?.title ?? '—'}
          {newest?.year != null ? ` · ${newest.year}` : ''}
        </p>
      </Link>
    </div>
  )
}

function PeopleHero({
  director,
  others,
}: {
  director: YearRecapPersonItem | undefined
  others: YearRecapPersonItem[]
}) {
  if (director == null) return null
  const portrait = director.poster_url
  const href =
    director.kinopoisk_id > 0 ? `/directors/${director.kinopoisk_id}` : undefined
  const portraitNode = (
    <div
      className="size-36 overflow-hidden rounded-full border-4 shadow-xl sm:size-40"
      style={{
        borderColor: 'color-mix(in srgb, var(--yr-accent) 55%, transparent)',
        boxShadow: '0 12px 40px color-mix(in srgb, var(--yr-accent) 25%, transparent)',
      }}
    >
      {portrait != null ? (
        <img src={portrait} alt="" className="size-full object-cover" loading="lazy" />
      ) : (
        <div className="flex size-full items-center justify-center bg-(--filmony-surface) text-4xl font-black text-(--yr-accent)">
          {director.label.slice(0, 1).toUpperCase()}
        </div>
      )}
    </div>
  )
  return (
    <div className="flex flex-col items-center gap-3">
      {href != null ? (
        <Link to={href} className="no-underline">
          {portraitNode}
        </Link>
      ) : (
        portraitNode
      )}
      <p className="max-w-[16rem] text-center text-sm font-semibold tracking-tight text-(--filmony-text)">
        {director.label}
      </p>
      {others.length > 0 ? (
        <p className="max-w-[18rem] text-center text-[11px] leading-snug text-(--filmony-muted)">
          ещё {others.map((person) => person.label).join(', ')}
        </p>
      ) : null}
    </div>
  )
}

function RingStat({ value, caption }: { value: string; caption: string }) {
  return (
    <div className="flex flex-col items-center gap-3">
      <div
        className="flex size-36 items-center justify-center rounded-full border-4 sm:size-40"
        style={{
          borderColor: 'color-mix(in srgb, var(--yr-accent) 55%, transparent)',
          boxShadow: 'inset 0 0 40px color-mix(in srgb, var(--yr-accent) 18%, transparent)',
        }}
      >
        <span
          className="yr-display max-w-[8rem] px-2 text-center text-3xl font-black leading-none tracking-tight"
          style={{ color: 'var(--yr-accent)' }}
        >
          {value}
        </span>
      </div>
      <p className="text-[11px] uppercase tracking-[0.16em] text-(--filmony-muted)">{caption}</p>
    </div>
  )
}

function TensWall({ films }: { films: YearRecapFilmItem[] }) {
  const slice = films.slice(0, 6)
  if (slice.length === 0) return null
  return (
    <div className="grid w-full max-w-sm grid-cols-3 gap-2">
      {slice.map((film) => (
        <Link key={film.card_id} to={filmHref(film)} className="block no-underline">
          {posterTile(film.poster_url, 'aspect-[2/3] w-full rounded-xl')}
        </Link>
      ))}
    </div>
  )
}

function SlideHero({
  slide,
  reducedMotion,
  onReveal,
}: {
  slide: YearRecapSlide
  reducedMotion: boolean
  onReveal?: () => void
}) {
  const data = slide.data

  if (slide.kind === 'cover') {
    const urls = stringPosterUrls(data, 'mosaic_posters')
    return (
      <div className="flex size-full items-center justify-center">
        <CoverMosaic urls={urls} reducedMotion={reducedMotion} onReveal={onReveal} />
      </div>
    )
  }

  if (slide.kind === 'hero_number') {
    const bars =
      (data.monthly_bars as Array<{ month: number; count: number }> | undefined) ?? []
    const peakMonth =
      typeof data.peak_month === 'number'
        ? data.peak_month
        : bars.reduce<{ month: number; count: number } | null>((best, bar) => {
              if (best == null || bar.count > best.count) return bar
              return best
            }, null)?.month
    return (
      <div className="flex h-full w-full flex-col justify-center">
        <MonthlyBars
          bars={bars}
          peakMonth={peakMonth}
          reducedMotion={reducedMotion}
          onReveal={onReveal}
        />
      </div>
    )
  }

  if (slide.kind === 'archive_days' || slide.kind === 'contrast' || slide.kind === 'share') {
    const caption =
      slide.kind === 'archive_days'
        ? 'за один день'
        : slide.kind === 'contrast'
          ? 'к Кинопоиску'
          : 'карточки / страны / десятилетия'
    return (
      <div className="flex size-full items-center justify-center">
        <RingStat value={slide.big_value} caption={caption} />
      </div>
    )
  }

  if (slide.kind === 'top_list') {
    const items = filmsFromData(data, 'items')
    return (
      <div className="flex size-full items-center justify-center px-2">
        <TensWall films={items} />
      </div>
    )
  }

  if (slide.kind === 'donut') {
    const genres = (data.genres as YearRecapDistributionItem[] | undefined) ?? []
    const genrePosters = stringPosterUrls(data, 'genre_posters')
    const topLabel = genres[0]?.label ?? slide.headline
    return (
      <div className="relative flex size-full flex-col items-center justify-center gap-3">
        {genrePosters.length > 0 ? (
          <div className="absolute inset-x-0 top-2 opacity-90">
            <PosterFan urls={genrePosters} reducedMotion={reducedMotion} />
          </div>
        ) : null}
        <p
          className="yr-display relative z-10 max-w-full truncate px-2 text-center text-3xl font-black uppercase tracking-tight sm:text-4xl"
          style={{ color: 'var(--yr-accent)' }}
        >
          {topLabel}
        </p>
        <DonutVisual items={genres} reducedMotion={reducedMotion} onReveal={onReveal} />
      </div>
    )
  }

  if (slide.kind === 'timeline') {
    const oldest = data.oldest as YearRecapFilmItem | null | undefined
    const newest = data.newest as YearRecapFilmItem | null | undefined
    return (
      <div className="flex size-full items-center justify-center">
        <TimelineHero
          oldest={oldest}
          newest={newest}
          rangeLabel={slide.big_value}
          reducedMotion={reducedMotion}
        />
      </div>
    )
  }

  if (slide.kind === 'people') {
    const directors = peopleFromData(data, 'directors')
    return (
      <div className="flex size-full items-center justify-center">
        <PeopleHero director={directors[0]} others={directors.slice(1, 4)} />
      </div>
    )
  }

  if (slide.kind === 'firsts') {
    const first = data.first_card_ever as YearRecapFilmItem | null | undefined
    const firstTen = data.first_rating_10 as YearRecapFilmItem | null | undefined
    const cards = [first, firstTen].filter((film): film is YearRecapFilmItem => film != null)
    if (cards.length === 0) return null
    return (
      <div className="flex items-end justify-center gap-3">
        {cards.map((film, index) => (
          <Link
            key={film.card_id}
            to={filmHref(film)}
            className="block w-[38%] max-w-[140px] no-underline"
            style={{ transform: `translateY(${index === 0 ? '8px' : '0'}) rotate(${index === 0 ? '-4deg' : '4deg'})` }}
          >
            {posterTile(film.poster_url, 'aspect-[2/3] w-full rounded-xl shadow-lg')}
          </Link>
        ))}
      </div>
    )
  }

  if (slide.kind === 'media_mix') {
    const games = Number(data.games ?? 0)
    const youtube = Number(data.youtube ?? 0)
    const manual = Number(data.manual ?? 0)
    return (
      <div className="grid w-full max-w-sm grid-cols-3 gap-2 text-center">
        {[
          ['Игры', games],
          ['Видео', youtube],
          ['Другое', manual],
        ].map(([label, value]) => (
          <div
            key={String(label)}
            className="rounded-2xl border px-2 py-4"
            style={{ borderColor: 'color-mix(in srgb, var(--yr-accent) 32%, transparent)' }}
          >
            <p className="yr-display text-2xl font-black tabular-nums">{value}</p>
            <p className="mt-1 text-[10px] uppercase tracking-wider text-(--filmony-muted)">
              {label}
            </p>
          </div>
        ))}
      </div>
    )
  }

  if (slide.kind === 'archetype') {
    const axes = Array.isArray(data.axes) ? data.axes : []
    return (
      <div className="flex size-full items-center justify-center px-2">
        <div
          className={`flex flex-col items-center gap-4 rounded-3xl border px-5 py-6 ${reducedMotion ? '' : 'yr-archetype-frame'}`}
          style={{ borderColor: 'color-mix(in srgb, var(--yr-accent) 45%, transparent)' }}
        >
          <p
            className="yr-display text-center text-4xl font-black leading-[0.92] tracking-tight sm:text-5xl"
            style={{ color: 'var(--yr-accent)' }}
          >
            {slide.big_value}
          </p>
          {axes.length > 0 ? (
            <ul className="flex flex-wrap justify-center gap-2">
              {axes.map((axis) => {
                const label =
                  axis != null && typeof axis === 'object' && 'label' in axis
                    ? String((axis as { label: unknown }).label)
                    : ''
                if (label === '') return null
                return (
                  <li
                    key={label}
                    className="rounded-full border px-3 py-1 text-[11px] font-semibold uppercase tracking-wider"
                    style={{ borderColor: 'color-mix(in srgb, var(--yr-accent) 45%, transparent)' }}
                  >
                    {label}
                  </li>
                )
              })}
            </ul>
          ) : null}
        </div>
      </div>
    )
  }

  return (
    <div className="flex size-full items-center justify-center opacity-40">
      <div
        className="size-24 rounded-full"
        style={{
          background:
            'radial-gradient(circle, color-mix(in srgb, var(--yr-accent) 45%, transparent), transparent 70%)',
        }}
      />
    </div>
  )
}

function SlideBody({ slide }: { slide: YearRecapSlide }) {
  const data = slide.data

  if (slide.kind === 'achievements') {
    return null
  }

  if (slide.kind === 'donut') {
    const genres = (data.genres as YearRecapDistributionItem[] | undefined) ?? []
    const leader = Math.max(...genres.map((item) => item.count), 1)
    return (
      <ul className="mt-4 space-y-2 text-xs">
        {genres.slice(0, 5).map((item, index) => (
          <li key={item.label}>
            <div className="mb-1 flex justify-between gap-3">
              <span className="truncate text-(--filmony-muted)">{item.label}</span>
              <span className="shrink-0 font-semibold tabular-nums">{item.count}</span>
            </div>
            <div className="h-1.5 overflow-hidden rounded-full bg-(--filmony-surface)">
              <div
                className="yr-genre-bar h-full rounded-full"
                style={{
                  width: `${Math.max(6, (item.count / leader) * 100)}%`,
                  animationDelay: `${index * 60}ms`,
                  backgroundColor: 'var(--yr-accent)',
                  opacity: 1 - index * 0.12,
                }}
              />
            </div>
          </li>
        ))}
      </ul>
    )
  }

  if (slide.kind === 'firsts') {
    const first = data.first_card_ever as YearRecapFilmItem | null | undefined
    const firstTen = data.first_rating_10 as YearRecapFilmItem | null | undefined
    return (
      <div className="mt-4 space-y-2 text-xs">
        {first != null ? (
          <p className="text-(--filmony-muted)">
            <span className="text-(--filmony-text)">Первая карточка</span> — {first.title}
          </p>
        ) : null}
        {firstTen != null ? (
          <p className="text-(--filmony-muted)">
            <span className="text-(--filmony-text)">Первая десятка</span> — {firstTen.title}
          </p>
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

  return null
}

function displayBigValue(slide: YearRecapSlide): string {
  if (slide.kind === 'top_list') {
    const fromData = slide.data.perfect_count
    if (typeof fromData === 'number') return String(fromData)
  }
  return slide.big_value
}

function displayHeadline(slide: YearRecapSlide): string {
  return slide.headline
}

export function YearRecapSlideView({
  slide,
  isLast,
  reducedMotion,
  readOnly,
  onShare,
  onExit,
  onChartReveal,
}: YearRecapSlideViewProps) {
  const animation = reducedMotion ? '' : 'animate-[filmony-detail-fade-in_0.25s_ease-out_both]'
  const isArchetype = slide.kind === 'archetype'
  const bigValue = displayBigValue(slide)
  const headline = displayHeadline(slide)
  const hideBigValueInText =
    slide.kind === 'archetype' ||
    slide.kind === 'timeline' ||
    slide.kind === 'archive_days' ||
    slide.kind === 'contrast' ||
    slide.kind === 'share'

  return (
    <div
      className={`flex min-h-0 flex-1 flex-col justify-center px-5 pb-2 pt-4 ${animation}`}
      onClick={(event) => {
        const target = event.target
        if (target instanceof Element && target.closest('a, button') != null) {
          event.stopPropagation()
        }
      }}
    >
      <div className="yr-parallax-hero flex min-h-[42%] max-h-[48%] shrink-0 flex-col items-center justify-center">
        <SlideHero slide={slide} reducedMotion={reducedMotion} onReveal={onChartReveal} />
      </div>

      <div className="mt-5 min-h-0 shrink-0">
        <p className="text-[11px] font-semibold uppercase tracking-[0.22em] text-(--filmony-muted)">
          {slide.eyebrow}
        </p>

        {!hideBigValueInText ? (
          <p
            className={`yr-display mt-2 break-words font-black leading-[0.92] tracking-tight ${
              isArchetype ? 'text-4xl sm:text-5xl' : 'text-4xl sm:text-5xl'
            }`}
            style={{ color: 'var(--yr-accent)' }}
          >
            {bigValue}
          </p>
        ) : null}

        <p className="mt-3 text-lg font-semibold leading-snug tracking-tight">{headline}</p>
        <p className="mt-2 text-sm leading-relaxed text-(--filmony-muted)">{slide.twist}</p>

        <SlideBody slide={slide} />
      </div>

      {isLast ? (
        <div className="mt-6 flex shrink-0 flex-col gap-2">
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