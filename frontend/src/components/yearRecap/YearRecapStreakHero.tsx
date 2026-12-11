import { Link } from 'react-router'

import type { YearRecapFilmItem, YearRecapSlide } from '../../api/yearRecapTypes'

function filmHref(film: YearRecapFilmItem): string {
  if (film.film_id != null) return `/films/${film.film_id}`
  return `/cards/${film.card_id}`
}

type StreakDay = YearRecapFilmItem & { day?: string }

function parseChain(data: Record<string, unknown>): StreakDay[] {
  const raw = data.streak_chain
  if (!Array.isArray(raw)) return []
  return raw.filter((item): item is StreakDay => item != null && typeof item === 'object' && 'card_id' in item)
}

export function YearRecapStreakHero({ slide }: { slide: YearRecapSlide }) {
  const data = slide.data
  const chain = parseChain(data)
  const overflow =
    typeof data.streak_chain_overflow === 'number' ? data.streak_chain_overflow : 0
  const percentile =
    typeof data.streak_percentile === 'number' ? data.streak_percentile : 0
  const median = typeof data.streak_median === 'number' ? data.streak_median : 0
  const streakDays = typeof data.streak_days === 'number' ? data.streak_days : Number(slide.big_value)

  const userMarker = Math.min(98, Math.max(2, Math.round(percentile * 100)))
  const medianMarker = Math.min(98, Math.max(2, Math.round(median > 0 ? 50 : 35)))

  return (
    <div className="flex w-full max-w-md flex-col items-center gap-4 px-1">
      <p
        className="yr-display text-5xl font-black leading-none tracking-tight"
        style={{ color: 'var(--yr-accent)' }}
      >
        {streakDays}
      </p>

      <div className="relative flex w-full items-end justify-center gap-0">
        {overflow > 0 ? (
          <div
            className="mb-6 mr-1 flex h-14 w-8 shrink-0 flex-col items-center justify-end rounded-lg border border-dashed text-[10px] font-bold text-(--filmony-muted)"
            style={{ borderColor: 'color-mix(in srgb, var(--yr-accent) 40%, transparent)' }}
          >
            +{overflow}
          </div>
        ) : null}
        {chain.map((film, index) => (
          <StreakLinkedPoster
            key={`${film.card_id}-${film.day ?? index}`}
            film={film}
            index={index}
            total={chain.length}
          />
        ))}
      </div>

      <StreakComparedBar
        userMarker={userMarker}
        medianMarker={medianMarker}
        streakDays={streakDays}
        median={median}
        percentile={percentile}
      />
    </div>
  )
}

function StreakLinkedPoster({
  film,
  index,
  total,
}: {
  film: StreakDay
  index: number
  total: number
}) {
  const rotate = index % 2 === 0 ? -5 : 5
  const zIndex = index + 1
  return (
    <div className="relative flex flex-1 min-w-0 max-w-[72px] flex-col items-center" style={{ zIndex }}>
      {index > 0 ? (
        <div
          className="pointer-events-none absolute left-[-18%] top-[42%] h-0.5 w-[36%] rounded-full"
          style={{ backgroundColor: 'color-mix(in srgb, var(--yr-accent) 55%, transparent)' }}
          aria-hidden
        />
      ) : null}
      <Link
        to={filmHref(film)}
        className="yr-streak-poster block aspect-[2/3] w-full overflow-hidden rounded-lg border shadow-md no-underline"
        style={{
          borderColor: 'color-mix(in srgb, var(--yr-accent) 45%, transparent)',
          transform: `rotate(${rotate}deg) translateY(${index === total - 1 ? '-4px' : '0'})`,
          boxShadow:
            index === total - 1
              ? '0 0 22px color-mix(in srgb, var(--yr-accent) 35%, transparent)'
              : undefined,
        }}
      >
        {film.poster_url != null ? (
          <img src={film.poster_url} alt="" className="size-full object-cover" loading="lazy" />
        ) : (
          <div className="flex size-full items-center justify-center bg-(--filmony-surface) text-xs text-(--filmony-muted)">
            ?
          </div>
        )}
      </Link>
      {film.day != null ? (
        <span className="mt-1 text-[9px] tabular-nums text-(--filmony-muted)">
          {film.day.slice(5).replace('-', '.')}
        </span>
      ) : null}
    </div>
  )
}

function StreakComparedBar({
  userMarker,
  medianMarker,
  streakDays,
  median,
  percentile,
}: {
  userMarker: number
  medianMarker: number
  streakDays: number
  median: number
  percentile: number
}) {
  return (
    <div className="w-full rounded-2xl border px-3 py-3" style={{ borderColor: 'color-mix(in srgb, var(--yr-accent) 28%, transparent)' }}>
      <p className="text-center text-[10px] font-semibold uppercase tracking-wider text-(--filmony-muted)">
        Ты среди зрителей Filmony
      </p>
      <StreakCompareTrack userMarker={userMarker} medianMarker={medianMarker} />
      <p className="mt-2 text-center text-xs leading-relaxed text-(--filmony-muted)">
        У тебя <span className="font-semibold text-(--filmony-text)">{streakDays}</span> дней подряд
        {median > 0 ? (
          <>
            {' '}
            — типичная серия на Filmony:{' '}
            <span className="font-semibold text-(--filmony-text)">{median}</span>
          </>
        ) : null}
        {percentile >= 0.55 ? (
          <>
            . Длиннее, чем у{' '}
            <span className="font-semibold text-(--filmony-text)">{Math.round(percentile * 100)}%</span>{' '}
            зрителей
          </>
        ) : null}
      </p>
    </div>
  )
}

function StreakCompareTrack({
  userMarker,
  medianMarker,
}: {
  userMarker: number
  medianMarker: number
}) {
  return (
    <div className="relative mt-3 h-2 overflow-hidden rounded-full bg-(--filmony-surface)">
      <div
        className="absolute inset-y-0 left-0 rounded-full"
        style={{
          width: `${userMarker}%`,
          background:
            'linear-gradient(90deg, color-mix(in srgb, var(--yr-accent) 35%, transparent), var(--yr-accent))',
        }}
      />
      <div
        className="absolute top-1/2 size-3 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 bg-(--filmony-void)"
        style={{
          left: `${userMarker}%`,
          borderColor: 'var(--yr-accent)',
          boxShadow: '0 0 12px color-mix(in srgb, var(--yr-accent) 50%, transparent)',
        }}
        title="Твоя серия"
      />
      <div
        className="absolute top-1/2 h-3 w-px -translate-y-1/2 bg-(--filmony-muted)"
        style={{ left: `${medianMarker}%` }}
        title="Медиана Filmony"
      />
    </div>
  )
}