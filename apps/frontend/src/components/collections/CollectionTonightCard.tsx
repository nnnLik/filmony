import { Button } from '@telegram-apps/telegram-ui'
import { useNavigate } from 'react-router'

import type { CollectionFilmItem, CollectionSummary } from '../../api/collectionsTypes'
import { FILMONY_MINT_FALLBACK } from '../../lib/filmPalette'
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

type CollectionTonightCardProps = {
  collection: CollectionSummary
  films: CollectionFilmItem[]
  onOpenTicket: () => void
}

export function CollectionTonightCard({
  collection,
  films,
  onOpenTicket,
}: CollectionTonightCardProps) {
  const navigate = useNavigate()
  const accent = FILMONY_MINT_FALLBACK
  const unrated = films.find((f) => f.viewer_has_rated !== true)
  const allRated = films.length > 0 && unrated == null
  const finalFilm = films[films.length - 1]
  const spotlight = allRated ? finalFilm : unrated
  const poster = spotlight != null ? posterSrc(spotlight.poster_url) : undefined
  const returnTo = `/collections/${collection.slug}`

  if (films.length === 0 || spotlight == null) {
    return null
  }

  const rateHref = `/films/${spotlight.film_id}?returnTo=${encodeURIComponent(returnTo)}`

  return (
    <section
      className="relative overflow-hidden rounded-2xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) p-4"
      aria-labelledby="collection-tonight-title"
    >
      <div
        className="pointer-events-none absolute inset-0 opacity-80"
        aria-hidden
        style={{
          background: `radial-gradient(ellipse 85% 70% at 50% 0%, color-mix(in srgb, ${accent} 28%, transparent), transparent 70%)`,
        }}
      />
      <div className="relative flex gap-3">
        <div className="h-24 w-16 shrink-0 overflow-hidden rounded-lg bg-(--tgui--bg_color) shadow-sm">
          {poster != null ? (
            <img src={poster} alt="" className="size-full object-cover" loading="lazy" decoding="async" />
          ) : (
            <span className="flex size-full items-center justify-center px-1 text-center text-[10px] text-(--tgui--hint_color)">
              {spotlight.title}
            </span>
          )}
        </div>
        <div className="min-w-0 flex-1">
          <h2 id="collection-tonight-title" className="text-sm font-semibold text-(--tgui--text_color)">
            {allRated ? 'Плёнка проявлена' : 'Сеанс сегодня'}
          </h2>
          <p className="mt-1 line-clamp-2 text-sm text-(--tgui--hint_color)">{spotlight.title}</p>
          <div className="mt-3 flex flex-wrap gap-2">
            {!allRated ? (
              <Button
                mode="filled"
                size="s"
                onClick={() => {
                  void navigate(rateHref)
                }}
              >
                Оценить
              </Button>
            ) : null}
            <Button mode="gray" size="s" onClick={onOpenTicket}>
              Билет
            </Button>
          </div>
        </div>
      </div>
    </section>
  )
}
