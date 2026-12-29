import { Title } from '@telegram-apps/telegram-ui'
import { useMemo, type CSSProperties } from 'react'
import { Link } from 'react-router'

import type { FeedPageItem } from '../../api/feedListPageTypes'
import type { FeedMovieCard } from '../../api/profileTypes'
import { movieCardPrimaryPoster, movieCardPrimaryTitle } from '../../lib/movieCardDisplay'
import { fromFeedNavigationState } from '../../lib/feedScrollRestore'
import { hasMeaningfulCardRating } from '../../lib/ratingDisplay'
import { readFilmPalette } from '../../lib/filmPalette'
import { FeedRatingRing } from './FeedRatingRing'

export type FeedFilmstripProps = {
  items: FeedPageItem[]
}

const STRIP_PERFORATION: CSSProperties = {
  backgroundImage: [
    'repeating-radial-gradient(circle at 7px 50%, color-mix(in srgb, var(--tgui--secondary_bg_color) 92%, #000) 0 2.5px, transparent 2.5px 5px)',
    'repeating-radial-gradient(circle at calc(100% - 7px) 50%, color-mix(in srgb, var(--tgui--secondary_bg_color) 92%, #000) 0 2.5px, transparent 2.5px 5px)',
  ].join(', '),
  backgroundSize: '14px 14px, 14px 14px',
  backgroundPosition: '0 0, 100% 0',
  backgroundRepeat: 'repeat-y',
}

function nonCardChipLabel(entry: FeedPageItem): string {
  if (entry.kind === 'feed_post') {
    const body = entry.body.trim()
    if (body !== '') {
      return body.length > 48 ? `${body.slice(0, 48)}…` : body
    }
    return 'Пост в ленте'
  }
  if (entry.kind === 'media_news') {
    const title = entry.title.trim()
    return title !== '' ? title : 'Новость'
  }
  return ''
}

function FeedFilmstripFrame({ card }: { card: FeedMovieCard }) {
  const primaryTitle = movieCardPrimaryTitle(card)
  const primaryPoster = movieCardPrimaryPoster(card)
  const cardHref = `/cards/${card.id}`
  const filmPalette = useMemo(
    () =>
      readFilmPalette({
        palette_dominant: card.palette_dominant,
        palette_accent: card.palette_accent,
        palette_muted: card.palette_muted,
      }),
    [card.palette_dominant, card.palette_accent, card.palette_muted],
  )
  const showRating = hasMeaningfulCardRating(card)

  return (
    <Link
      to={cardHref}
      state={fromFeedNavigationState()}
      data-testid={`feed-filmstrip-frame-${card.id}`}
      className="w-[78vw] max-w-80 shrink-0 snap-center snap-always overflow-hidden rounded-lg border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) no-underline shadow-[0_8px_28px_-12px_rgba(0,0,0,0.55)] ring-1 ring-[color-mix(in_srgb,var(--filmony-mint,#5eead4)_22%,transparent)] active:opacity-95"
      aria-label={`Открыть карточку «${primaryTitle}»`}
    >
      <div className="relative aspect-2/3 w-full overflow-hidden bg-(--tgui--divider_color)">
        {primaryPoster ? (
          <img
            src={primaryPoster}
            alt=""
            loading="lazy"
            decoding="async"
            draggable={false}
            className="pointer-events-none size-full object-cover"
          />
        ) : (
          <div className="flex size-full min-h-48 items-center justify-center px-4 text-center text-sm text-(--tgui--hint_color)">
            Нет постера
          </div>
        )}
        <div className="pointer-events-none absolute inset-x-0 bottom-0 bg-linear-to-t from-black/85 via-black/40 to-transparent pt-16 pr-20 pb-3 pl-3">
          <Title level="3" weight="2" className="line-clamp-2 text-[15px]! leading-tight text-white drop-shadow-sm">
            {primaryTitle}
          </Title>
        </div>
        {showRating ? (
          <FeedRatingRing
            rating={card.rating}
            compact={false}
            positionClassName="absolute top-2.5 right-2.5 z-[2]"
            glowColor={filmPalette?.accent}
          />
        ) : null}
      </div>
    </Link>
  )
}

export function FeedFilmstrip({ items }: FeedFilmstripProps) {
  const hasMovieCard = items.some((entry) => entry.kind === 'movie_card')
  if (items.length === 0 || !hasMovieCard) {
    return null
  }

  return (
    <div
      data-testid="feed-filmstrip"
      className="relative mb-3 rounded-xl border border-(--tgui--divider_color) bg-(--tgui--secondary_bg_color) py-2.5"
      style={STRIP_PERFORATION}
    >
      <div className="flex snap-x snap-mandatory scrollbar-none gap-3 overflow-x-auto overflow-y-hidden px-5 pb-0.5 [-ms-overflow-style:none] [&::-webkit-scrollbar]:hidden">
        {items.map((entry) => {
          if (entry.kind === 'movie_card') {
            return <FeedFilmstripFrame key={`movie_card:${entry.id}`} card={entry} />
          }
          const label = nonCardChipLabel(entry)
          if (label === '') {
            return null
          }
          return (
            <div
              key={`${entry.kind}:${entry.id}`}
              className="flex max-w-[min(12rem,52vw)] shrink-0 snap-center items-center self-center rounded-full border border-(--tgui--divider_color) bg-[color-mix(in_srgb,var(--tgui--secondary_bg_color)_88%,transparent)] px-3 py-1.5"
              title={label}
            >
              <span className="line-clamp-2 text-[11px] leading-snug font-medium text-(--tgui--hint_color)">
                {label}
              </span>
            </div>
          )
        })}
      </div>
    </div>
  )
}
