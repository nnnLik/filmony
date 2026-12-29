import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { useState, type CSSProperties } from 'react'

import { getMoodRecommendations, type MoodRecommendationItem } from '../../api/moodApi'
import { useHorizontalWheelScroll } from '../../hooks/useHorizontalWheelScroll'
import { copy } from '../../lib/copy/ru'
import type { MoodKey } from '../../lib/mood/moodGenres'
import { EmptyState, LoadingState } from '../ui/states'
import { PosterImage } from '../ui/PosterImage'
import { readFilmPalette } from '../../lib/filmPalette'

type MoodPickerProps = {
  mood: MoodKey | null
  onMoodChange: (mood: MoodKey | null) => void
}

const MOODS: Array<{ key: MoodKey; label: string; className: string }> = [
  { key: 'laugh', label: copy.mood.laugh, className: 'mood-picker__card--laugh' },
  { key: 'think', label: copy.mood.think, className: 'mood-picker__card--think' },
  { key: 'scare', label: copy.mood.scare, className: 'mood-picker__card--scare' },
]

function enterStyle(index: number): CSSProperties {
  return { '--motion-enter-delay': `${Math.min(index, 7) * 40}ms` } as CSSProperties
}

function moodItemPosterPalette(item: MoodRecommendationItem) {
  const p = readFilmPalette({
    palette_dominant: item.palette?.dominant,
    palette_accent: item.palette?.accent,
    palette_muted: item.palette?.muted,
  })
  return p != null ? { dominant: p.dominant, muted: p.muted, primary: p.dominant } : null
}

export function MoodPicker({ mood, onMoodChange }: MoodPickerProps) {
  const recsQuery = useQuery({
    queryKey: ['mood-recommendations', mood],
    queryFn: () => getMoodRecommendations(mood ?? 'laugh', 10),
    enabled: mood != null,
  })

  return (
    <section className="mood-picker">
      <h2 className="mood-picker__title">{copy.mood.title}</h2>
      <div className="mood-picker__grid">
        {MOODS.map((entry) => (
          <button
            key={entry.key}
            type="button"
            className={`mood-picker__card ${entry.className} ${mood === entry.key ? 'mood-picker__card--active' : ''}`}
            onClick={() => onMoodChange(entry.key)}
          >
            {entry.label}
          </button>
        ))}
      </div>

      {mood != null && recsQuery.isPending ? <LoadingState rows={4} layout="list" aria-label={copy.common.loading} /> : null}

      {mood != null && recsQuery.isError ? (
        <EmptyState title={copy.states.empty.mood} description={copy.states.error.generic} />
      ) : null}

      {mood != null && recsQuery.isSuccess && recsQuery.data.items.length === 0 ? (
        <EmptyState title={copy.states.empty.mood} />
      ) : null}

      {mood != null && recsQuery.isSuccess && recsQuery.data.items.length > 0 ? (
        <MoodStrip items={recsQuery.data.items} />
      ) : null}
    </section>
  )
}

function MoodStrip({ items }: { items: MoodRecommendationItem[] }) {
  const [stripEl, setStripEl] = useState<HTMLUListElement | null>(null)
  useHorizontalWheelScroll(stripEl)

  return (
    <ul ref={setStripEl} className="mood-picker__strip">
      {items.map((item, index) => (
        <li key={item.film_id} className="motion-enter" style={enterStyle(index)}>
          <Link to={`/films/${item.film_id}`} className="mood-picker__film">
            {item.poster_url != null ? (
              <PosterImage
                src={item.poster_url}
                alt={item.title}
                palette={moodItemPosterPalette(item)}
                className="mood-picker__poster"
              />
            ) : (
              <div className="mood-picker__poster mood-picker__poster--empty" />
            )}
            <span className="mood-picker__film-title">{item.title}</span>
            <span className="mood-picker__film-meta">
              {item.year ?? '—'} · {item.filmony_avg.toFixed(1)}
            </span>
          </Link>
        </li>
      ))}
    </ul>
  )
}
